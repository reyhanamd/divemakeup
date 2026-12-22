package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/web-casa/divemakeup/internal/domain"
	"github.com/web-casa/divemakeup/internal/ipc"
)

type openskyBuiltInStep struct {
	Op            string            `json:"op"`
	Kind          domain.ActionKind `json:"kind"`
	Text          string            `json:"text,omitempty"`
	Keys          []string          `json:"keys,omitempty"`
	TargetPoint   domain.Point      `json:"target_point,omitempty"`
	DeltaY        float64           `json:"delta_y,omitempty"`
	RecordSeconds int               `json:"record_seconds,omitempty"`
	Summary       string            `json:"summary,omitempty"`
	Effect        string            `json:"effect,omitempty"`
	ForceApproval bool              `json:"force_approval,omitempty"`
	State         string            `json:"state,omitempty"`
	WaitMs        int               `json:"wait_ms,omitempty"`
	Slow          bool              `json:"slow,omitempty"`
}

func uiElementMatchesState(el ipc.ObservedUIElement, state string) bool {
	switch strings.ToLower(strings.TrimSpace(state)) {
	case "":
		return true
	case "selected":
		return el.Selected
	case "unselected":
		return !el.Selected
	case "checked":
		return el.Checked
	case "unchecked":
		return !el.Checked
	case "expanded":
		return el.Expanded
	case "collapsed":
		return !el.Expanded
	default:
		return false
	}
}

func matchUniqueUIElement(elems []ipc.ObservedUIElement, target, state string) (ipc.ObservedUIElement, error) {
	want := strings.ToLower(strings.TrimSpace(target))
	if want == "" {
		return ipc.ObservedUIElement{}, errors.New("empty UI target label")
	}
	var exact, partial []ipc.ObservedUIElement
	for _, el := range elems {
		name := strings.ToLower(strings.TrimSpace(el.Name))
		if name == "" {
			continue
		}
		if name == want {
			exact = append(exact, el)
		} else if strings.Contains(name, want) {
			partial = append(partial, el)
		}
	}
	candidates := exact
	if len(candidates) == 0 {
		candidates = partial
	}
	if len(candidates) == 0 {
		return ipc.ObservedUIElement{}, fmt.Errorf("no UI control matching %q found", target)
	}
	if len(candidates) > 1 {
		return ipc.ObservedUIElement{}, fmt.Errorf("ambiguous UI control %q: %d matches found", target, len(candidates))
	}
	if !uiElementMatchesState(candidates[0], state) {
		return ipc.ObservedUIElement{}, fmt.Errorf("UI control %q did not satisfy state %q", target, state)
	}
	return candidates[0], nil
}

func runOpenskyBuiltInMode(ctx context.Context, r io.Reader, logger *slog.Logger) int {
	br := bufio.NewReaderSize(r, 256*1024)
	ticketLine, err := br.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		logger.Error("opensky builtin: read ticket line failed", "err", err)
		return 1
	}
	stepsLine, err := br.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		logger.Error("opensky builtin: read steps line failed", "err", err)
		return 1
	}
	ticketPath := strings.TrimSpace(ticketLine)
	if ticketPath == "" {
		logger.Error("opensky builtin: empty ticket path")
		return 1
	}
	var steps []openskyBuiltInStep
	if err := json.Unmarshal([]byte(strings.TrimSpace(stepsLine)), &steps); err != nil {
		logger.Error("opensky builtin: invalid steps JSON", "err", err)
		return 1
	}

	ticket, secret, err := ipc.ConsumeTicketFile(ticketPath)
	if err != nil {
		logger.Error("opensky builtin: consume ticket failed", "err", err)
		return 1
	}
	if ticket.Role != domain.RoleRuntime {
		clear(secret)
		logger.Error("opensky builtin: ticket role is not runtime", "role", ticket.Role)
		return 1
	}

	dialCtx, dialCancel := context.WithTimeout(ctx, 10*time.Second)
	client, err := ipc.Dial(dialCtx, ticket.SocketPath, ticket.PrincipalID, secret)
	clear(secret)
	dialCancel()
	if err != nil {
		logger.Error("opensky builtin: dial broker failed", "err", err)
		return 1
	}
	defer func() { _ = client.Close() }()

	var leaseResp ipc.LeaseResponse
	if err := client.Call(ctx, ipc.MsgLeaseAcquire, ipc.LeaseRequest{}, &leaseResp); err != nil {
		logger.Error("opensky builtin: lease acquire failed", "err", err)
		return 1
	}
	if !leaseResp.Acquired {
		logger.Error("opensky builtin: write lease not acquired")
		return 1
	}
	defer func() {
		relCtx, relCancel := context.WithTimeout(context.Background(), 2*time.Second)
		_ = client.Call(relCtx, ipc.MsgLeaseRelease, ipc.LeaseRequest{SessionID: leaseResp.SessionID}, nil)
		relCancel()
	}()

	if err := executeBuiltInStepsOverIPC(ctx, client, leaseResp.SessionID, leaseResp.Epoch, steps); err != nil {
		logger.Error("opensky builtin: execution stopped", "err", err)
		return 1
	}
	return 0
}

