package broker

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/web-casa/divemakeup/internal/domain"
	"github.com/web-casa/divemakeup/internal/ipc"
)

func TestOpensky24sTTLForceApprovalAndEffectPolicy(t *testing.T) {
	if defaultApprovalTTL != 24*time.Second {
		t.Fatalf("expected defaultApprovalTTL=24s (ASK-2), got %v", defaultApprovalTTL)
	}
	win := domain.WindowIdentity{
		WindowID:             "win-notes",
		PID:                  1234,
		ProcessStartUnixNano: 5678,
		AppID:                "Notes",
		Title:                "Budget",
		Bounds:               domain.Rect{X: 0, Y: 0, Width: 1000, Height: 800},
		Integrity:            domain.IntegrityMedium,
	}

	// ASK-11 / NUM-3 / FLOW-3: ForceApproval MUST require approval even in ApprovalTierFullAuto ("Never").
	forcedClick := domain.Action{
		Kind:          domain.ActionClick,
		TargetPoint:   domain.Point{X: 100, Y: 100},
		Summary:       "Click #7 (Share)",
		ForceApproval: true,
	}
	vForced := ClassifyActionFloor(forcedClick, win, ApprovalTierFullAuto, false)
	if !vForced.RequireApproval || !vForced.HardFloor {
		t.Fatalf("ForceApproval must trigger approval even in ApprovalTierFullAuto, got %+v", vForced)
	}

	// ASK-8: monotonic declared ActionEffect escalation in RelaxedSafe ("Only when it matters").
	benign := domain.Action{Kind: domain.ActionLabel, Text: "Look here", Effect: domain.EffectNothing}
	if v := ClassifyActionFloor(benign, win, ApprovalTierRelaxedSafe, false); v.RequireApproval {
		t.Fatalf("pure visual label must run without asking, got %+v", v)
	}

	sendEff := domain.Action{Kind: domain.ActionClick, TargetPoint: domain.Point{X: 50, Y: 50}, Summary: "OK", Effect: domain.EffectSend}
	vSend := ClassifyActionFloor(sendEff, win, ApprovalTierRelaxedSafe, false)
	if !vSend.RequireApproval || !vSend.VoiceAllowPermitted || vSend.CancelVerb != "Don't send" {
		t.Fatalf("send effect must ask with VoiceAllowPermitted=true and Don't send, got %+v", vSend)
	}

	payEff := domain.Action{Kind: domain.ActionClick, TargetPoint: domain.Point{X: 50, Y: 50}, Summary: "Continue", Effect: domain.EffectPay}
	vPay := ClassifyActionFloor(payEff, win, ApprovalTierRelaxedSafe, false)
	if !vPay.RequireApproval || vPay.VoiceAllowPermitted || !vPay.NeedsHand || vPay.CancelVerb != "Don't pay" {
		t.Fatalf("pay effect must ask with VoiceAllowPermitted=false and Don't pay, got %+v", vPay)
	}

	delEff := domain.Action{Kind: domain.ActionClick, TargetPoint: domain.Point{X: 50, Y: 50}, Summary: "OK", Effect: domain.EffectDelete}
	vDel := ClassifyActionFloor(delEff, win, ApprovalTierRelaxedSafe, false)
	if !vDel.RequireApproval || vDel.VoiceAllowPermitted || !vDel.NeedsHand || vDel.CancelVerb != "Keep it" {
		t.Fatalf("delete effect must ask with VoiceAllowPermitted=false and Keep it, got %+v", vDel)
	}

	runEff := domain.Action{Kind: domain.ActionHotkey, Keys: []string{"ctrl", "r"}, Summary: "Go", Effect: domain.EffectRun}
	vRun := ClassifyActionFloor(runEff, win, ApprovalTierRelaxedSafe, false)
	if !vRun.RequireApproval || vRun.VoiceAllowPermitted || !vRun.NeedsHand || vRun.CancelVerb != "Don't run" {
		t.Fatalf("run effect must ask with VoiceAllowPermitted=false and Don't run, got %+v", vRun)
	}

	// ValidateApprovalOrigin: empty/invalid always rejected fail-closed; OriginKeyboard permitted on pay/delete/run.
	if err := ValidateApprovalOrigin(vSend, ""); !errors.Is(err, ErrVoiceApprovalForbidden) {
		t.Fatalf("empty origin must fail closed, got %v", err)
	}
	if err := ValidateApprovalOrigin(vPay, OriginVoice); !errors.Is(err, ErrVoiceApprovalForbidden) {
		t.Fatalf("OriginVoice must fail for pay, got %v", err)
	}
	if err := ValidateApprovalOrigin(vPay, OriginKeyboard); err != nil {
		t.Fatalf("OriginKeyboard must be allowed for pay, got %v", err)
	}
	if err := ValidateApprovalOrigin(vSend, OriginVoice); err != nil {
		t.Fatalf("OriginVoice must be allowed for send, got %v", err)
	}
}

