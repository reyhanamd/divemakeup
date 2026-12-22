package broker

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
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

	// One window only blocks record, copy_region, out-of-bounds scroll, and Cmd+Q / Ctrl+Q.
	for _, tc := range []struct {
		name string
		act  domain.Action
	}{
		{"record", domain.Action{Kind: domain.ActionRecord, RecordSeconds: 3}},
		{"copy_region", domain.Action{Kind: domain.ActionCopyRegion, CopyRect: &domain.Rect{X: 10, Y: 10, Width: 50, Height: 50}}},
		{"scroll_outside", domain.Action{Kind: domain.ActionScroll, TargetPoint: domain.Point{X: 50, Y: 50}, DeltaY: 200}},
		{"cmd_q", domain.Action{Kind: domain.ActionHotkey, Keys: []string{"Cmd", "Q"}}},
		{"ctrl_q", domain.Action{Kind: domain.ActionHotkey, Keys: []string{"Ctrl", "Q"}}},
	} {
		if err := isWindowLockAllowedAction(locked, tc.act); !errors.Is(err, ErrWindowLockActionOutsideScope) {
			t.Fatalf("windowLock must block %s, got %v", tc.name, err)
		}
	}
}

func TestOpenskyForceApprovalCannotBypassHighRiskFloors(t *testing.T) {
	normalWin := domain.WindowIdentity{
		WindowID:             "win-shop",
		PID:                  1001,
		ProcessStartUnixNano: 2002,
		AppID:                "Safari",
		Title:                "Checkout",
		Bounds:               domain.Rect{X: 0, Y: 0, Width: 1200, Height: 800},
		Integrity:            domain.IntegrityMedium,
	}
	termWin := domain.WindowIdentity{
		WindowID:             "win-term",
		PID:                  1002,
		ProcessStartUnixNano: 2003,
		AppID:                "com.apple.Terminal",
		Title:                "Terminal — zsh",
		Bounds:               domain.Rect{X: 0, Y: 0, Width: 1000, Height: 600},
		Integrity:            domain.IntegrityMedium,
	}
	pwWin := domain.WindowIdentity{
		WindowID:             "win-pw",
		PID:                  1003,
		ProcessStartUnixNano: 2004,
		AppID:                "1Password",
		Title:                "Password Vault",
		IsSecureInput:        true,
		SensitiveApp:         true,
		Bounds:               domain.Rect{X: 0, Y: 0, Width: 800, Height: 600},
		Integrity:            domain.IntegrityMedium,
	}

	for _, tier := range []ApprovalTier{ApprovalTierStandard, ApprovalTierRelaxedSafe, ApprovalTierFullAuto} {
		// (a) Forced click on "Pay Now" must forbid voice approval and require physical hand.
		vPay := ClassifyActionFloor(domain.Action{
			Kind:          domain.ActionClick,
			TargetPoint:   domain.Point{X: 200, Y: 300},
			Summary:       "Pay Now",
			ForceApproval: true,
		}, normalWin, tier, false)
		if !vPay.RequireApproval || !vPay.NeedsHand || vPay.VoiceAllowPermitted || vPay.EffectiveRisk != domain.RiskL3HighRisk {
			t.Fatalf("tier=%s ForceApproval Pay Now must enforce NeedsHand=true VoiceAllowPermitted=false L3, got %+v", tier, vPay)
		}

		// (b) Forced Enter in Terminal must classify as terminal/terminal_run, EffectRun, and forbid voice approval.
		vTerm := ClassifyActionFloor(domain.Action{
			Kind:          domain.ActionPress,
			Keys:          []string{"Enter"},
			Summary:       "Press Enter",
			ForceApproval: true,
		}, termWin, tier, false)
		if !vTerm.RequireApproval || !vTerm.NeedsHand || vTerm.VoiceAllowPermitted || vTerm.EffectiveEffect != domain.EffectRun || (vTerm.FloorCategory != "terminal_run" && vTerm.FloorCategory != "terminal") {
			t.Fatalf("tier=%s ForceApproval Terminal Enter must enforce terminal/terminal_run EffectRun NeedsHand=true VoiceAllowPermitted=false, got %+v", tier, vTerm)
		}

		// (c) Forced click in password/sensitive window must forbid voice approval and require physical hand.
		vPw := ClassifyActionFloor(domain.Action{
			Kind:          domain.ActionClick,
			TargetPoint:   domain.Point{X: 100, Y: 100},
			Summary:       "Unlock",
			ForceApproval: true,
		}, pwWin, tier, false)
		if !vPw.RequireApproval || !vPw.NeedsHand || vPw.VoiceAllowPermitted || vPw.EffectiveRisk != domain.RiskL3HighRisk {
			t.Fatalf("tier=%s ForceApproval password window must enforce NeedsHand=true VoiceAllowPermitted=false L3, got %+v", tier, vPw)
		}

		// (d) Forced benign named click in non-tainted window still requires approval.
		vBenign := ClassifyActionFloor(domain.Action{
			Kind:          domain.ActionClick,
			TargetPoint:   domain.Point{X: 100, Y: 100},
			Summary:       "Click #7 (Share)",
			ForceApproval: true,
		}, normalWin, tier, false)
		if !vBenign.RequireApproval || !vBenign.HardFloor {
			t.Fatalf("tier=%s ForceApproval benign click must require approval, got %+v", tier, vBenign)
		}
	}
}

