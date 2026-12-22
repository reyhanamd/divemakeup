package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	mygoui "github.com/egoist/mygo/ui"

	"github.com/web-casa/divemakeup/internal/domain"
	"github.com/web-casa/divemakeup/internal/ipc"
)

func makeTinyTestPNG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, color.RGBA{R: 0x1e, G: 0x64, B: 0x3a, A: 0xff})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return buf.Bytes()
}

func TestOpenskySheetGeometryDefaultsAndBarAnchor(t *testing.T) {
	useEnglishLocale(t)
	if approvalWindowWidth != 352 {
		t.Fatalf("expected 352px sheet width, got %d", approvalWindowWidth)
	}
	if defaultApprovalArmDelay != 400*time.Millisecond {
		t.Fatalf("expected 400ms arm delay (3A/ASK-9), got %v", defaultApprovalArmDelay)
	}
	if defaultApprovalTimeout != 24*time.Second {
		t.Fatalf("expected 24s approval timeout (3A/ASK-2), got %v", defaultApprovalTimeout)
	}

	displays := []mygo.Display{
		{
			ID:       1,
			Primary:  true,
			Bounds:   mygo.Rectangle{X: 0, Y: 0, Width: 1440, Height: 900},
			WorkArea: mygo.Rectangle{X: 0, Y: 25, Width: 1440, Height: 875},
		},
	}

	// Non-colliding target stays anchored at top-center The Bar slot (wa.X + (wa.W-352)/2, wa.Y + 7).
	barPos := computeBarAnchoredApprovalPos(352, 236, displays, 1200, 700, true, nil)
	wantBar := mygo.Point{X: (1440 - 352) / 2, Y: 25 + 7}
	if barPos != wantBar {
		t.Fatalf("expected top-center Bar slot %+v, got %+v", wantBar, barPos)
	}

	// Target directly under the top-center 352px card dodges to a safe corner.
	dodged := computeBarAnchoredApprovalPos(352, 236, displays, 720, 120, true, nil)
	if dodged == wantBar {
		t.Fatalf("expected sheet to dodge away from target underneath top-center slot, stayed at %+v", dodged)
	}

	// TargetRect overlapping top-center card also dodges.
	rectUnder := domain.Rect{X: 600, Y: 100, Width: 100, Height: 40}
	dodgedRect := computeBarAnchoredApprovalPos(352, 236, displays, 0, 0, true, &rectUnder)
	if dodgedRect == wantBar {
		t.Fatalf("expected sheet to dodge overlapping TargetRect, stayed at %+v", dodgedRect)
	}
}

func TestOpenskySheetNightBlueCopyCropAndNoLegacyModeSwitcher(t *testing.T) {
	useEnglishLocale(t)
	now := time.Now()
	crop := makeTinyTestPNG(t, 200, 104)
	m := NewApprovalModel(ApprovalPrompt{
		ChallengeID:         "ch-send",
		Epoch:               3,
		ActionKind:          domain.ActionText,
		TypedEcho:           "Let's cook at home this week?",
		QuestionHeading:     "Send this to Sam?",
		CancelVerb:          "Don't send",
		VoiceAllowPermitted: true,
		CropPreviewPNG:      crop,
		ArmDelay:            defaultApprovalArmDelay,
		ExpiresAt:           now.Add(defaultApprovalTimeout),
	}, func() time.Time { return now })

	if m.cropBitmap == nil {
		t.Fatal("expected cropBitmap to decode valid <=256KB PNG")
	}
	opts := ApprovalWindowOptions(m)
	if opts.Width != 352 || !opts.Panel || !opts.AlwaysOnTop || opts.DisableFocus {
		t.Fatalf("unexpected window options: %+v", opts)
	}

	tt := mygoui.NewTester(func() { RenderApproval(m) }, 352, 360)
	defer tt.Close()

	for _, want := range []string{"Waiting for you", "Send this to Sam?", "Don't send", "Allow", `Say "Allow" or "Don't send"`} {
		if !tt.HasText(want) {
			t.Fatalf("expected sheet text %q to be visible", want)
		}
	}
	// Legacy 4-mode safety switcher MUST be removed from the sheet.
	for _, banned := range []string{"Operation Safety", "Full Auto", "AI Auto", "Read-Only"} {
		if tt.HasText(banned) {
			t.Fatalf("legacy mode switcher text %q must not appear on 352px Night-Blue sheet", banned)
		}
	}
}

