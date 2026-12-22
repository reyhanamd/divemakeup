package ui

import (
	"math"
	"runtime"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	mygoui "github.com/egoist/mygo/ui"

	"github.com/web-casa/divemakeup/internal/config"
	"github.com/web-casa/divemakeup/internal/control"
)

func TestOpenskySetup_ZeroScrollAndZeroReactivityWarningsAllScreens(t *testing.T) {
	mygoui.TakeTurn(t)

	type screenCase struct {
		name  string
		goos  string
		lang  Language
		setup func(*OnboardingUIState)
	}
	cases := []screenCase{
		{"welcome_mac", "darwin", LangEN, func(st *OnboardingUIState) {
			st.Step.Set(control.OnboardingStepWelcome)
		}},
		{"welcome_win", "windows", LangEN, func(st *OnboardingUIState) {
			st.Step.Set(control.OnboardingStepWelcome)
		}},
		{"welcome_zh", "darwin", LangZH, func(st *OnboardingUIState) {
			st.Step.Set(control.OnboardingStepWelcome)
		}},
		{"mic", "darwin", LangEN, func(st *OnboardingUIState) {
			st.Step.Set(control.OnboardingStepMic)
		}},
		{"off_mic", "darwin", LangEN, func(st *OnboardingUIState) {
			st.Step.Set(control.OnboardingStepMic)
			st.MicDeniedRecovery.Set(true)
		}},
		{"linux_voice", "linux", LangEN, func(st *OnboardingUIState) {
			st.Step.Set(control.OnboardingStepMic)
			st.LinuxWhisperReady.Set(false)
		}},
		{"voice_try", "darwin", LangEN, func(st *OnboardingUIState) {
			st.Step.Set(control.OnboardingStepVoiceTry)
		}},
		{"voice_heard", "darwin", LangEN, func(st *OnboardingUIState) {
			st.Step.Set(control.OnboardingStepVoiceTry)
			st.VoiceTryHeard.Set(true)
		}},
		{"ai_grid", "darwin", LangEN, func(st *OnboardingUIState) {
			st.Step.Set(control.OnboardingStepProviderSetup)
		}},
		{"ai_grid_zh", "darwin", LangZH, func(st *OnboardingUIState) {
			st.Step.Set(control.OnboardingStepProviderSetup)
		}},
		{"chatgpt", "darwin", LangEN, func(st *OnboardingUIState) {
			st.Step.Set(control.OnboardingStepProviderSetup)
			st.ChooseAISubview.Set("chatgpt")
		}},
		{"chatgpt_done", "darwin", LangEN, func(st *OnboardingUIState) {
			st.Step.Set(control.OnboardingStepProviderSetup)
			st.ChooseAISubview.Set("chatgpt")
			st.ChatGPTConnected.Set(true)
		}},
		{"off_signin", "darwin", LangEN, func(st *OnboardingUIState) {
			st.Step.Set(control.OnboardingStepProviderSetup)
			st.ChooseAISubview.Set("chatgpt")
			st.ChatGPTError.Set(true)
		}},
		{"local", "darwin", LangEN, func(st *OnboardingUIState) {
			st.Step.Set(control.OnboardingStepProviderSetup)
			st.ChooseAISubview.Set("local")
		}},
		{"local_getting", "darwin", LangEN, func(st *OnboardingUIState) {
			st.Step.Set(control.OnboardingStepProviderSetup)
			st.ChooseAISubview.Set("local")
			st.LocalDownloadBusy.Set(true)
			st.LocalDownloadPct.Set(47)
			st.LocalDownloadedGB.Set(0.9)
		}},
		{"local_stopped", "darwin", LangEN, func(st *OnboardingUIState) {
			st.Step.Set(control.OnboardingStepProviderSetup)
			st.ChooseAISubview.Set("local")
			st.LocalDownloadStopped.Set(true)
			st.LocalDownloadPct.Set(47)
			st.LocalDownloadedGB.Set(0.9)
		}},
		{"local_space", "darwin", LangEN, func(st *OnboardingUIState) {
			st.Step.Set(control.OnboardingStepProviderSetup)
			st.ChooseAISubview.Set("local")
			st.LocalSpaceInsufficient.Set(true)
		}},
		{"key_empty", "darwin", LangEN, func(st *OnboardingUIState) {
			st.Step.Set(control.OnboardingStepProviderSetup)
			st.ChooseAISubview.Set("apikey")
		}},
		{"key_google", "darwin", LangEN, func(st *OnboardingUIState) {
			st.Step.Set(control.OnboardingStepProviderSetup)
			st.ChooseAISubview.Set("apikey")
			st.APIKeyDraft.Set("AIzaSyFakeKeyForLayoutCheck")
		}},
		{"key_openrouter", "darwin", LangEN, func(st *OnboardingUIState) {
			st.Step.Set(control.OnboardingStepProviderSetup)
			st.ChooseAISubview.Set("apikey")
			st.APIKeyDraft.Set("sk-or-v1-FakeKeyForLayoutCheck")
		}},
		{"key_which", "darwin", LangEN, func(st *OnboardingUIState) {
			st.Step.Set(control.OnboardingStepProviderSetup)
			st.ChooseAISubview.Set("apikey")
			st.APIKeyDraft.Set("sk-ambiguousFakeKey")
		}},
		{"server_empty", "darwin", LangEN, func(st *OnboardingUIState) {
			st.Step.Set(control.OnboardingStepProviderSetup)
			st.ChooseAISubview.Set("server")
		}},
		{"server_done", "darwin", LangEN, func(st *OnboardingUIState) {
			st.Step.Set(control.OnboardingStepProviderSetup)
			st.ChooseAISubview.Set("server")
			st.ServerURLDraft.Set("http://192.168.1.20:11434/v1")
			st.ServerConnected.Set(true)
			st.ServerModels.Set([]string{"qwen3-vl:2b", "gemma4:e4b"})
			st.ServerSelectedModel.Set("qwen3-vl:2b")
		}},
		{"server_name", "darwin", LangEN, func(st *OnboardingUIState) {
			st.Step.Set(control.OnboardingStepProviderSetup)
			st.ChooseAISubview.Set("server")
			st.ServerManualModelMode.Set(true)
		}},
		{"server_none", "darwin", LangEN, func(st *OnboardingUIState) {
			st.Step.Set(control.OnboardingStepProviderSetup)
			st.ChooseAISubview.Set("server")
			st.ServerURLDraft.Set("http://192.168.1.20:11434/v1")
			st.ServerNoAnswer.Set(true)
		}},
		{"access", "darwin", LangEN, func(st *OnboardingUIState) {
			st.Step.Set(control.OnboardingStepPermissions)
		}},
		{"access_drag", "darwin", LangEN, func(st *OnboardingUIState) {
			st.Step.Set(control.OnboardingStepPermissions)
			st.AccessDragHelperActive.Set(true)
		}},
		{"access_done", "darwin", LangEN, func(st *OnboardingUIState) {
			st.Step.Set(control.OnboardingStepPermissions)
			st.ScreenPermStatus.Set("granted")
			st.AccessPermStatus.Set("granted")
		}},
		{"linux_share", "linux", LangEN, func(st *OnboardingUIState) {
			st.Step.Set(control.OnboardingStepPermissions)
		}},
		{"shortcut", "darwin", LangEN, func(st *OnboardingUIState) {
			st.Step.Set(control.OnboardingStepShortcut)
		}},
		{"shortcut_done", "windows", LangEN, func(st *OnboardingUIState) {
			st.Step.Set(control.OnboardingStepShortcut)
			st.ShortcutPressed.Set(true)
		}},
		{"practice_1", "darwin", LangEN, func(st *OnboardingUIState) {
			st.Step.Set(control.OnboardingStepPractice)
			st.PracticeActiveIdx.Set(0)
		}},
		{"practice_2", "darwin", LangEN, func(st *OnboardingUIState) {
			st.Step.Set(control.OnboardingStepPractice)
			st.PracticeActiveIdx.Set(1)
			st.CoachTaskCircleDone.Set(true)
		}},
		{"practice_3", "darwin", LangEN, func(st *OnboardingUIState) {
			st.Step.Set(control.OnboardingStepPractice)
			st.PracticeActiveIdx.Set(2)
			st.CoachTaskCircleDone.Set(true)
			st.CoachTaskSkillDone.Set(true)
		}},
		{"ready", "darwin", LangEN, func(st *OnboardingUIState) {
			st.Step.Set(control.OnboardingStepComplete)
			st.ChatGPTConnected.Set(true)
			st.ScreenPermStatus.Set("granted")
			st.AccessPermStatus.Set("granted")
		}},
		{"off_ready", "darwin", LangEN, func(st *OnboardingUIState) {
			st.Step.Set(control.OnboardingStepComplete)
			st.ProviderSkippedFlag.Set(true)
			st.ScreenPermStatus.Set("denied")
			st.MicPermStatus.Set("denied")
		}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			st := NewOnboardingUIState(mygoui.NewSignal(tc.lang), control.DefaultOnboardingState(), control.PermissionSnapshot{
				ScreenRecording: "not_determined",
				Accessibility:   "not_determined",
				Microphone:      "not_determined",
			})
			storeOff := false
			st.storeModeForTest = &storeOff
			st.osOverride = tc.goos
			st.ReduceMotion.Set(true)
			tc.setup(st)

			tt := mygoui.NewTester(func() { RenderOnboarding(st) }, osSetupWidth, osSetupHeight)
			defer tt.Close()
			tt.Frame()
			tt.Advance(200 * time.Millisecond)
			tt.Frame()

			if tt.SurfaceScrollsAt(mygoui.Point{X: 360, Y: 300}, -60) || tt.SurfaceScrollsAt(mygoui.Point{X: 360, Y: 300}, 60) {
				t.Fatalf("vertical overflow scroll detected at 720x596 for %s", tc.name)
			}
			if len(tt.Untracked()) > 0 || len(tt.StaticEffects()) > 0 {
				t.Fatalf("reactivity warnings for %s: untracked=%v static=%v", tc.name, tt.Untracked(), tt.StaticEffects())
			}
		})
	}
}

