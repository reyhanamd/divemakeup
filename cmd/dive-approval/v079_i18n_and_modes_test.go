package main

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	mygoui "github.com/egoist/mygo/ui"

	"github.com/web-casa/divemakeup/internal/domain"
	"github.com/web-casa/divemakeup/internal/ipc"
)

func TestV079AllEightLocalesCompleteTranslationsAndHumanMeta(t *testing.T) {
	locales := []string{"en", "zh", "zh-TW", "ja", "de", "ko", "es", "fr"}
	en := approvalCopyFor("en")
	now := time.Now()

	for _, lang := range locales {
		t.Run(lang, func(t *testing.T) {
			c := approvalCopyFor(lang)
			fields := map[string]string{
				"windowTitle":     c.windowTitle,
				"title":           c.title,
				"sourceLabel":     c.sourceLabel,
				"targetLabel":     c.targetLabel,
				"riskLabel":       c.riskLabel,
				"epochLabel":      c.epochLabel,
				"echoLabel":       c.echoLabel,
				"redactedText":    c.redactedText,
				"sourceRuntime":   c.sourceRuntime,
				"sourceMCP":       c.sourceMCP,
				"sourceUI":        c.sourceUI,
				"activeWindow":    c.activeWindow,
				"riskL3":          c.riskL3,
				"riskL2":          c.riskL2,
				"riskL1":          c.riskL1,
				"riskL0":          c.riskL0,
				"notePrefix":      c.notePrefix,
				"actOpenApp":      c.actOpenApp,
				"actOpenURL":      c.actOpenURL,
				"actClick":        c.actClick,
				"actDoubleClick":  c.actDoubleClick,
				"actRightClick":   c.actRightClick,
				"actDrag":         c.actDrag,
				"actScroll":       c.actScroll,
				"actText":         c.actText,
				"actHotkey":       c.actHotkey,
				"actFocusWindow":  c.actFocusWindow,
				"actMove":         c.actMove,
				"actRelease":      c.actRelease,
				"safetyLabel":     c.safetyLabel,
				"modeFullAuto":    c.modeFullAuto,
				"modeAIAuto":      c.modeAIAuto,
				"modeStandard":    c.modeStandard,
				"modeReadOnly":    c.modeReadOnly,
				"fullAutoWarn":    c.fullAutoWarn,
				"fullAutoCancel":  c.fullAutoCancel,
				"fullAutoConfirm": c.fullAutoConfirm,
			}
			for k, v := range fields {
				if strings.TrimSpace(v) == "" {
					t.Fatalf("lang=%s field %s is empty", lang, k)
				}
			}
			if lang != "en" {
				if c.windowTitle == en.windowTitle {
					t.Fatalf("lang=%s windowTitle fell back to English", lang)
				}
				if c.sourceRuntime == en.sourceRuntime {
					t.Fatalf("lang=%s sourceRuntime fell back to English", lang)
				}
				if c.riskL3 == en.riskL3 {
					t.Fatalf("lang=%s riskL3 fell back to English", lang)
				}
				if c.redactedText == en.redactedText {
					t.Fatalf("lang=%s redactedText fell back to English", lang)
				}
				if c.fullAutoWarn == en.fullAutoWarn {
					t.Fatalf("lang=%s fullAutoWarn fell back to English", lang)
				}
			}

			ch := ipc.ApprovalChallengePayload{
				ChallengeID:       "ch-i18n-" + lang,
				Epoch:             10,
				PrincipalID:       "runtime-0e72766753732c05b7883e6c79df7e7e",
				PrincipalRole:     domain.RoleRuntime,
				TargetAppID:       "com.apple.Safari",
				ActionKind:        domain.ActionOpenApp,
				ActionTarget:      "Terminal",
				ProposerNote:      "Open app Terminal",
				Summary:           `open_app "Terminal" (proposer note: Open app Terminal)`,
				TypedEcho:         "secret-pw",
				SensitiveRedacted: true,
				EffectiveRisk:     domain.RiskL3HighRisk,
				Lang:              lang,
				CurrentSafetyMode: "strict",
			}
			m := NewApprovalModel(approvalPromptFromChallenge(ch, now.Add(30*time.Second)), func() time.Time { return now })

			meta := m.MetaText.Get()
			if strings.Contains(meta, "runtime-0e727667") {
				t.Fatalf("lang=%s MetaText leaked raw runtime hex ID: %q", lang, meta)
			}
			if strings.Contains(meta, "L3_high_risk") {
				t.Fatalf("lang=%s MetaText leaked raw risk tier token: %q", lang, meta)
			}
			if !strings.Contains(meta, c.sourceRuntime) || !strings.Contains(meta, c.riskL3) || !strings.Contains(meta, "Safari") {
				t.Fatalf("lang=%s MetaText missing localized fields: %q", lang, meta)
			}
			summary := m.SummaryText.Get()
			if strings.Contains(summary, "open_app") || strings.Contains(summary, "proposer note") {
				t.Fatalf("lang=%s SummaryText leaked raw broker debug text: %q", lang, summary)
			}
			if summary != strings.ReplaceAll(c.actOpenApp, "%s", "Terminal") {
				t.Fatalf("lang=%s SummaryText = %q, want %q", lang, summary, strings.ReplaceAll(c.actOpenApp, "%s", "Terminal"))
			}
			if m.EchoText.Get() != c.redactedText {
				t.Fatalf("lang=%s EchoText = %q, want %q", lang, m.EchoText.Get(), c.redactedText)
			}
			if gotMode := m.CurrentSafetyMode.Get(); gotMode != safetyModeStandard {
				t.Fatalf("lang=%s strict must normalize to standard, got %q", lang, gotMode)
			}
			if got := FormatTypedEchoForLang("secret", true, lang); got != c.redactedText {
				t.Fatalf("lang=%s FormatTypedEchoForLang = %q, want %q", lang, got, c.redactedText)
			}
		})
	}

	// Verify exact zh strings called out in v0.7.9 spec plus non-redundant proposer note and Active Window.
	chZH := ipc.ApprovalChallengePayload{
		ChallengeID:       "ch-zh-spec",
		Epoch:             12,
		PrincipalID:       "runtime-0e72766753732c05b7883e6c79df7e7e",
		TargetAppID:       "Active Window",
		ActionKind:        domain.ActionOpenApp,
		ActionTarget:      "Terminal",
		ProposerNote:      "需要查看构建日志\nRisk: low",
		EffectiveRisk:     domain.RiskL3HighRisk,
		TypedEcho:         "pw",
		SensitiveRedacted: true,
		Lang:              "zh",
	}
	mZH := NewApprovalModel(approvalPromptFromChallenge(chZH, now.Add(30*time.Second)), func() time.Time { return now })
	if !strings.Contains(mZH.MetaText.Get(), "AI 执行引擎") || !strings.Contains(mZH.MetaText.Get(), "高风险 (L3)") || !strings.Contains(mZH.MetaText.Get(), "当前活动窗口") {
		t.Fatalf("unexpected zh MetaText: %q", mZH.MetaText.Get())
	}
	wantSummary := "打开应用「Terminal」\n备注：需要查看构建日志\\nRisk: low"
	if mZH.SummaryText.Get() != wantSummary {
		t.Fatalf("zh SummaryText = %q, want %q", mZH.SummaryText.Get(), wantSummary)
	}
	if mZH.EchoText.Get() != "<已隐藏敏感内容>" {
		t.Fatalf("zh EchoText = %q, want <已隐藏敏感内容>", mZH.EchoText.Get())
	}
}