func executeBuiltInStepsOverIPC(ctx context.Context, client *ipc.Client, sessionID string, epoch uint64, steps []openskyBuiltInStep) error {
	for idx, st := range steps {
		if err := ctx.Err(); err != nil {
			return err
		}
		if st.Op == "wait" {
			waitDur := time.Duration(st.WaitMs) * time.Millisecond
			if waitDur <= 0 || waitDur > 15*time.Second {
				waitDur = 400 * time.Millisecond
			}
			timer := time.NewTimer(waitDur)
			select {
			case <-ctx.Done():
				timer.Stop()
				return ctx.Err()
			case <-timer.C:
			}
			continue
		}
		if st.Op == "wait_for" {
			timeout := time.Duration(st.WaitMs) * time.Millisecond
			if timeout <= 0 || timeout > 15*time.Second {
				timeout = 4 * time.Second
			}
			deadline := time.Now().Add(timeout)
			var lastErr error
			matched := false
			for {
				var obs ipc.BrokerObserveResponse
				if err := client.Call(ctx, ipc.MsgBrokerObserve, ipc.BrokerObserveRequest{IncludeImage: false}, &obs); err != nil {
					return fmt.Errorf("opensky builtin wait_for observe step[%d]: %w", idx, err)
				}
				if _, err := matchUniqueUIElement(obs.UIElements, st.Text, st.State); err == nil {
					matched = true
					break
				} else {
					lastErr = err
				}
				if time.Now().After(deadline) {
					break
				}
				timer := time.NewTimer(250 * time.Millisecond)
				select {
				case <-ctx.Done():
					timer.Stop()
					return ctx.Err()
				case <-timer.C:
				}
			}
			if !matched {
				return fmt.Errorf("opensky builtin wait_for step[%d] timed out: %w", idx, lastErr)
			}
			continue
		}
		if st.Op == "expect" {
			var obs ipc.BrokerObserveResponse
			if err := client.Call(ctx, ipc.MsgBrokerObserve, ipc.BrokerObserveRequest{IncludeImage: false}, &obs); err != nil {
				return fmt.Errorf("opensky builtin expect observe step[%d]: %w", idx, err)
			}
			if _, err := matchUniqueUIElement(obs.UIElements, st.Text, st.State); err != nil {
				return fmt.Errorf("opensky builtin expect step[%d] failed: %w", idx, err)
			}
			continue
		}
		if st.Kind == "" {
			return fmt.Errorf("opensky builtin step[%d] (%s): missing action kind", idx, st.Op)
		}
		var obs ipc.BrokerObserveResponse
		if err := client.Call(ctx, ipc.MsgBrokerObserve, ipc.BrokerObserveRequest{IncludeImage: false}, &obs); err != nil {
			return fmt.Errorf("opensky builtin observe step[%d]: %w", idx, err)
		}
		targetPt := st.TargetPoint
		targetWinID := ""
		needsNamedLookup := (st.Op == "click_target" || st.Op == "point_to" ||
			st.Kind == domain.ActionClick || st.Kind == domain.ActionDoubleClick || st.Kind == domain.ActionRightClick) &&
			targetPt.X == 0 && targetPt.Y == 0 && strings.TrimSpace(st.Text) != ""
		if needsNamedLookup {
			el, mErr := matchUniqueUIElement(obs.UIElements, st.Text, st.State)
			if mErr != nil {
				return fmt.Errorf("opensky builtin step[%d] (%s): %w", idx, st.Op, mErr)
			}
			if !el.Bounds.Valid() {
				return fmt.Errorf("opensky builtin step[%d] (%s): matched UI control %q has invalid bounds", idx, st.Op, st.Text)
			}
			targetPt = domain.Point{
				X: el.Bounds.X + el.Bounds.Width/2,
				Y: el.Bounds.Y + el.Bounds.Height/2,
			}
			targetWinID = obs.ActiveWindowID
		}
		eff, effOK := domain.NormalizeActionEffect(st.Effect)
		if strings.TrimSpace(st.Effect) != "" && !effOK {
			return fmt.Errorf("opensky builtin step[%d] (%s): invalid action effect %q", idx, st.Op, st.Effect)
		}
		speed := domain.SpeedBalanced
		if st.Slow {
			speed = domain.SpeedDeliberate
		}
		act := domain.Action{
			Kind:           st.Kind,
			Text:           st.Text,
			Keys:           st.Keys,
			TargetPoint:    targetPt,
			TargetWindowID: targetWinID,
			DeltaY:         st.DeltaY,
			RecordSeconds:  st.RecordSeconds,
			Summary:        st.Summary,
			Effect:         eff,
			Speed:          speed,
			ForceApproval:  st.ForceApproval,
			CoordinateLess: st.Kind == domain.ActionScroll && targetPt.X == 0 && targetPt.Y == 0,
		}
		if act.Kind == domain.ActionLabel {
			act.MarkKind = "label"
		}
		prop := domain.ActionProposal{
			SessionID:       sessionID,
			Epoch:           epoch,
			ActionID:        fmt.Sprintf("builtin-%d-%d", time.Now().UnixNano(), idx),
			ObservationID:   obs.ObservationID,
			DisplayRevision: obs.DisplayRevision,
			TargetRevision:  obs.TargetRevision,
			Action:          act,
		}
		var resp ipc.ProposalResponse
		if err := client.Call(ctx, ipc.MsgActionProposal, ipc.ProposalRequest{Proposal: prop}, &resp); err != nil {
			return fmt.Errorf("opensky builtin propose step[%d]: %w", idx, err)
		}
		// FLOW-4: stop immediately on any rejected/failed step; wait for approval completion when required.
		if resp.Result.ApprovalRequired {
			for {
				var poll ipc.ActionResultResponse
				if err := client.Call(ctx, ipc.MsgActionResult, ipc.ActionResultRequest{ActionID: prop.ActionID}, &poll); err != nil {
					return err
				}
				if poll.State == "finished" {
					if poll.Outcome != domain.OutcomeVerified && poll.Outcome != domain.OutcomeSubmitted {
						return fmt.Errorf("opensky builtin step[%d] not approved/failed: %s", idx, poll.Reason)
					}
					break
				}
				if poll.State == "unknown" {
					return fmt.Errorf("opensky builtin step[%d] outcome unknown", idx)
				}
				select {
				case <-ctx.Done():
					return ctx.Err()
				case <-time.After(120 * time.Millisecond):
				}
			}
			continue
		}
		if resp.Result.Outcome != domain.OutcomeVerified && resp.Result.Outcome != domain.OutcomeSubmitted {
			return fmt.Errorf("opensky builtin step[%d] failed (%s): %s", idx, resp.Result.Outcome, resp.Result.Reason)
		}
	}
	return nil
}

func maybeRunOpenskyBuiltInFlag(flagEnabled bool, logger *slog.Logger) (bool, int) {
	if !flagEnabled {
		return false, 0
	}
	return true, runOpenskyBuiltInMode(context.Background(), os.Stdin, logger)
}