func TestOpenskySetup_4AKeyAutoDetectionAndZeroSecretLeak(t *testing.T) {
	mygoui.TakeTurn(t)
	st := NewOnboardingUIState(mygoui.NewSignal(LangEN), control.OnboardingState{Step: control.OnboardingStepProviderSetup}, control.PermissionSnapshot{})
	st.osOverride = "darwin"
	st.ChooseAISubview.Set("apikey")
	tt := mygoui.NewTester(func() { RenderOnboarding(st) }, osSetupWidth, osSetupHeight)
	defer tt.Close()

	keyCases := []struct {
		name      string
		rawKey    string
		secretTag string
		wantText  string
	}{
		{"google", "AIzaSyCANARY_GOOGLE_99", "CANARY_GOOGLE_99", "Google"},
		{"openrouter", "sk-or-v1-CANARY_OR_99", "CANARY_OR_99", "OpenRouter"},
		{"vercel", "vck_CANARY_VERCEL_99", "CANARY_VERCEL_99", "Vercel"},
		{"openai", "sk-proj-CANARY_OAI_99", "CANARY_OAI_99", "OpenAI"},
		{"doubao", "ark-CANARY_ARK_99", "CANARY_ARK_99", "Doubao"},
		{"bailian", "sk-sp-CANARY_BL_99", "CANARY_BL_99", "Bailian"},
	}
	for _, kc := range keyCases {
		st.KeyAmbiguousChoice.Set("")
		st.APIKeyDraft.Set(kc.rawKey)
		tt.Frame()
		all := strings.Join(tt.Texts(), " | ")
		if !strings.Contains(all, kc.wantText) {
			t.Errorf("%s: expected detected provider %q, texts=%s", kc.name, kc.wantText, all)
		}
		if strings.Contains(all, kc.secretTag) {
			t.Errorf("%s: SECRET LEAK detected in UI text: %s", kc.name, all)
		}
	}

	// Google key selects Gemini 4 Live with Suggested badge.
	st.APIKeyDraft.Set("AIzaSySuggestCheck")
	tt.Frame()
	if !tt.HasText("Gemini 4 Live") || !tt.HasText("Suggested") {
		t.Fatalf("expected Gemini 4 Live + Suggested badge for Google key, texts=%v", tt.Texts())
	}

	// Generic sk- key triggers key-which disambiguation pills including domestic + global vendors.
	st.KeyAmbiguousChoice.Set("")
	st.APIKeyDraft.Set("sk-genericAmbiguous99")
	tt.Frame()
	for _, cand := range []string{"OpenAI", "DeepSeek", "Bailian", "SiliconFlow", "OpenCode Go", "TrustedRouter"} {
		if !tt.HasText(cand) {
			t.Errorf("key-which missing disambiguation candidate %q, texts=%v", cand, tt.Texts())
		}
	}
	if err := tt.Click("DeepSeek"); err != nil {
		t.Fatalf("click DeepSeek candidate: %v", err)
	}
	tt.Frame()
	if st.KeyAmbiguousChoice.Get() != config.PlatformDeepSeek {
		t.Fatalf("expected KeyAmbiguousChoice=deepseek, got %q", st.KeyAmbiguousChoice.Get())
	}
	if !tt.HasText("DeepSeek Flash") {
		t.Fatalf("expected DeepSeek Flash suggested model after disambiguation, texts=%v", tt.Texts())
	}
}