func TestV079ReactiveLanguageSwitchWithoutRecreatingWindow(t *testing.T) {
	useEnglishLocale(t)
	now := time.Now()
	m := NewApprovalModel(approvalPromptFromChallenge(ipc.ApprovalChallengePayload{
		ChallengeID:   "ch-en",
		Epoch:         1,
		PrincipalID:   "runtime-aaaaaaaaaaaaaaaa",
		PrincipalRole: domain.RoleRuntime,
		TargetAppID:   "Active Window",
		ActionKind:    domain.ActionOpenApp,
		ActionTarget:  "Terminal",
		EffectiveRisk: domain.RiskL3HighRisk,
		Lang:          "en",
	}, now.Add(30*time.Second)), func() time.Time { return now })

	tt := mygoui.NewTester(func() { RenderApproval(m) }, approvalWindowWidth, approvalWindowHeight)
	defer tt.Close()
	tt.Frame()
	if !tt.HasText("Waiting for you") || !tt.HasText("Allow") || !tt.HasText("Cancel") {
		t.Fatal("expected initial English Night-Blue sheet UI copy to be rendered")
	}

	// Switch the SAME model/window instance to zh via LoadPrompt.
	m.LoadPrompt(approvalPromptFromChallenge(ipc.ApprovalChallengePayload{
		ChallengeID:       "ch-zh",
		Epoch:             2,
		PrincipalID:       "runtime-bbbbbbbbbbbbbbbb",
		PrincipalRole:     domain.RoleRuntime,
		TargetAppID:       "Active Window",
		ActionKind:        domain.ActionOpenApp,
		ActionTarget:      "Terminal",
		TypedEcho:         "token",
		SensitiveRedacted: true,
		EffectiveRisk:     domain.RiskL3HighRisk,
		Lang:              "zh",
	}, now.Add(defaultApprovalTimeout)))
	tt.Frame()
	tt.Frame()

	for _, want := range []string{"等待你的确认", "允许", "取消", "打开应用「Terminal」", "<已隐藏敏感内容>"} {
		if !tt.HasText(want) {
			t.Fatalf("expected reactive zh text %q after LoadPrompt without recreating window", want)
		}
	}
	if tt.HasText("Waiting for you") || tt.HasText("Allow") {
		t.Fatal("stale English UI labels remained visible after reactive switch to zh")
	}
	if got := ApprovalWindowOptions(m).Title; got != "Dive Makeup 安全审批" {
		t.Fatalf("window title = %q, want %q", got, "Dive Makeup 安全审批")
	}
}