type noopOpenskyExecutor struct{}

func (noopOpenskyExecutor) Execute(context.Context, domain.Action) (domain.Outcome, error) {
	return domain.OutcomeVerified, nil
}
func (noopOpenskyExecutor) ReleaseKey(string) error    { return nil }
func (noopOpenskyExecutor) ReleaseButton(string) error { return nil }

func TestOpenskyBrokerVoiceIntentAndOriginFailClosed(t *testing.T) {
	win := domain.WindowIdentity{
		WindowID:             "win-mail",
		PID:                  4321,
		ProcessStartUnixNano: 999,
		AppID:                "Notes",
		Title:                "Draft",
		Bounds:               domain.Rect{X: 0, Y: 0, Width: 800, Height: 600},
		Integrity:            domain.IntegrityMedium,
	}
	exec := noopOpenskyExecutor{}
	now := time.Now()
	var prompts []ApprovalPrompt
	b, err := NewSafetyBroker(Config{
		SessionID: "sess-voice",
		Executor:  exec,
		Verifier: func(_ context.Context, p domain.ActionProposal) (domain.ObservationSnapshot, error) {
			return domain.ObservationSnapshot{
				ObservationID:      p.ObservationID,
				SessionID:          "sess-voice",
				Epoch:              p.Epoch,
				DisplayRevision:    1,
				TargetRevision:     1,
				CapturedAt:         now,
				ActiveWindow:       win,
				TargetRegionDigest: "digest-1",
			}, nil
		},
		ApprovalSink: func(prompt ApprovalPrompt) {
			prompts = append(prompts, prompt)
		},
		NowFn: func() time.Time { return now },
	})
	if err != nil {
		t.Fatalf("NewSafetyBroker: %v", err)
	}
	b.SetTakeoverMonitorHealthy(true)
	_ = b.SetApprovalTier(ApprovalTierRelaxedSafe)
	rt := ipc.VerifiedPrincipal{PrincipalID: "rt-1", Role: domain.RoleRuntime, InstanceGen: 1}
	if err := b.AcquireWriteLeaseForPrincipal(rt); err != nil {
		t.Fatalf("AcquireWriteLeaseForPrincipal: %v", err)
	}

	// 1. Pay challenge forbids voice "allow" and rejects empty Origin fail-closed.
	_, err = b.ProposeVerified(context.Background(), rt, domain.ActionProposal{
		SessionID:     "sess-voice",
		Epoch:         b.CurrentEpoch(),
		ActionID:      "act-pay-1",
		ObservationID: "obs-1",
		Action: domain.Action{
			Kind:        domain.ActionClick,
			TargetPoint: domain.Point{X: 100, Y: 100},
			Summary:     "Pay $95.00",
			Effect:      domain.EffectPay,
		},
	})
	if err != nil || len(prompts) != 1 {
		t.Fatalf("expected pay challenge, got err=%v prompts=%d", err, len(prompts))
	}
	chPay := prompts[0]
	if chPay.VoiceAllowPermitted {
		t.Fatal("pay challenge must set VoiceAllowPermitted=false")
	}

	launcherVP := ipc.VerifiedPrincipal{PrincipalID: "launch-1", Role: domain.RoleLauncher, InstanceGen: 1}
	if _, err := b.ApplyVoiceIntent(rt, ipc.ApprovalVoiceIntentPayload{Decision: "deny"}); !errors.Is(err, ipc.ErrForbiddenRole) {
		t.Fatalf("non-launcher role must be forbidden from ApplyVoiceIntent, got %v", err)
	}
	if _, err := b.ApplyVoiceIntent(launcherVP, ipc.ApprovalVoiceIntentPayload{Decision: "allow"}); !errors.Is(err, ErrVoiceApprovalForbidden) {
		t.Fatalf("voice allow intent for pay must fail closed with ErrVoiceApprovalForbidden, got %v", err)
	}

	approverVP := ipc.VerifiedPrincipal{PrincipalID: "appr-1", Role: domain.RoleApproval, InstanceGen: 1}
	if _, err := b.SubmitApproval(context.Background(), approverVP, ApprovalSubmission{
		ChallengeID:    chPay.ChallengeID,
		ChallengeNonce: chPay.ChallengeNonce,
		Epoch:          chPay.Epoch,
		Approved:       true,
		Origin:         "", // Empty origin MUST fail closed!
	}); !errors.Is(err, ErrVoiceApprovalForbidden) {
		t.Fatalf("empty Origin in SubmitApproval must fail closed, got %v", err)
	}

	// 2. Voice "deny" immediately cancels a pending send challenge.
	_, err = b.ProposeVerified(context.Background(), rt, domain.ActionProposal{
		SessionID:     "sess-voice",
		Epoch:         b.CurrentEpoch(),
		ActionID:      "act-send-1",
		ObservationID: "obs-2",
		Action: domain.Action{
			Kind:        domain.ActionClick,
			TargetPoint: domain.Point{X: 120, Y: 120},
			Summary:     "Send to Sam",
			Effect:      domain.EffectSend,
		},
	})
	if err != nil || len(prompts) != 2 {
		t.Fatalf("expected send challenge, got err=%v prompts=%d", err, len(prompts))
	}
	if !prompts[1].VoiceAllowPermitted {
		t.Fatal("send challenge must set VoiceAllowPermitted=true")
	}
	if handled, err := b.ApplyVoiceIntent(launcherVP, ipc.ApprovalVoiceIntentPayload{Decision: "deny"}); err != nil || !handled {
		t.Fatalf("voice deny must cancel active challenge, got handled=%v err=%v", handled, err)
	}
	if b.HasPendingChallenge(prompts[1].ChallengeID, prompts[1].Epoch) {
		t.Fatal("pending send challenge must be cleared after voice deny")
	}
}