func TestOpenskySetup_AI8ServerURLValidation(t *testing.T) {
	mygoui.TakeTurn(t)
	st := NewOnboardingUIState(mygoui.NewSignal(LangEN), control.OnboardingState{Step: control.OnboardingStepProviderSetup}, control.PermissionSnapshot{})
	st.osOverride = "darwin"
	st.ChooseAISubview.Set("server")
	tt := mygoui.NewTester(func() { RenderOnboarding(st) }, osSetupWidth, osSetupHeight)
	defer tt.Close()

	// Loopback HTTP: allowed with NO amber LAN warning or error.
	st.ServerURLDraft.Set("http://localhost:11434/v1")
	tt.Frame()
	if _, warn := tt.Find("Server LAN warning"); warn {
		t.Fatal("loopback http://localhost must not display LAN warning")
	}
	if _, errBanner := tt.Find("Server URL error"); errBanner {
		t.Fatal("loopback http://localhost must not display URL error")
	}

	// Private LAN HTTP: allowed WITH amber warning.
	st.ServerURLDraft.Set("http://192.168.1.20:11434/v1")
	tt.Frame()
	if _, warn := tt.Find("Server LAN warning"); !warn {
		t.Fatalf("private LAN http:// must display amber warning, texts=%v", tt.Texts())
	}

	// Public plaintext HTTP: rejected fail-closed!
	st.ServerURLDraft.Set("http://example.com/v1")
	tt.Frame()
	if _, errBanner := tt.Find("Server URL error"); !errBanner {
		t.Fatalf("public plaintext http:// must be rejected with error banner, texts=%v", tt.Texts())
	}
	connectCalls := 0
	st.OnConnectServer = func(url, key string) { connectCalls++ }
	_ = tt.Click(openskyCopyFor(LangEN, "darwin").Connect)
	if connectCalls != 0 {
		t.Fatalf("public plaintext http:// must disable Connect, got %d calls", connectCalls)
	}
}