func TestOpenskySheetVoiceAndKeyboardOrigins(t *testing.T) {
	useEnglishLocale(t)

	t.Run("voice_allowed_send_gates_on_shown_400ms_and_timestamp", func(t *testing.T) {
		now := time.Now()
		var gotApproved bool
		var gotOrigin domain.ApprovalOrigin
		calls := 0
		m := NewApprovalModel(ApprovalPrompt{
			ChallengeID:         "ch-voice-ok",
			Epoch:               1,
			QuestionHeading:     "Send this to Sam?",
			CancelVerb:          "Don't send",
			VoiceAllowPermitted: true,
			ArmDelay:            defaultApprovalArmDelay,
			ExpiresAt:           now.Add(24 * time.Second),
		}, func() time.Time { return now })
		m.OnDecisionWithOrigin = func(approved bool, _ string, origin domain.ApprovalOrigin) {
			calls++
			gotApproved = approved
			gotOrigin = origin
		}

		// Before MarkShown: voice "allow" rejected.
		if m.ApplyVoiceIntent(ipc.ApprovalVoiceIntentPayload{Decision: "allow", TimestampUnixMs: now.UTC().UnixMilli() + 500}) {
			t.Fatal("voice allow before MarkShown must fail")
		}
		m.MarkShown()
		shownMs := now.UTC().UnixMilli()
		m.MarkPaintedFrame()
		// Before 400ms: voice "allow" rejected.
		now = now.Add(350 * time.Millisecond)
		if m.ApplyVoiceIntent(ipc.ApprovalVoiceIntentPayload{Decision: "allow", TimestampUnixMs: now.UTC().UnixMilli()}) {
			t.Fatal("voice allow before 400ms arm delay must fail")
		}
		// Advance past 400ms, but utterance timestamp predates ShownAt -> MUST fail (ASK-5)!
		now = now.Add(100 * time.Millisecond)
		if m.ApplyVoiceIntent(ipc.ApprovalVoiceIntentPayload{Decision: "allow", TimestampUnixMs: shownMs - 10}) {
			t.Fatal("stale voice allow predating ShownAt must fail")
		}
		// Fresh post-ShownAt voice "allow" after 400ms succeeds with OriginVoice.
		if !m.ApplyVoiceIntent(ipc.ApprovalVoiceIntentPayload{Decision: "allow", TimestampUnixMs: now.UTC().UnixMilli()}) {
			t.Fatal("expected valid voice allow to succeed")
		}
		if calls != 1 || !gotApproved || gotOrigin != domain.OriginVoice {
			t.Fatalf("unexpected voice approval result: calls=%d approved=%v origin=%s", calls, gotApproved, gotOrigin)
		}
	})

	t.Run("voice_forbidden_on_pay_but_deny_always_works", func(t *testing.T) {
		now := time.Now()
		var gotOrigin domain.ApprovalOrigin
		m := NewApprovalModel(ApprovalPrompt{
			ChallengeID:         "ch-pay",
			Epoch:               1,
			QuestionHeading:     "Pay $95.00?",
			CancelVerb:          "Don't pay",
			VoiceAllowPermitted: false,
			ArmDelay:            defaultApprovalArmDelay,
			ExpiresAt:           now.Add(24 * time.Second),
		}, func() time.Time { return now })
		m.OnDecisionWithOrigin = func(_ bool, _ string, origin domain.ApprovalOrigin) {
			gotOrigin = origin
		}
		if !strings.Contains(m.VoiceHintText.Get(), "Voice can't approve this.") {
			t.Fatalf("expected pay caption to state voice ban, got %q", m.VoiceHintText.Get())
		}
		m.MarkShown()
		m.MarkPaintedFrame()
		now = now.Add(500 * time.Millisecond)
		if m.ApplyVoiceIntent(ipc.ApprovalVoiceIntentPayload{Decision: "allow", TimestampUnixMs: now.UTC().UnixMilli()}) {
			t.Fatal("ASK-6: voice allow MUST be forbidden for pay")
		}
		if !m.ApplyVoiceIntent(ipc.ApprovalVoiceIntentPayload{Decision: "deny", TimestampUnixMs: now.UTC().UnixMilli()}) {
			t.Fatal("ASK-7: voice deny MUST always cancel immediately")
		}
		if m.Decided.Get() != "rejected" || gotOrigin != domain.OriginPhysicalPointer {
			t.Fatalf("expected rejected after voice deny, got %s (%s)", m.Decided.Get(), gotOrigin)
		}
	})

	t.Run("default_focus_cancel_and_explicit_keyboard_approve_origin", func(t *testing.T) {
		now := time.Now()
		var gotApproved bool
		var gotOrigin domain.ApprovalOrigin
		m := NewApprovalModel(ApprovalPrompt{
			ChallengeID:         "ch-kb",
			Epoch:               1,
			QuestionHeading:     "Delete Practice?",
			CancelVerb:          "Keep it",
			VoiceAllowPermitted: false,
			ArmDelay:            defaultApprovalArmDelay,
			ExpiresAt:           now.Add(24 * time.Second),
		}, func() time.Time { return now })
		m.OnDecisionWithOrigin = func(approved bool, _ string, origin domain.ApprovalOrigin) {
			gotApproved = approved
			gotOrigin = origin
		}
		m.MarkShown()
		m.MarkPaintedFrame()
		now = now.Add(450 * time.Millisecond)

		tt := mygoui.NewTester(func() { RenderApproval(m) }, 352, 260)
		defer tt.Close()

		// Pressing Enter on default focus (left Cancel button) cancels instead of approving (ASK-7).
		tt.Key(0, mygoui.KeyEnter)
		if m.Decided.Get() != "rejected" || gotApproved {
			t.Fatalf("unshifted Enter on default focus must cancel, got decided=%s approved=%v", m.Decided.Get(), gotApproved)
		}

		// Reset and test explicit Cmd+Enter (macOS) / Ctrl+Enter (Win/Linux) submits OriginKeyboard.
		m.LoadPrompt(m.Prompt)
		tt.Frame()
		tt.Frame()
		m.MarkShown()
		m.MarkPaintedFrame()
		now = now.Add(450 * time.Millisecond)
		mod := mygoui.Ctrl
		if runtime.GOOS == "darwin" {
			mod = mygoui.Super
		}
		tt.Key(mod, mygoui.KeyEnter)
		if m.Decided.Get() != "approved" || !gotApproved || gotOrigin != domain.OriginKeyboard {
			t.Fatalf("explicit mod+Enter must approve with OriginKeyboard, got decided=%s approved=%v origin=%s", m.Decided.Get(), gotApproved, gotOrigin)
		}
	})
}

