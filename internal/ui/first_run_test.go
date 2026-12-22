package ui

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	mygoui "github.com/egoist/mygo/ui"

	"github.com/web-casa/divemakeup/internal/buildflags"
	"github.com/web-casa/divemakeup/internal/config"
	"github.com/web-casa/divemakeup/internal/control"
	"github.com/web-casa/divemakeup/internal/domain"
	"github.com/web-casa/divemakeup/internal/engine/tutor"
)

func newFirstRunApp(t *testing.T) *DesktopApp {
	t.Helper()
	store, err := config.NewStore(filepath.Join(t.TempDir(), "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	mgr := NewOverlayManager(0, true)
	for _, sb := range tutor.AllSandboxes() {
		if _, err := mgr.BindDisplay(sb.DisplayID, sb.LogicalSize, domain.Point{}, 0); err != nil {
			t.Fatal(err)
		}
	}
	core := NewSessionCore(SessionCoreOptions{ConfigStore: store, OverlayManager: mgr, Secrets: newFakeSecretStore()})
	t.Cleanup(func() { core.Close() })
	return &DesktopApp{Core: core, OverlayManager: mgr, Epochs: core.epochs}
}

func TestFirstRun_HelpModePolicy(t *testing.T) {
	if buildflags.DisableControlledExecution {
		t.Skip("store builds have no operate mode")
	}
	exec := func(m config.ExecutionStartupMode, tier config.ApprovalPolicyTier) config.ExecutionConfig {
		return config.ExecutionConfig{StartupMode: m, ApprovalTier: tier}
	}
	for _, tc := range []struct {
		name    string
		choice  OnboardingHelpMode
		cfg     config.ExecutionConfig
		mode    config.ExecutionStartupMode
		tier    config.ApprovalPolicyTier
		changed bool
	}{
		{"fresh auto operate", HelpModeOperate, exec(config.ExecutionModeAuto, config.ApprovalPolicyRelaxedSafe), config.ExecutionModeAuto, config.ApprovalPolicyRelaxedSafe, false},
		{"fresh auto to guide", HelpModeGuide, exec(config.ExecutionModeAuto, config.ApprovalPolicyRelaxedSafe), config.ExecutionModeReadOnly, config.ApprovalPolicyRelaxedSafe, true},
		{"readonly guide", HelpModeGuide, exec(config.ExecutionModeReadOnly, config.ApprovalPolicyRelaxedSafe), config.ExecutionModeReadOnly, config.ApprovalPolicyRelaxedSafe, false},
		{"readonly operate", HelpModeOperate, exec(config.ExecutionModeReadOnly, config.ApprovalPolicyRelaxedSafe), config.ExecutionModeAuto, config.ApprovalPolicyRelaxedSafe, true},
		{"keeps approval mode", HelpModeOperate, exec(config.ExecutionModeApproval, config.ApprovalPolicyStrict), config.ExecutionModeApproval, config.ApprovalPolicyStrict, false},
		{"never enters full auto", HelpModeOperate, exec(config.ExecutionModeReadOnly, config.ApprovalPolicyFullAuto), config.ExecutionModeAuto, config.ApprovalPolicyRelaxedSafe, true},
		{"unknown choice is guide", "", exec(config.ExecutionModeAuto, ""), config.ExecutionModeReadOnly, config.ApprovalPolicyRelaxedSafe, true},
	} {
		mode, tier, changed := resolveHelpModePolicy(tc.choice, tc.cfg)
		if mode != tc.mode || tier != tc.tier || changed != tc.changed {
			t.Errorf("%s: got (%s, %s, %v)", tc.name, mode, tier, changed)
		}
	}
}

func TestFirstRun_HelpModeChoicePersists(t *testing.T) {
	if buildflags.DisableControlledExecution {
		t.Skip("store builds have no operate mode")
	}
	app := newFirstRunApp(t)
	mode := func() config.ExecutionStartupMode { return app.Core.Config().Execution.EffectiveStartupMode() }
	app.applyOnboardingHelpMode(HelpModeGuide)
	waitForCondition(t, 2*time.Second, "guide choice saved", func() bool { return mode() == config.ExecutionModeReadOnly })
	app.applyOnboardingHelpMode(HelpModeOperate)
	waitForCondition(t, 2*time.Second, "operate choice saved", func() bool { return mode() == config.ExecutionModeAuto })
	app.applyOnboardingHelpMode(HelpModeGuide)
	waitForCondition(t, 2*time.Second, "guide choice saved again", func() bool { return mode() == config.ExecutionModeReadOnly })
}

func TestFirstRun_OnboardingAsksOnlyForNeededPermissions(t *testing.T) {
	if buildflags.DisableControlledExecution {
		t.Skip("store builds have no operate mode")
	}
	mygoui.TakeTurn(t)
	st := NewOnboardingUIState(mygoui.NewSignal(LangEN), control.DefaultOnboardingState(),
		control.PermissionSnapshot{ScreenRecording: "granted", Microphone: "granted"})
	st.osOverride = "darwin"
	st.ShowExecPermRows = true
	if st.HelpMode.Get() != HelpModeOperate {
		t.Fatalf("operate must be preselected on direct builds, got %q", st.HelpMode.Get())
	}
	tt := mygoui.NewTester(func() { RenderOnboarding(st) }, osSetupWidth, osSetupHeight)
	defer tt.Close()
	tt.Frame()

	// Opensky 0.9.9 Access step renders exact 2 plain-human rows: "Click and type" + "See your screen".
	oc := openskyCopyFor(LangEN, "darwin")
	st.Step.Set(control.OnboardingStepPermissions)
	st.ScreenPermStatus.Set("not_determined")
	st.AccessPermStatus.Set("not_determined")
	tt.Frame()
	if !tt.HasText(oc.AccessClickTitle) || !tt.HasText(oc.AccessScreenTitle) {
		t.Fatalf("expected 2-row Opensky Access sheet (%q, %q), got: %v", oc.AccessClickTitle, oc.AccessScreenTitle, tt.Texts())
	}
	if !tt.HasText(oc.AccessOpenBtn) || !tt.HasText(oc.NotNow) {
		t.Fatalf("expected Open System Settings + Not now controls: %v", tt.Texts())
	}
	// When both permissions are granted, Access switches to completion state with Continue.
	st.ScreenPermStatus.Set("granted")
	st.AccessPermStatus.Set("granted")
	tt.Frame()
	if !tt.HasText(oc.AccessDoneTitle) || !tt.HasText(oc.Continue) {
		t.Fatalf("expected granted Access sheet (%q + %q), got: %v", oc.AccessDoneTitle, oc.Continue, tt.Texts())
	}
}

func TestFirstRun_SafetyNoticeMatchesMode(t *testing.T) {
	if buildflags.DisableControlledExecution {
		t.Skip("store builds are always read-only")
	}
	mygoui.TakeTurn(t)
	oc := osCopyFor(LangEN)
	// Opensky 0.9.9 QSSafety uses 3 Ask-before radio tiers:
	// "" / relaxed_safe -> Only when it matters (shows AskAlwaysStopHint)
	// standard / strict -> Every click and keystroke (shows AskAlwaysStopHint)
	// full_auto -> Never (shows AskNeverWarn)
	cases := []struct {
		tier     string
		wantWarn bool
	}{
		{"", false},
		{"relaxed_safe", false},
		{"standard", false},
		{"strict", false},
		{"full_auto", true},
	}
	for _, tc := range cases {
		qs := NewQuickSettingsState(LangEN)
		qs.ExecMode.Set(tc.tier != "")
		qs.ApprovalTier.Set(tc.tier)
		qs.goPage(QSSafety)
		tt := mygoui.NewTester(func() { RenderQuickSettings(qs) }, QuickSettingsDrawerWidth, 560)
		tt.Frame()
		for _, want := range []string{oc.AskMattersTitle, oc.AskEveryTitle, oc.AskNeverTitle} {
			if !tt.HasText(want) {
				t.Errorf("tier %q: missing radio option %q", tc.tier, want)
			}
		}
		if gotWarn := tt.HasText(oc.AskNeverWarn); gotWarn != tc.wantWarn {
			t.Errorf("tier %q: AskNeverWarn shown=%v, want %v", tc.tier, gotWarn, tc.wantWarn)
		}
		if gotStop := tt.HasText(oc.AskAlwaysStopHint); gotStop != !tc.wantWarn {
			t.Errorf("tier %q: AskAlwaysStopHint shown=%v, want %v", tc.tier, gotStop, !tc.wantWarn)
		}
		tt.Close()
	}
}

func TestFirstRun_AccessNamesMissingControlPermissions(t *testing.T) {
	if buildflags.DisableControlledExecution {
		t.Skip("store builds never request control permissions")
	}
	mygoui.TakeTurn(t)
	qs := NewQuickSettingsState(LangZH)
	qs.ScreenPermissionOK.Set(true)
	qs.MicPermissionOK.Set(true)
	qs.ExecPermNeeded.Set("both")
	tt := mygoui.NewTester(func() { RenderQuickSettings(qs) }, QuickSettingsDrawerWidth, 640)
	defer tt.Close()
	tt.Frame()
	if !tt.HasText("未开启：辅助功能、输入监控") || tt.HasText(v070For(LangZH).QSAccessAllSet) {
		t.Fatalf("missing control permissions not reported: %v", tt.Texts())
	}
	qs.ExecPermNeeded.Set("")
	tt.Frame()
	if !tt.HasText(v070For(LangZH).QSAccessAllSet) {
		t.Fatalf("expected all set: %v", tt.Texts())
	}
}

func TestFirstRun_NoAIQuestionIsNotAnsweredByPractice(t *testing.T) {
	app := newFirstRunApp(t)
	ctx := context.Background()
	if _, err := app.SubmitActivePrompt(ctx, "how do I fix this error"); !errors.Is(err, errAINotConnected) {
		t.Fatalf("no session: err = %v", err)
	}
	// In default AI Auto mode with unconfigured ProviderMock (no planner, no CLI bridge),
	// real questions must still surface errAINotConnected instead of silently failing or running practice.
	if !buildflags.DisableControlledExecution {
		app.execModeActive.Store(true)
		if _, err := app.SubmitActivePrompt(ctx, "open settings"); !errors.Is(err, errAINotConnected) {
			t.Fatalf("exec mode with no AI: err = %v, want errAINotConnected", err)
		}
		app.execModeActive.Store(false)
	}
	// Startup pre-starts a practice session, which must not answer real questions either.
	if err := app.StartSandbox(ctx, tutor.SandboxFlyerAnnotateID); err != nil {
		t.Fatal(err)
	}
	if _, err := app.SubmitActivePrompt(ctx, "how do I fix this error"); !errors.Is(err, errAINotConnected) {
		t.Fatalf("hidden practice session: err = %v", err)
	}
	app.sandboxVisible.Store(true)
	if _, err := app.SubmitActivePrompt(ctx, "check the flyer"); err != nil {
		t.Fatalf("open practice window: %v", err)
	}
}

func TestFirstRun_NoAICardActions(t *testing.T) {
	mygoui.TakeTurn(t)
	qi := NewQuickInputState(LangEN)
	var connected int
	var submitted []string
	var local []LocalCommandAction
	qi.OnConnectAI = func() { connected++ }
	qi.OnSubmit = func(text string) { submitted = append(submitted, text); qi.AINotConnected.Set(true) }
	qi.OnLocalCommand = func(cmd LocalCommandAction) bool { local = append(local, cmd); return true }
	_, before := qi.DesiredSize()
	tt := mygoui.NewTester(func() { RenderQuickInput(qi) }, 400, 300)
	defer tt.Close()
	oc := osCopyFor(LangEN)
	v := v070For(LangEN)
	title := v.QSAINotSetUp
	for i, lbl := range []string{v.QSAIConfigureKeyBtn, oc.NotNow} {
		qi.AINotConnected.Set(true)
		tt.Frame()
		if _, h := qi.DesiredSize(); h <= before || !tt.HasText(title) {
			t.Fatalf("card %d missing or window did not grow: %v", i, tt.Texts())
		}
		if err := tt.Click(lbl); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		if tt.HasText(title) {
			t.Fatalf("card must close after %q", lbl)
		}
	}
	if connected != 1 {
		t.Fatalf("connected=%d, want 1", connected)
	}
	if len(submitted) != 0 || len(local) != 0 || strings.TrimSpace(qi.Draft.Get()) != "" {
		t.Fatal("card buttons must not submit anything")
	}
}

func TestFirstRun_PrimaryModelReadyForMockAndConfigured(t *testing.T) {
	mygoui.TakeTurn(t)
	cfg := config.DefaultConfig()
	cfg.Provider.Active = config.ProviderMock
	st := NewSettingsState(mygoui.NewSignal(LangZH), cfg, false, nil)
	if primaryModelReady(st) {
		t.Fatal("ProviderMock must NOT be marked ready")
	}
	tt := mygoui.NewTester(func() { RenderSettings(st) }, 960, 660)
	defer tt.Close()
	st.ActiveTab.Set(TabModels)
	tt.Frame()
	if !tt.HasText(v050Label(LangZH, "badge_required")) {
		t.Fatalf("fresh ProviderMock install must display badge_required on rail/header: %v", tt.Texts())
	}

	// Switching to custom loopback endpoint marks primary model ready.
	st.Provider.Set(string(config.ProviderCustom))
	st.CustomBaseURL.Set("http://127.0.0.1:11434/v1")
	if !primaryModelReady(st) {
		t.Fatal("loopback ProviderCustom must be marked ready")
	}

	// Switching to Qwen requires a saved key.
	st.Provider.Set(string(config.ProviderQwen))
	if primaryModelReady(st) {
		t.Fatal("ProviderQwen without key must NOT be marked ready")
	}
	st.OnCheckKey = func(k config.SecretKey) (bool, error) { return k == config.SecretKeyQwenAPIKey, nil }
	st.refreshAllKeyStatuses()
	if !primaryModelReady(st) {
		t.Fatal("ProviderQwen with saved key must be marked ready")
	}
}

func TestFirstRun_ActiveMockNonSandboxStillAINotConnected(t *testing.T) {
	core, _, _ := newV073TestEnv(t, config.ProviderMock, &preparingProbeObserver{}, nil, nil, SessionCoreCallbacks{
		OnPrepareLiveCaptureProtection: func(bool) bool { return true },
	})
	app := &DesktopApp{Core: core, Epochs: core.epochs}
	ctx := context.Background()
	if err := app.Core.StartLiveSession(ctx); err != nil {
		t.Fatalf("StartLiveSession(Mock): %v", err)
	}
	pol, active := app.Core.ActivePolicy()
	if !active || pol.Provider() != config.ProviderMock {
		t.Fatalf("expected active ProviderMock session, got active=%v provider=%q", active, pol.Provider())
	}
	if app.Core.ActiveSandboxID() != "" {
		t.Fatalf("expected non-sandbox live session, got sandboxID=%q", app.Core.ActiveSandboxID())
	}
	if !app.aiNotConnected() {
		t.Fatal("active non-sandbox ProviderMock session must still report aiNotConnected() == true")
	}
	if _, err := app.SubmitActivePrompt(ctx, "how do I export PDF?"); !errors.Is(err, errAINotConnected) {
		t.Fatalf("SubmitActivePrompt with active non-sandbox ProviderMock: err = %v, want errAINotConnected", err)
	}
}

func TestFirstRun_NoAICard8LocalesAndHeight(t *testing.T) {
	if islandSheetNoAICardH < 140 {
		t.Fatalf("islandSheetNoAICardH = %d, want >= 140 for wrapped de/es/fr copy", islandSheetNoAICardH)
	}
	for _, lang := range []Language{LangZH, LangZHTW, LangEN, LangJA, LangDE, LangKO, LangES, LangFR} {
		t.Run(string(lang), func(t *testing.T) {
			mygoui.TakeTurn(t)
			qi := NewQuickInputState(lang)
			_, before := qi.DesiredSize()
			qi.AINotConnected.Set(true)
			_, after := qi.DesiredSize()
			if after-before < 140 {
				t.Fatalf("lang %s: expected height delta >= 140, got %d (%d -> %d)", lang, after-before, before, after)
			}
			tt := mygoui.NewTester(func() { RenderQuickInput(qi) }, islandSheetCompactWidth, 320)
			defer tt.Close()
			tt.Frame()
			oc := osCopyFor(lang)
			v := v070For(lang)
			for _, want := range []string{v.QSAINotSetUp, v.QSAISwitchNote, oc.NotNow, v.QSAIConfigureKeyBtn} {
				if !tt.HasText(want) {
					t.Errorf("lang %s: missing %q in rendered Opensky recovery card", lang, want)
				}
			}
		})
	}
}

func TestFirstRun_HelpModeCardFullAutoAndRetryRace(t *testing.T) {
	if buildflags.DisableControlledExecution {
		t.Skip("store builds have no operate mode")
	}
	mygoui.TakeTurn(t)
	st := NewOnboardingUIState(mygoui.NewSignal(LangEN), control.DefaultOnboardingState(),
		control.PermissionSnapshot{ScreenRecording: "granted", Microphone: "granted"})
	st.FullAutoSaved.Set(true)
	st.HelpMode.Set(HelpModeOperate)
	tt := mygoui.NewTester(func() {
		mygoui.Dynamic(func() { renderHelpModeChoice(st, LangEN) })
	}, 620, 260)
	defer tt.Close()
	tt.Frame()
	if !tt.HasText(firstRunLabel(LangEN, "floor_full_body")) {
		t.Fatalf("expected floor_full_body when FullAutoSaved && HelpModeOperate selected")
	}

	st.HelpMode.Set(HelpModeGuide)
	tt.Frame()
	if tt.HasText(firstRunLabel(LangEN, "floor_full_body")) {
		t.Fatalf("floor_full_body must NOT appear when HelpModeGuide is selected")
	}

	// retryOnboardingExecution must respect in-flight UI selection HelpModeGuide even if on-disk config is still Auto.
	app := newFirstRunApp(t)
	app.Onboarding = st
	app.execPermAtomic.Store("input_monitoring")
	seqBefore := app.execPolicySeq.Load()
	// Config defaults to Auto (HelpModeOperate), while UI HelpMode is HelpModeGuide.
	app.retryOnboardingExecution()
	// Because HelpMode.Peek() != HelpModeOperate, retryOnboardingExecution must return early without spawning execution.
	if app.isExecModeActive() || app.execPolicySeq.Load() != seqBefore {
		t.Fatal("retryOnboardingExecution must not retry execution when UI HelpMode is HelpModeGuide")
	}
}

func TestFirstRun_ExternalConfigSyncIgnoresBenignUnknownField(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), "config.json")
	store, err := config.NewStore(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	core := NewSessionCore(SessionCoreOptions{ConfigStore: store, Secrets: newFakeSecretStore()})
	t.Cleanup(func() { core.Close() })
	app := &DesktopApp{Core: core, Epochs: core.epochs}

	// Write a valid config with an extra benign non-security field and readonly execution mode.
	raw := []byte(`{"schema_version":1,"provider":{"active":"mock"},"execution":{"startup_mode":"readonly"},"ui":{"future_widget":true}}`)
	if err := os.WriteFile(cfgPath, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := config.ParseStoreJSON(raw); err != nil {
		t.Fatalf("ParseStoreJSON rejected benign field: %v", err)
	}
	app.syncExternalExecutionConfigOnce()
	if got := app.Core.Config().Execution.EffectiveStartupMode(); got != config.ExecutionModeReadOnly {
		t.Fatalf("expected external config with benign unknown field to sync read_only, got %q", got)
	}
	doc := RunDoctor(context.Background(), cfgPath)
	if !doc.ConfigValid || doc.ConfigErr != "" {
		t.Fatalf("RunDoctor must accept benign unknown field via ParseStoreJSON, got valid=%v err=%q", doc.ConfigValid, doc.ConfigErr)
	}
}