func TestOpenskySetup_TypographyFloorAndSkyAnimationAndTokens(t *testing.T) {
	// Every Opensky typography constant strictly >= 13px.
	for name, sz := range map[string]float32{
		"display": osTypeDisplay,
		"title":   osTypeTitle,
		"heading": osTypeHeading,
		"lead":    osTypeLead,
		"body":    osTypeBody,
		"label":   osTypeLabel,
		"caption": osTypeCaption,
		"keycap":  s.Resolve(styleKeycap).FontSize(),
	} {
		if sz < 13 {
			t.Errorf("typography token %s = %.1fpx, want >= 13px", name, sz)
		}
	}

	// Exact cubic-bezier(0.2, 0.8, 0.2, 1) ease-out curve invariants.
	if osEaseOutCubicBezier(0) != 0 || osEaseOutCubicBezier(1) != 1 {
		t.Fatal("cubic-bezier endpoints must be 0 and 1")
	}
	mid := osEaseOutCubicBezier(0.25)
	if mid <= 0.40 || mid >= 0.99 {
		t.Fatalf("cubic-bezier(0.2,0.8,0.2,1) at 0.25 = %.3f, expected fast ease-out rise", mid)
	}

	// ReduceTransparency returns exact solid #1a2a4d.
	if got := openskySurfaceColor(true); got != osRGBA(0x1a, 0x2a, 0x4d, 0xff) {
		t.Fatalf("ReduceTransparency surface = %+v, want #1a2a4d", got)
	}

	// Sky animation runs during transition and stops cleanly (0fps idle) when settled or reduced-motion.
	mygoui.TakeTurn(t)
	st := NewOnboardingUIState(mygoui.NewSignal(LangEN), control.OnboardingState{Step: control.OnboardingStepWelcome}, control.PermissionSnapshot{})
	tt := mygoui.NewTester(func() { RenderOnboarding(st) }, osSetupWidth, osSetupHeight)
	defer tt.Close()
	tt.Frame()
	if st.sky.animating || st.sky.altSig.Get() != 0 {
		t.Fatalf("initial sky must rest at 0.00 idle, animating=%v alt=%.2f", st.sky.animating, st.sky.altSig.Get())
	}

	st.Step.Set(control.OnboardingStepComplete)
	tt.Frame()
	if !st.sky.animating {
		t.Fatal("expected sky to animate when advancing from Welcome to Complete")
	}
	tt.Advance(1500 * time.Millisecond)
	tt.Frame()
	if st.sky.animating {
		t.Fatal("expected sky animation to settle and stop (0fps idle) after 1400ms")
	}
	if math.Abs(st.sky.altSig.Get()-1.0) > 1e-3 {
		t.Fatalf("expected sky altitude settled at 1.00, got %.4f", st.sky.altSig.Get())
	}

	// ReduceMotion snaps instantly without scheduling animation.
	st.ReduceMotion.Set(true)
	st.Step.Set(control.OnboardingStepWelcome)
	tt.Frame()
	if st.sky.animating || st.sky.altSig.Get() != 0 {
		t.Fatalf("ReduceMotion must snap sky immediately to 0.00, animating=%v alt=%.2f", st.sky.animating, st.sky.altSig.Get())
	}
}