func TestOpenskySheetEightLocaleVerbsAndReactiveVoiceAllowedSignal(t *testing.T) {
	now := time.Now()
	if approvalSheetBaseHeight >= 236 || approvalSheetCropExtraH >= 118 {
		t.Fatalf("expected tightened sheet heights, got base=%d cropExtra=%d", approvalSheetBaseHeight, approvalSheetCropExtraH)
	}

	for _, lang := range []string{"zh", "zh-TW", "ja", "de", "ko", "es", "fr"} {
		c := approvalCopyFor(lang)
		m := NewApprovalModel(ApprovalPrompt{
			ChallengeID:         "ch-loc-" + lang,
			Epoch:               1,
			Lang:                lang,
			ActionKind:          domain.ActionClick,
			EffectiveEffect:     domain.EffectPay,
			FloorCategory:       "pay",
			QuestionHeading:     "Pay this?",
			CancelVerb:          "Don't pay",
			VoiceAllowPermitted: false,
			ArmDelay:            defaultApprovalArmDelay,
			ExpiresAt:           now.Add(24 * time.Second),
		}, func() time.Time { return now })

		if m.HeadingText.Get() == "Pay this?" || m.HeadingText.Get() != c.headingPay {
			t.Fatalf("lang=%s leaked English heading or mismatch: got %q want %q", lang, m.HeadingText.Get(), c.headingPay)
		}
		if m.CancelLabel.Get() == "Don't pay" || m.CancelLabel.Get() != c.cancelPay {
			t.Fatalf("lang=%s leaked English cancel verb: got %q want %q", lang, m.CancelLabel.Get(), c.cancelPay)
		}
		hint := m.VoiceHintText.Get()
		if strings.Contains(hint, "Voice can't approve this.") || !strings.Contains(hint, c.voiceVerbPay) {
			t.Fatalf("lang=%s voiceBlockedFmt leaked English or missed localized verb: %q", lang, hint)
		}
		if m.VoiceAllowed.Get() {
			t.Fatalf("lang=%s VoiceAllowed signal must be false for pay", lang)
		}
		// Reactive LoadPrompt with VoiceAllowPermitted=true flips VoiceAllowed signal for mic icon visibility!
		m.LoadPrompt(ApprovalPrompt{
			ChallengeID:         "ch-loc-send-" + lang,
			Epoch:               2,
			Lang:                lang,
			ActionKind:          domain.ActionClick,
			EffectiveEffect:     domain.EffectSend,
			FloorCategory:       "send",
			QuestionHeading:     "Send this?",
			CancelVerb:          "Don't send",
			VoiceAllowPermitted: true,
			ArmDelay:            defaultApprovalArmDelay,
			ExpiresAt:           now.Add(24 * time.Second),
		})
		if !m.VoiceAllowed.Get() || m.CancelLabel.Get() != c.cancelSend {
			t.Fatalf("lang=%s expected VoiceAllowed=true and localized cancelSend=%q, got allowed=%v cancel=%q", lang, c.cancelSend, m.VoiceAllowed.Get(), m.CancelLabel.Get())
		}
	}
}