func TestOpenskyVoiceIntentTimestampBoundsAndTargetRect(t *testing.T) {
	now := time.Now()
	b, err := NewSafetyBroker(Config{
		SessionID: "sess-ts",
		Executor:  noopOpenskyExecutor{},
		Verifier: func(_ context.Context, p domain.ActionProposal) (domain.ObservationSnapshot, error) {
			return domain.ObservationSnapshot{
				ObservationID:      p.ObservationID,
				SessionID:          "sess-ts",
				Epoch:              p.Epoch,
				DisplayRevision:    1,
				TargetRevision:     1,
				CapturedAt:         now,
				ActiveWindow:       domain.WindowIdentity{WindowID: "w1", PID: 10, ProcessStartUnixNano: 20, AppID: "Notes", Title: "Note", Bounds: domain.Rect{X: 0, Y: 0, Width: 1000, Height: 800}, Integrity: domain.IntegrityMedium},
				TargetRegionDigest: "dig",
			}, nil
		},
		ApprovalSink: func(ApprovalPrompt) {},
		NowFn:        func() time.Time { return now },
	})
	if err != nil {
		t.Fatalf("NewSafetyBroker: %v", err)
	}
	launcherVP := ipc.VerifiedPrincipal{PrincipalID: "l-1", Role: domain.RoleLauncher, InstanceGen: 1}
	nowMs := now.UTC().UnixMilli()
	if _, err := b.ApplyVoiceIntent(launcherVP, ipc.ApprovalVoiceIntentPayload{Decision: "allow", TimestampUnixMs: nowMs + 1000}); err == nil {
		t.Fatal("future voice timestamp (>now+500ms) must fail closed")
	}
	if _, err := b.ApplyVoiceIntent(launcherVP, ipc.ApprovalVoiceIntentPayload{Decision: "allow", TimestampUnixMs: nowMs - 25000}); err == nil {
		t.Fatal("stale voice timestamp (>24s) must fail closed")
	}

	r := approvalPromptTargetRect(domain.Action{Kind: domain.ActionClick, TargetPoint: domain.Point{X: 300, Y: 400}}, 300, 400, true, domain.CompositionLayout{}, false)
	if r == nil || !r.Valid() || !r.Contains(domain.Point{X: 300, Y: 400}) {
		t.Fatalf("expected valid TargetRect containing (300,400), got %+v", r)
	}
	cr := &domain.Rect{X: 50, Y: 60, Width: 120, Height: 80}
	rCopy := approvalPromptTargetRect(domain.Action{Kind: domain.ActionCopyRegion, CopyRect: cr}, 0, 0, false, domain.CompositionLayout{}, false)
	if rCopy == nil || *rCopy != *cr {
		t.Fatalf("expected CopyRegion TargetRect %+v, got %+v", *cr, rCopy)
	}

	// Verify Retina 2x scaling with non-zero display origin in buildApprovalCropPreviewPNG.
	frame := image.NewRGBA(image.Rect(0, 0, 800, 600))
	for y := 0; y < 600; y++ {
		for x := 0; x < 800; x++ {
			frame.SetRGBA(x, y, color.RGBA{R: 20, G: 40, B: 60, A: 255})
		}
	}
	// Mark a bright red marker at frame pixel (400, 300), corresponding to logical (300, 200)
	// on a 2x display starting at logical origin (100, 50) with size (400, 300).
	for dy := -4; dy <= 4; dy++ {
		for dx := -4; dx <= 4; dx++ {
			frame.SetRGBA(400+dx, 300+dy, color.RGBA{R: 255, G: 0, B: 0, A: 255})
		}
	}
	layout := domain.CompositionLayout{
		Tiles: []domain.DisplayTransform{
			{
				DisplayID:      "disp-1",
				LogicalBounds:  domain.Rect{X: 100, Y: 50, Width: 400, Height: 300},
				PhysicalBounds: domain.Rect{X: 100, Y: 50, Width: 800, Height: 600},
				ScaleFactor:    2.0,
			},
		},
	}
	rawPNG := buildApprovalCropPreviewPNG(frame, nil, domain.Action{
		Kind:      domain.ActionCopyRegion,
		DisplayID: "disp-1",
		CopyRect:  &domain.Rect{X: 280, Y: 180, Width: 40, Height: 40},
	}, layout, false)
	if len(rawPNG) == 0 {
		t.Fatal("expected non-empty crop PNG for CopyRegion with Retina layout")
	}
	decoded, err := png.Decode(bytes.NewReader(rawPNG))
	if err != nil {
		t.Fatalf("decode crop PNG: %v", err)
	}
	foundRed := false
	bounds := decoded.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y && !foundRed; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r, g, _, _ := decoded.At(x, y).RGBA()
			if r > 0xd000 && g < 0x3000 {
				foundRed = true
				break
			}
		}
	}
	if !foundRed {
		t.Fatal("crop preview missed Retina-scaled CopyRegion red marker")
	}
}