func TestOpenskySetup_InteractiveFlowWindowsSkipAndPracticeCoach(t *testing.T) {
	mygoui.TakeTurn(t)

	// 1. VoiceTry card click transitions to VoiceHeard and scrolls content cleanly.
	st := NewOnboardingUIState(mygoui.NewSignal(LangEN), control.OnboardingState{Step: control.OnboardingStepVoiceTry}, control.PermissionSnapshot{})
	st.osOverride = "darwin"
	tt := mygoui.NewTester(func() { RenderOnboarding(st) }, osSetupWidth, osSetupHeight)
	defer tt.Close()
	tt.Frame()
	oc := openskyCopyFor(LangEN, "darwin")
	if err := tt.Click(oc.VoiceTryCardTitle); err != nil {
		t.Fatalf("click voice-try card: %v", err)
	}
	tt.Frame()
	if !st.VoiceTryHeard.Get() || !tt.HasText(oc.VoiceHeardTitle) || !tt.HasText(oc.Continue) {
		t.Fatalf("expected voice-heard transition after scroll trigger, texts=%v", tt.Texts())
	}

	// 2. Windows automatically skips OnboardingStepPermissions straight to Shortcut with Ctrl/Space keycaps.
	st.osOverride = "windows"
	st.Step.Set(control.OnboardingStepPermissions)
	tt.Frame()
	winOC := openskyCopyFor(LangEN, "windows")
	if !tt.HasText(winOC.ShortcutTitle) || !tt.HasText("Ctrl") || !tt.HasText("Space") {
		t.Fatalf("Windows must skip Permissions to Shortcut with Ctrl+Space, texts=%v", tt.Texts())
	}
	if err := tt.Click("Space"); err != nil {
		t.Fatalf("click Space keycap: %v", err)
	}
	tt.Frame()
	if !st.ShortcutPressed.Get() || !tt.HasText(winOC.ShortcutDoneTitle) {
		t.Fatalf("expected shortcut-done after clicking keycap, texts=%v", tt.Texts())
	}

	// 3. Standalone PracticeCoachWindowOptions obeys platform safety invariants and dot/Skip->Continue flow.
	pc := NewPracticeCoachState(LangEN)
	pcOpts := PracticeCoachWindowOptions(pc)
	if !pcOpts.Frameless || !pcOpts.Transparent || !pcOpts.Panel || !pcOpts.DisableFocus {
		t.Fatalf("PracticeCoachWindowOptions must be frameless transparent DisableFocus Panel: %+v", pcOpts)
	}
	if pcOpts.Vibrancy != PlatformVibrancyForOS(runtime.GOOS, true) || pcOpts.CornerRadius != PlatformFloatingCornerRadius(runtime.GOOS) {
		t.Fatalf("PracticeCoachWindowOptions violated platform vibrancy/radius policy: %+v", pcOpts)
	}

	pcTT := mygoui.NewTester(func() { RenderPracticeCoach(pc) }, osPracticeCoachWidth, osPracticeCoachHeight)
	defer pcTT.Close()
	pcTT.Frame()
	if !pcTT.HasText(oc.Practice1Title) || !pcTT.HasText(oc.Skip) {
		t.Fatalf("expected Practice 1 + Skip, texts=%v", pcTT.Texts())
	}
	pc.TasksDone.Set([3]bool{true, false, false})
	pcTT.Frame()
	if !pcTT.HasText(oc.Continue) {
		t.Fatalf("expected Skip to become Continue when task done, texts=%v", pcTT.Texts())
	}
	if err := pcTT.Click(oc.Continue); err != nil {
		t.Fatalf("click PracticeCoach Continue: %v", err)
	}
	pcTT.Frame()
	if pc.TaskIndex.Get() != 1 || !pcTT.HasText(oc.Practice2Title) {
		t.Fatalf("expected advance to Practice task 2, idx=%d texts=%v", pc.TaskIndex.Get(), pcTT.Texts())
	}
	if len(pcTT.Untracked()) > 0 || len(pcTT.StaticEffects()) > 0 {
		t.Fatalf("PracticeCoach reactivity warnings: untracked=%v static=%v", pcTT.Untracked(), pcTT.StaticEffects())
	}
}