func TestV079SafetyModeSwitcherGuardsAndCoordinatorIPC(t *testing.T) {
	// On branch exp/opensky-parity (3A), the compact 352px Night-Blue Asking First sheet removes
	// the legacy 4-mode safety switcher bar while keeping model-level mode guards intact.
	t.Run("night_blue_sheet_omits_legacy_mode_switcher_across_all_eight_locales", func(t *testing.T) {
		for _, lang := range []string{"en", "zh", "zh-TW", "ja", "de", "ko", "es", "fr"} {
			c := approvalCopyFor(lang)
			now := time.Now()
			m := NewApprovalModel(approvalPromptFromChallenge(ipc.ApprovalChallengePayload{
				ChallengeID:       "ch-fit-" + lang,
				Epoch:             5,
				PrincipalID:       "runtime-1234567890abcdef",
				PrincipalRole:     domain.RoleRuntime,
				TargetAppID:       "Active Window",
				ActionKind:        domain.ActionOpenApp,
				ActionTarget:      "Terminal",
				EffectiveRisk:     domain.RiskL3HighRisk,
				Lang:              lang,
				CurrentSafetyMode: "standard",
			}, now.Add(defaultApprovalTimeout)), func() time.Time { return now })
			tt := mygoui.NewTester(func() { RenderApproval(m) }, approvalWindowWidth, approvalWindowHeight)
			tt.Frame()
			for _, banned := range []string{c.safetyLabel, c.modeFullAuto, c.modeAIAuto, c.modeReadOnly} {
				if tt.HasText(banned) {
					tt.Close()
					t.Fatalf("lang=%s legacy mode switcher text %q must not render on 352px Night-Blue sheet", lang, banned)
				}
			}
			for _, lbl := range []string{c.cancelDefault, c.allowBtn} {
				r, ok := tt.Find(lbl)
				if !ok || r.W <= 0 || r.H <= 0 || r.X < 0 || r.Y < 0 || r.X+r.W > approvalWindowWidth || r.Y+r.H > approvalWindowHeight {
					tt.Close()
					t.Fatalf("lang=%s button %q clipped at %dx%d: ok=%v rect=%+v", lang, lbl, approvalWindowWidth, approvalWindowHeight, ok, r)
				}
			}
			tt.Close()
		}
	})
}