func TestOpenskyWindowLockRejectsBoundsDrift(t *testing.T) {
	locked := LockedWindowScope{
		Enabled:              true,
		WindowID:             "win-1",
		PID:                  100,
		ProcessStartUnixNano: 200,
		Bounds:               domain.Rect{X: 100, Y: 100, Width: 800, Height: 600},
	}
	act := domain.Action{Kind: domain.ActionClick, TargetPoint: domain.Point{X: 200, Y: 200}}
	// Small <=4px jitter allowed.
	small := domain.ObservationSnapshot{
		ActiveWindow: domain.WindowIdentity{
			WindowID:             "win-1",
			PID:                  100,
			ProcessStartUnixNano: 200,
			Bounds:               domain.Rect{X: 103, Y: 102, Width: 800, Height: 600},
		},
	}
	if err := isWindowLockTargetAllowed(locked, act, small); err != nil {
		t.Fatalf("<=4px jitter should stay allowed, got %v", err)
	}
	// >4px move MUST fail closed with ErrWindowLockFocusDrifted.
	moved := small
	moved.ActiveWindow.Bounds = domain.Rect{X: 112, Y: 100, Width: 800, Height: 600}
	if err := isWindowLockTargetAllowed(locked, act, moved); !errors.Is(err, ErrWindowLockFocusDrifted) {
		t.Fatalf("expected ErrWindowLockFocusDrifted when locked window moved >4px, got %v", err)
	}
}
