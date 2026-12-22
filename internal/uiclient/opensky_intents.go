package uiclient

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"math"
	"strings"
	"time"

	"github.com/web-casa/divemakeup/internal/domain"
	"github.com/web-casa/divemakeup/internal/ipc"
)

// NumberClickTarget mirrors ipc.NumberClickSpec without exposing internal/ipc to cmd/dive.
type NumberClickTarget struct {
	Number   int
	Label    string
	Role     string
	Bounds   domain.Rect
	WindowID string
	AppID    string
	PID      int
}

// BuiltInIntent describes a zero-LLM Opensky built-in operation routed strictly via MsgUserIntent.
type BuiltInIntent struct {
	InputOrigin     string // "typing" | "voice"
	Op              string
	Arg             string
	Steps           []string
	Vars            map[string]string
	Amount          int
	Utterance       string
	TimestampUnixMs int64
	NumberTarget    *NumberClickTarget
}

func normalizeInputOrigin(raw string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "typing":
		return "typing", nil
	case "voice":
		return "voice", nil
	default:
		return "", fmt.Errorf("uiclient: invalid or missing input_origin %q (must be typing or voice)", raw)
	}
}

func isValidNumberTargetBounds(b domain.Rect) bool {
	if math.IsNaN(b.X) || math.IsInf(b.X, 0) || math.IsNaN(b.Y) || math.IsInf(b.Y, 0) ||
		math.IsNaN(b.Width) || math.IsInf(b.Width, 0) || math.IsNaN(b.Height) || math.IsInf(b.Height, 0) {
		return false
	}
	if b.Width < 0 || b.Height < 0 {
		return false
	}
	if b.Width > 0 || b.Height > 0 {
		return b.Valid()
	}
	return true
}

// SendBuiltInIntent forwards a validated Opensky built-in operation to dive-launcher
// exclusively over the allowlisted MsgUserIntent channel (ADR-0004).
func (lc *LauncherClient) SendBuiltInIntent(ctx context.Context, intent BuiltInIntent) (LauncherState, error) {
	op := strings.TrimSpace(intent.Op)
	if op == "" {
		return LauncherState{}, errors.New("uiclient: built_in_op must not be empty")
	}
	origin, err := normalizeInputOrigin(intent.InputOrigin)
	if err != nil {
		return LauncherState{}, err
	}
	// FLOW-5: saving, deleting, or learning workflows requires typing origin.
	if origin == "voice" && (op == "workflow_save" || op == "workflow_delete" || op == "workflow_learn") {
		return LauncherState{}, fmt.Errorf("uiclient: %s requires typing input origin", op)
	}

	req := ipc.UserIntentRequest{
		Action:          "opensky_builtin",
		InputOrigin:     origin,
		BuiltInOp:       op,
		BuiltInArg:      intent.Arg,
		BuiltInAmount:   intent.Amount,
		Utterance:       sanitizeVisualText(intent.Utterance, 256),
		TimestampUnixMs: intent.TimestampUnixMs,
	}
	if len(intent.Steps) > 0 {
		req.BuiltInSteps = append([]string(nil), intent.Steps...)
	}
	if len(intent.Vars) > 0 {
		req.BuiltInVars = maps.Clone(intent.Vars)
	}
	if intent.NumberTarget != nil {
		if intent.NumberTarget.Number < 1 || intent.NumberTarget.Number > 48 {
			return LauncherState{}, fmt.Errorf("uiclient: number target %d out of range [1, 48]", intent.NumberTarget.Number)
		}
		if !isValidNumberTargetBounds(intent.NumberTarget.Bounds) {
			return LauncherState{}, errors.New("uiclient: number target bounds invalid")
		}
		nt := &ipc.NumberClickSpec{
			Number:   intent.NumberTarget.Number,
			Label:    sanitizeVisualText(intent.NumberTarget.Label, 128),
			Role:     sanitizeVisualText(intent.NumberTarget.Role, 64),
			Bounds:   intent.NumberTarget.Bounds,
			WindowID: sanitizeVisualText(intent.NumberTarget.WindowID, 128),
			AppID:    sanitizeVisualText(intent.NumberTarget.AppID, 128),
			PID:      intent.NumberTarget.PID,
		}
		req.NumberTarget = nt
	}
	return lc.sendIntent(ctx, req)
}

// SendVoiceApprovalIntent forwards a nonce-free local offline voice "allow"/"deny" intent
// to dive-launcher strictly via MsgUserIntent.
func (lc *LauncherClient) SendVoiceApprovalIntent(ctx context.Context, decision, utterance string) (LauncherState, error) {
	dec := strings.ToLower(strings.TrimSpace(decision))
	if dec != "allow" && dec != "deny" {
		return LauncherState{}, fmt.Errorf("uiclient: voice approval decision must be allow or deny, got %q", decision)
	}
	return lc.SendBuiltInIntent(ctx, BuiltInIntent{
		InputOrigin:     "voice",
		Op:              "voice_approval",
		Arg:             dec,
		Utterance:       utterance,
		TimestampUnixMs: time.Now().UTC().UnixMilli(),
	})
}

// SendWorkflowCommand sends a workflow built-in operation (save/run/list/delete/learn/review/cancel)
// strictly via MsgUserIntent, enforcing FLOW-5 typing restrictions.
func (lc *LauncherClient) SendWorkflowCommand(ctx context.Context, op, name string, steps []string, vars map[string]string, inputOrigin string) (LauncherState, error) {
	switch strings.TrimSpace(op) {
	case "workflow_save", "workflow_run", "workflow_list", "workflow_delete", "workflow_learn", "workflow_review", "workflow_cancel":
	default:
		return LauncherState{}, fmt.Errorf("uiclient: unsupported workflow op %q", op)
	}
	return lc.SendBuiltInIntent(ctx, BuiltInIntent{
		InputOrigin: inputOrigin,
		Op:          strings.TrimSpace(op),
		Arg:         strings.TrimSpace(name),
		Steps:       steps,
		Vars:        vars,
	})
}

// SendNumberClick sends a numbered-overlay click intent strictly via MsgUserIntent (NUM-3/NUM-4).
func (lc *LauncherClient) SendNumberClick(ctx context.Context, target NumberClickTarget, inputOrigin string) (LauncherState, error) {
	if target.Number < 1 || target.Number > 48 {
		return LauncherState{}, fmt.Errorf("uiclient: number target %d out of range [1, 48]", target.Number)
	}
	if !isValidNumberTargetBounds(target.Bounds) {
		return LauncherState{}, errors.New("uiclient: number target bounds invalid")
	}
	return lc.SendBuiltInIntent(ctx, BuiltInIntent{
		InputOrigin:  inputOrigin,
		Op:           "number_click",
		Arg:          fmt.Sprintf("%d", target.Number),
		Amount:       target.Number,
		NumberTarget: &target,
	})
}

// SetOneWindowLock requests enabling or clearing Opensky's single-window lock via MsgUserIntent.
func (lc *LauncherClient) SetOneWindowLock(ctx context.Context, enabled bool) (LauncherState, error) {
	op := "clear_window_lock"
	if enabled {
		op = "use_this_window"
	}
	return lc.SendBuiltInIntent(ctx, BuiltInIntent{
		InputOrigin: "typing",
		Op:          op,
	})
}