func TestOpenskySetup_CopyHygieneRules(t *testing.T) {
	// Zero exclamation marks, zero "please", zero "oops", and platform-native terminology.
	for _, lang := range []Language{LangEN, LangZH, LangZHTW, LangKO, LangJA, LangDE, LangES, LangFR} {
		for _, goos := range []string{"darwin", "windows", "linux"} {
			oc := openskyCopyFor(lang, goos)
			allStrings := []string{
				oc.WelcomeTitle, oc.WelcomeBody, oc.WelcomeCTA,
				oc.MicTitle, oc.MicBody, oc.VoiceTryTitle, oc.VoiceHeardBody,
				oc.AITitle, oc.AISub, oc.LocalCardTitle, oc.KeyEncryptedGen,
				oc.ServerPrivacy, oc.AccessTitle, oc.ReadyTitle, oc.ReadyStartBtn,
			}
			for _, str := range allStrings {
				if strings.Contains(str, "!") || strings.Contains(str, "！") {
					t.Errorf("lang=%s os=%s copy rule forbids exclamation mark: %q", lang, goos, str)
				}
				if lang == LangEN {
					low := strings.ToLower(str)
					if strings.Contains(low, "please") || strings.Contains(low, "oops") {
						t.Errorf("lang=%s os=%s copy rule forbids please/oops: %q", lang, goos, str)
					}
				}
			}
			if lang == LangEN {
				switch goos {
				case "darwin":
					if !strings.Contains(oc.LocalCardTitle, "this Mac") {
						t.Errorf("darwin copy must say 'this Mac', got %q", oc.LocalCardTitle)
					}
				case "windows":
					if !strings.Contains(oc.LocalCardTitle, "this PC") {
						t.Errorf("windows copy must say 'this PC', got %q", oc.LocalCardTitle)
					}
				case "linux":
					if !strings.Contains(oc.LocalCardTitle, "this computer") {
						t.Errorf("linux copy must say 'this computer', got %q", oc.LocalCardTitle)
					}
				}
			}
		}
	}
}