func TestV079CodexFixes6_7_13(t *testing.T) {
	t.Run("codex_6_reopen_for_retry_rolls_back_mode_and_defers_mark_shown", func(t *testing.T) {
		now := time.Now()
		m := NewApprovalModel(approvalPromptFromChallenge(ipc.ApprovalChallengePayload{
			ChallengeID:       "ch-codex6",
			ChallengeNonce:    "n-codex6",
			Epoch:             9,
			EffectiveRisk:     domain.RiskL3HighRisk,
			Lang:              "en",
			CurrentSafetyMode: safetyModeRelaxedSafe,
		}, now.Add(30*time.Second)), func() time.Time { return now })

		var shownCount int
		coord := &persistentApprovalCoordinator{
			model: m,
			send: func(_ context.Context, _ ipc.ApprovalDecisionPayload) error {
				return errors.New("ipc: transient broken pipe")
			},
			runOnUI:         func(fn func()) { fn() },
			hideWindow:      func() {},
			showWindow:      func() { shownCount++ },
			isWindowVisible: func() bool { return false },
			callTimeout:     time.Second,
			retryDelay:      5 * time.Millisecond,
			expiryTimeout:   time.Second,
		}
		coord.setActive(ipc.ApprovalChallengePayload{ChallengeID: "ch-codex6", ChallengeNonce: "n-codex6", Epoch: 9})

		// Simulate user switching UI highlight to full_auto right before transient delivery failure.
		m.MarkShown()
		now = now.Add(400 * time.Millisecond)
		m.CurrentSafetyMode.Set(safetyModeFullAuto)
		m.ConfirmingFullAuto.Set(true)

		coord.submitDecisionWithMode(context.Background(), true, safetyModeFullAuto, false)

		if got := m.CurrentSafetyMode.Get(); got != safetyModeRelaxedSafe {
			t.Fatalf("expected safety mode rolled back to %q after transient failure, got %q", safetyModeRelaxedSafe, got)
		}
		if m.ConfirmingFullAuto.Get() {
			t.Fatal("expected ConfirmingFullAuto reset to false after ReopenForRetry")
		}
		if shownCount != 1 {
			t.Fatalf("expected showWindow called once, got %d", shownCount)
		}
		if !m.ShownAt.IsZero() {
			t.Fatal("expected ShownAt to remain zero until hidden window emits OnShow")
		}

		// When window was already visible, MarkShown runs after showWindow.
		coord.isWindowVisible = func() bool { return true }
		coord.submitDecisionWithMode(context.Background(), true, safetyModeFullAuto, false)
		if m.ShownAt.IsZero() {
			t.Fatal("expected MarkShown called after showWindow when window was already visible")
		}

		// When showWindow == nil (headless test), MarkShown runs after ReopenForRetry.
		coord.showWindow = nil
		coord.isWindowVisible = nil
		m.ShownAt = time.Time{}
		coord.submitDecisionWithMode(context.Background(), true, safetyModeFullAuto, false)
		if m.ShownAt.IsZero() {
			t.Fatal("expected MarkShown called in headless mode when showWindow is nil")
		}
	})

	t.Run("codex_7_hide_timeout_aborts_approve_rpc_and_reopens", func(t *testing.T) {
		now := time.Now()
		m := NewApprovalModel(approvalPromptFromChallenge(ipc.ApprovalChallengePayload{
			ChallengeID:       "ch-codex7",
			ChallengeNonce:    "n-codex7",
			Epoch:             10,
			EffectiveRisk:     domain.RiskL3HighRisk,
			Lang:              "en",
			CurrentSafetyMode: safetyModeRelaxedSafe,
		}, now.Add(30*time.Second)), func() time.Time { return now })

		var mu sync.Mutex
		sendCalls := 0
		uiCalls := 0
		reopenDone := make(chan struct{}, 1)
		releaseFirstHide := make(chan struct{})
		coord := &persistentApprovalCoordinator{
			model: m,
			send: func(_ context.Context, p ipc.ApprovalDecisionPayload) error {
				mu.Lock()
				sendCalls++
				mu.Unlock()
				return nil
			},
			runOnUI: func(fn func()) {
				mu.Lock()
				uiCalls++
				n := uiCalls
				mu.Unlock()
				if n == 1 {
					// Simulate stalled UI thread refusing to run hideWindow within 400ms.
					go func() { <-releaseFirstHide }()
					return
				}
				fn()
				select {
				case reopenDone <- struct{}{}:
				default:
				}
			},
			hideWindow:      func() {},
			showWindow:      func() {},
			isWindowVisible: func() bool { return false },
			callTimeout:     time.Second,
			retryDelay:      5 * time.Millisecond,
			expiryTimeout:   time.Second,
		}
		coord.setActive(ipc.ApprovalChallengePayload{ChallengeID: "ch-codex7", ChallengeNonce: "n-codex7", Epoch: 10})
		m.CurrentSafetyMode.Set(safetyModeFullAuto)

		start := time.Now()
		coord.deliverDecision(context.Background(), ipc.ApprovalChallengePayload{
			ChallengeID:    "ch-codex7",
			ChallengeNonce: "n-codex7",
			Epoch:          10,
		}, true, safetyModeFullAuto, domain.OriginPhysicalPointer, true)
		elapsed := time.Since(start)
		close(releaseFirstHide)

		select {
		case <-reopenDone:
		case <-time.After(time.Second):
			t.Fatal("timed out waiting for hide-timeout retry handler")
		}
		if elapsed < 350*time.Millisecond {
			t.Fatalf("expected deterministic ~400ms hide wait, returned early in %v", elapsed)
		}
		mu.Lock()
		gotCalls := sendCalls
		mu.Unlock()
		if gotCalls != 0 {
			t.Fatalf("Approved:true RPC MUST NOT be sent when hideWindow ack times out, got %d calls", gotCalls)
		}
		if m.CurrentSafetyMode.Get() != safetyModeRelaxedSafe {
			t.Fatalf("expected mode rolled back to %q on hide timeout, got %q", safetyModeRelaxedSafe, m.CurrentSafetyMode.Get())
		}
		if m.ErrorText.Get() == "" {
			t.Fatal("expected sanitized retry error banner after hide timeout")
		}

		// Fail-safe rejection (approved == false) must still send RPC even if hide ack stalls.
		releaseRejectHide := make(chan struct{})
		rejectSent := make(chan bool, 1)
		coordReject := &persistentApprovalCoordinator{
			model: m,
			send: func(_ context.Context, p ipc.ApprovalDecisionPayload) error {
				rejectSent <- p.Approved
				return nil
			},
			runOnUI: func(fn func()) {
				go func() { <-releaseRejectHide }()
			},
			hideWindow:    func() {},
			callTimeout:   time.Second,
			retryDelay:    5 * time.Millisecond,
			expiryTimeout: time.Second,
		}
		coordReject.setActive(ipc.ApprovalChallengePayload{ChallengeID: "ch-codex7r", ChallengeNonce: "n-r", Epoch: 11})
		coordReject.deliverDecision(context.Background(), ipc.ApprovalChallengePayload{
			ChallengeID:    "ch-codex7r",
			ChallengeNonce: "n-r",
			Epoch:          11,
		}, false, "", domain.OriginPhysicalPointer, true)
		close(releaseRejectHide)
		select {
		case appr := <-rejectSent:
			if appr {
				t.Fatal("expected Approved=false rejection payload")
			}
		default:
			t.Fatal("expected fail-safe rejection RPC to proceed despite hide ack stall")
		}
	})

	t.Run("codex_13_full_auto_warn_discloses_unmasking_all_eight_locales", func(t *testing.T) {
		wantTokens := map[string][]string{
			"en":    {"unmasks", "VM", "Esc"},
			"zh":    {"遮罩", "VM", "Esc"},
			"zh-TW": {"遮罩", "VM", "Esc"},
			"ja":    {"マスク", "VM", "Esc"},
			"de":    {"Maskierung", "VM", "Esc"},
			"ko":    {"가림", "VM", "Esc"},
			"es":    {"ocultamiento", "VM", "Esc"},
			"fr":    {"démasque", "VM", "Échap"},
		}
		for lang, tokens := range wantTokens {
			warn := approvalCopyFor(lang).fullAutoWarn
			for _, tok := range tokens {
				if !strings.Contains(warn, tok) {
					t.Fatalf("lang=%s fullAutoWarn %q missing %q", lang, warn, tok)
				}
			}
		}
	})

	t.Run("real_macos_focus_handoff_between_buttons_does_not_wipe_fresh_press", func(t *testing.T) {
		now := time.Now()
		m := NewApprovalModel(approvalPromptFromChallenge(ipc.ApprovalChallengePayload{
			ChallengeID:       "ch-focus-handoff",
			Epoch:             1,
			EffectiveRisk:     domain.RiskL3HighRisk,
			Lang:              "zh",
			CurrentSafetyMode: "standard",
		}, now.Add(30*time.Second)), func() time.Time { return now })
		m.MarkShown()
		m.MarkPaintedFrame()
		m.windowExposedOK = true
		now = now.Add(600 * time.Millisecond)

		var gotApproved bool
		var gotMode string
		m.OnDecisionWithMode = func(approved bool, setSafetyMode string) {
			gotApproved = approved
			gotMode = setSafetyMode
		}

		// Open full_auto banner, start PointerPress on fullAutoConfirm, then simulate deferred AppKit
		// focus blur from previously focused sibling button before PointerRelease + OnClick.
		m.requestFullAutoConfirmation()
		m.HandleModePointer(safetyModeFullAuto, mygoui.PointerEvent{Kind: mygoui.PointerPress, Button: 0})
		m.clearPointerGestureForTarget(pressTargetApprove)
		m.clearPointerGestureForTarget(pressTargetModeRelaxedSafe)
		m.HandleModePointer(safetyModeFullAuto, mygoui.PointerEvent{Kind: mygoui.PointerRelease, Button: 0})
		m.confirmFullAutoFromGesture()

		if !gotApproved || gotMode != safetyModeFullAuto || m.Decided.Get() != "approved" {
			t.Fatalf("expected full_auto approval to succeed across sibling focus blur, approved=%v mode=%q decided=%q", gotApproved, gotMode, m.Decided.Get())
		}
	})
}
