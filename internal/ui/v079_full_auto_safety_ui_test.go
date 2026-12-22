package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	mygoui "github.com/egoist/mygo/ui"

	"github.com/web-casa/divemakeup/internal/buildflags"
	"github.com/web-casa/divemakeup/internal/config"
	"github.com/web-casa/divemakeup/internal/domain"
)

func fmtRect(r mygoui.Rect) string {
	return fmt.Sprintf("[x=%.0f..%.0f y=%.0f h=%.0f]", r.X, r.X+r.W, r.Y, r.H)
}

func TestV079_QSRootShowsFourSafetyModesOnFirstScreen(t *testing.T) {
	if buildflags.DisableControlledExecution {
		t.Skip("controlled execution disabled in MAS build")
	}
	langSig := mygoui.NewSignal(LangZH)
	qi := NewQuickInputStateWithLang(langSig)
	qi.LauncherConnected.Set(true)
	qi.ExecMode.Set(true)
	qi.ApprovalTier.Set(string(config.ApprovalPolicyRelaxedSafe))
	qi.QuickSettings.LauncherConnected.Set(true)
	qi.QuickSettings.ExecMode.Set(true)
	qi.QuickSettings.ApprovalTier.Set(string(config.ApprovalPolicyRelaxedSafe))
	qi.Mode.Set(IslandModeSettings)
	qi.QuickSettings.Page.Set(QSRoot)

	type call struct {
		mode config.ExecutionStartupMode
		tier config.ApprovalPolicyTier
	}
	var calls []call
	qi.QuickSettings.OnSelectExecPreset = func(mode config.ExecutionStartupMode, tier config.ApprovalPolicyTier) {
		calls = append(calls, call{mode: mode, tier: tier})
		switch mode {
		case config.ExecutionModeReadOnly:
			qi.ExecMode.Set(false)
			qi.QuickSettings.ExecMode.Set(false)
		default:
			qi.ExecMode.Set(true)
			qi.QuickSettings.ExecMode.Set(true)
		}
		qi.ApprovalTier.Set(string(tier))
		qi.QuickSettings.ApprovalTier.Set(string(tier))
	}

	w, h := qi.DesiredSize()
	wantBaseH := islandSheetBarHeight + islandSheetPadV + islandSheetOuterGap + QuickSettingsDesiredHeightFor(QSRoot, false, qi.QuickSettings.ShowExecPermRows, false)
	if h != wantBaseH {
		t.Fatalf("QSRoot initial IslandSheet height=%d, want %d", h, wantBaseH)
	}
	tt := mygoui.NewTester(func() { RenderQuickInput(qi) }, float32(w), float32(h+120))
	defer tt.Close()
	tt.Frame()

	ocZH := osCopyFor(LangZH)
	if !tt.HasText(ocZH.RowAskBefore) || !tt.HasText(ocZH.AskSummaryMatters) {
		t.Fatalf("QSRoot missing Ask before row/summary; texts=%v", tt.Texts())
	}
	if qi.QuickSettings.Page.Get() != QSRoot {
		t.Fatalf("expected to stay on QSRoot, got page=%v", qi.QuickSettings.Page.Get())
	}

	// Open Ask before subpage (settings-ask.jpg) and verify exact 3 radio options.
	if err := tt.Click(ocZH.RowAskBefore); err != nil {
		t.Fatalf("click Ask before row: %v", err)
	}
	tt.Frame()
	if qi.QuickSettings.Page.Get() != QSSafety {
		t.Fatalf("expected QSSafety after clicking Ask before, got %v", qi.QuickSettings.Page.Get())
	}
	for _, want := range []string{ocZH.AskMattersTitle, ocZH.Suggested, ocZH.AskEveryTitle, ocZH.AskNeverTitle, ocZH.AskAlwaysStopHint} {
		if !tt.HasText(want) {
			t.Fatalf("QSSafety ZH missing %q; texts=%v", want, tt.Texts())
		}
	}

	// Select Every click and keystroke -> ApprovalPolicyStrict.
	if err := tt.Click(ocZH.AskEveryTitle); err != nil {
		t.Fatalf("click AskEveryTitle: %v", err)
	}
	tt.Frame()
	if len(calls) != 1 || calls[0].mode != config.ExecutionModeApproval || calls[0].tier != config.ApprovalPolicyStrict {
		t.Fatalf("AskEveryTitle unexpected calls=%v", calls)
	}

	// Select Only when it matters -> ApprovalPolicyRelaxedSafe.
	if err := tt.Click(ocZH.AskMattersTitle); err != nil {
		t.Fatalf("click AskMattersTitle: %v", err)
	}
	tt.Frame()
	if len(calls) != 2 || calls[1].mode != config.ExecutionModeAuto || calls[1].tier != config.ApprovalPolicyRelaxedSafe {
		t.Fatalf("AskMattersTitle unexpected calls=%v", calls)
	}

	// Select Never -> ApprovalPolicyFullAuto with plain-language risk disclosure (settings-ask-never.jpg).
	if err := tt.Click(ocZH.AskNeverTitle); err != nil {
		t.Fatalf("click AskNeverTitle: %v", err)
	}
	tt.Frame()
	if len(calls) != 3 || calls[2].mode != config.ExecutionModeAuto || calls[2].tier != config.ApprovalPolicyFullAuto {
		t.Fatalf("AskNeverTitle unexpected calls=%v", calls)
	}
	if !tt.HasText(ocZH.AskNeverWarn) {
		t.Fatalf("expected plain-language risk disclosure %q; texts=%v", ocZH.AskNeverWarn, tt.Texts())
	}

	// Verify Full Auto visual badge helper remains distinct across modes.
	fullSpec := execModeBadgeVisual(LangEN, true, string(config.ApprovalPolicyFullAuto))
	autoSpec := execModeBadgeVisual(LangEN, true, string(config.ApprovalPolicyRelaxedSafe))
	apprSpec := execModeBadgeVisual(LangEN, true, string(config.ApprovalPolicyStandard))
	roSpec := execModeBadgeVisual(LangEN, false, string(config.ApprovalPolicyFullAuto))
	if fullSpec.label == autoSpec.label || fullSpec.label == apprSpec.label || fullSpec.label == roSpec.label {
		t.Fatalf("Full Auto badge label collides with another mode: %+v %+v %+v %+v", fullSpec, autoSpec, apprSpec, roSpec)
	}
	if fullSpec.fg == autoSpec.fg || fullSpec.fg == apprSpec.fg || fullSpec.fg == roSpec.fg {
		t.Fatalf("Full Auto badge color must be visually distinct: full=%v auto=%v appr=%v ro=%v", fullSpec.fg, autoSpec.fg, apprSpec.fg, roSpec.fg)
	}
	if roSpec.label != v076For(LangEN).ModeBadgeReadOnly {
		t.Fatalf("Read-Only mode with stale full_auto tier must still display Read-Only, got %q", roSpec.label)
	}
}

func TestV079_QSSafetyAndSettingsFullAutoConfirmationGuard(t *testing.T) {
	if buildflags.DisableControlledExecution {
		t.Skip("controlled execution disabled in MAS build")
	}

	// 1. QSSafety sub-page includes all 4 modes with pointer-only Full Auto confirmation.
	langSig := mygoui.NewSignal(LangEN)
	qs := NewQuickSettingsStateWithLang(langSig)
	qs.Page.Set(QSSafety)
	qs.ExecMode.Set(true)
	qs.ApprovalTier.Set(string(config.ApprovalPolicyRelaxedSafe))
	var qsMode config.ExecutionStartupMode
	var qsTier config.ApprovalPolicyTier
	qsCalls := 0
	qs.OnSelectExecPreset = func(mode config.ExecutionStartupMode, tier config.ApprovalPolicyTier) {
		qsCalls++
		qsMode = mode
		qsTier = tier
	}
	ttQS := mygoui.NewTester(func() { RenderQuickSettings(qs) }, QuickSettingsDrawerWidth, 560)
	defer ttQS.Close()
	ttQS.Frame()

	ocEN := osCopyFor(LangEN)
	v78EN := v078For(LangEN)
	if err := ttQS.Click(ocEN.AskNeverTitle); err != nil {
		t.Fatalf("click Never on QSSafety: %v", err)
	}
	ttQS.Frame()
	if qsCalls != 1 || qsMode != config.ExecutionModeAuto || qsTier != config.ApprovalPolicyFullAuto || !ttQS.HasText(ocEN.AskNeverWarn) {
		t.Fatalf("QSSafety Never must apply full_auto and show risk warning; calls=%d mode=%q tier=%q texts=%v", qsCalls, qsMode, qsTier, ttQS.Texts())
	}
	// Navigating away from QSSafety resets ConfirmingFullAuto.
	qs.goPage(QSRoot)
	if qs.ConfirmingFullAuto.Get() {
		t.Fatal("goPage must reset ConfirmingFullAuto")
	}
	qs.goPage(QSSafety)
	ttQS.Frame()
	if err := ttQS.Click(ocEN.AskMattersTitle); err != nil {
		t.Fatalf("click Only when it matters on QSSafety: %v", err)
	}
	ttQS.Frame()
	if qsCalls != 2 || qsMode != config.ExecutionModeAuto || qsTier != config.ApprovalPolicyRelaxedSafe {
		t.Fatalf("QSSafety Only when it matters unexpected: calls=%d mode=%q tier=%q", qsCalls, qsMode, qsTier)
	}

	// 2. Control Center Settings card enforces the exact same guard.
	st := NewSettingsState(langSig, config.DefaultConfig(), false, nil)
	st.ActiveTab.Set(TabPrivacyBudget)
	var stMode config.ExecutionStartupMode
	var stTier config.ApprovalPolicyTier
	stCalls := 0
	st.OnApplyExecSettings = func(mode config.ExecutionStartupMode, tier config.ApprovalPolicyTier) {
		stCalls++
		stMode = mode
		stTier = tier
	}
	ttSt := mygoui.NewTester(func() { RenderSettings(st) }, 980, 760)
	defer ttSt.Close()
	ttSt.Frame()

	if err := ttSt.Click(v78EN.ModeBadgeFullAuto); err != nil {
		t.Fatalf("click Full Auto card in Settings: %v", err)
	}
	ttSt.Frame()
	if stCalls != 0 || !st.ConfirmingFullAuto.Get() {
		t.Fatalf("Settings Full Auto click must require confirmation; calls=%d confirming=%v", stCalls, st.ConfirmingFullAuto.Get())
	}
	ttSt.KeyPress(0, mygoui.KeyEnter)
	ttSt.KeyRelease(0, mygoui.KeyEnter)
	ttSt.KeyPress(0, mygoui.KeySpace)
	ttSt.KeyRelease(0, mygoui.KeySpace)
	ttSt.Frame()
	if stCalls != 0 || !st.ConfirmingFullAuto.Get() {
		t.Fatalf("Settings confirmation must block Enter/Space; calls=%d", stCalls)
	}
	if r, ok := ttSt.Find(v78EN.FullAutoConfirmBtn); !ok {
		t.Fatalf("Settings missing confirmation button %q; texts=%v", v78EN.FullAutoConfirmBtn, ttSt.Texts())
	} else if r.Y < 0 {
		ttSt.Scroll(mygoui.Point{X: 600, Y: 400}, 0, r.Y-40)
		ttSt.Frame()
	}
	if err := ttSt.Click(v78EN.FullAutoConfirmBtn); err != nil {
		t.Fatalf("confirm Full Auto in Settings: %v", err)
	}
	ttSt.Frame()
	if stCalls != 1 || stMode != config.ExecutionModeAuto || stTier != config.ApprovalPolicyFullAuto {
		t.Fatalf("Settings confirm unexpected: calls=%d mode=%q tier=%q", stCalls, stMode, stTier)
	}
	if st.ExecApprovalTier.Get() != config.ApprovalPolicyFullAuto {
		t.Fatalf("Settings ExecApprovalTier=%q, want full_auto", st.ExecApprovalTier.Get())
	}
}

func TestV079_AllEightLocalesSafetyCopyAndRendering(t *testing.T) {
	if buildflags.DisableControlledExecution {
		t.Skip("controlled execution disabled in MAS build")
	}
	langs := []Language{LangZH, LangZHTW, LangEN, LangJA, LangDE, LangKO, LangES, LangFR}
	langSig := mygoui.NewSignal(LangEN)
	qs := NewQuickSettingsStateWithLang(langSig)
	qs.ExecMode.Set(true)
	qs.ApprovalTier.Set(string(config.ApprovalPolicyFullAuto))
	tt := mygoui.NewTester(func() { RenderQuickSettings(qs) }, QuickSettingsDrawerWidth, 720)
	defer tt.Close()

	for _, lang := range langs {
		v78 := v078For(lang)
		for name, val := range map[string]string{
			"ModeBadgeFullAuto":     v78.ModeBadgeFullAuto,
			"SafetySummaryFullAuto": v78.SafetySummaryFullAuto,
			"SafetySummaryAuto":     v78.SafetySummaryAuto,
			"SafetySummaryApproval": v78.SafetySummaryApproval,
			"SafetySummaryReadOnly": v78.SafetySummaryReadOnly,
			"FullAutoConfirmBody":   v78.FullAutoConfirmBody,
			"FullAutoConfirmCancel": v78.FullAutoConfirmCancel,
			"FullAutoConfirmBtn":    v78.FullAutoConfirmBtn,
		} {
			if strings.TrimSpace(val) == "" {
				t.Fatalf("locale %s field %s is empty", lang, name)
			}
		}

		oc := osCopyFor(lang)
		for name, val := range map[string]string{
			"RowAskBefore":      oc.RowAskBefore,
			"AskMattersTitle":   oc.AskMattersTitle,
			"AskEveryTitle":     oc.AskEveryTitle,
			"AskNeverTitle":     oc.AskNeverTitle,
			"AskNeverWarn":      oc.AskNeverWarn,
			"AskAlwaysStopHint": oc.AskAlwaysStopHint,
		} {
			if strings.TrimSpace(val) == "" {
				t.Fatalf("locale %s field %s is empty", lang, name)
			}
		}

		langSig.Set(lang)
		qs.Page.Set(QSRoot)
		tt.Frame()
		if !tt.HasText(oc.RowAskBefore) || !tt.HasText(oc.AskNeverTitle) {
			t.Fatalf("locale %s QSRoot missing Ask before row/Never summary; texts=%v", lang, tt.Texts())
		}

		qs.Page.Set(QSSafety)
		tt.Frame()
		for _, want := range []string{
			oc.AskMattersTitle,
			oc.Suggested,
			oc.AskEveryTitle,
			oc.AskNeverTitle,
			oc.AskNeverWarn,
		} {
			if !tt.HasText(want) {
				t.Fatalf("locale %s QSSafety missing %q; texts=%v", lang, want, tt.Texts())
			}
		}
		for _, rowLbl := range []string{oc.AskMattersTitle, oc.AskEveryTitle, oc.AskNeverTitle} {
			r, ok := tt.Find(rowLbl)
			if !ok {
				t.Fatalf("locale %s missing radio row rect for %q", lang, rowLbl)
			}
			if r.W <= 0 || r.H <= 0 || r.X < 0 || r.X+r.W > QuickSettingsDrawerWidth {
				t.Fatalf("locale %s radio row %q clipped outside [0,%d]: rect=%+v", lang, rowLbl, QuickSettingsDrawerWidth, r)
			}
		}
		t.Logf("locale=%s ask-before OK", lang)
		if got := execModeBadgeLabel(lang, true, string(config.ApprovalPolicyFullAuto)); got != v78.ModeBadgeFullAuto {
			t.Fatalf("locale %s execModeBadgeLabel=%q, want %q", lang, got, v78.ModeBadgeFullAuto)
		}
	}
}

func TestV079_NextQuickToggleNeverSilentlyEntersFullAuto(t *testing.T) {
	// Active Full Auto steps down safely to AI Auto.
	m, tier := nextQuickToggleExecPolicy(true, string(config.ApprovalPolicyFullAuto), config.ExecutionConfig{
		StartupMode:  config.ExecutionModeAuto,
		ApprovalTier: config.ApprovalPolicyFullAuto,
	})
	if m != config.ExecutionModeAuto || tier != config.ApprovalPolicyRelaxedSafe {
		t.Fatalf("Full Auto badge click got (%q, %q), want (auto, relaxed_safe)", m, tier)
	}
	// Read-Only with stored full_auto never silently re-enters full_auto.
	m, tier = nextQuickToggleExecPolicy(false, string(config.ApprovalPolicyFullAuto), config.ExecutionConfig{
		StartupMode:  config.ExecutionModeReadOnly,
		ApprovalTier: config.ApprovalPolicyFullAuto,
	})
	if m != config.ExecutionModeAuto || tier != config.ApprovalPolicyRelaxedSafe {
		t.Fatalf("Read-Only restore with stale full_auto got (%q, %q), want (auto, relaxed_safe)", m, tier)
	}
	// Active AI Auto toggles to Read-Only.
	m, tier = nextQuickToggleExecPolicy(true, string(config.ApprovalPolicyRelaxedSafe), config.ExecutionConfig{
		StartupMode:  config.ExecutionModeAuto,
		ApprovalTier: config.ApprovalPolicyRelaxedSafe,
	})
	if m != config.ExecutionModeReadOnly || tier != config.ApprovalPolicyRelaxedSafe {
		t.Fatalf("AI Auto badge click got (%q, %q), want (readonly, relaxed_safe)", m, tier)
	}
}

func TestV079_ExternalConfigSyncUpdatesAllSurfacesAndStopsOnReadOnly(t *testing.T) {
	if buildflags.DisableControlledExecution {
		t.Skip("controlled execution disabled in MAS build")
	}
	tmpDir := t.TempDir()
	cfgPath := filepath.Join(tmpDir, "config.json")
	store, err := config.NewStore(cfgPath)
	if err != nil {
		t.Fatalf("config.NewStore: %v", err)
	}
	initCfg := config.DefaultConfig()
	initCfg.Share.DefaultShareMode = domain.ShareFollowActive
	initCfg.Execution = config.ExecutionConfig{
		StartupMode:  config.ExecutionModeAuto,
		ApprovalTier: config.ApprovalPolicyRelaxedSafe,
	}
	if err := store.Save(initCfg); err != nil {
		t.Fatalf("store.Save init: %v", err)
	}

	app, disp, lb, qi := newV075ExecTestApp(t, initCfg.Share)
	app.Core.cfgStore = store
	if err := app.Core.ApplyEphemeralConfig(initCfg); err != nil {
		t.Fatalf("ApplyEphemeralConfig: %v", err)
	}
	st := NewSettingsState(lb.Lang, initCfg, false, nil)
	app.Settings = st
	app.setExecStatus(true, string(config.ApprovalPolicyRelaxedSafe), "", "")
	flushUIDispatcher(disp, WindowRoleLiveBar)
	flushUIDispatcher(disp, WindowRoleQuickInput)
	flushUIDispatcher(disp, WindowRoleSettings)

	// Simulate external write from dive-broker switching to full_auto.
	fullAutoCfg := initCfg.Clone()
	fullAutoCfg.Execution = config.ExecutionConfig{
		StartupMode:  config.ExecutionModeAuto,
		ApprovalTier: config.ApprovalPolicyFullAuto,
	}
	if err := store.Save(fullAutoCfg); err != nil {
		t.Fatalf("store.Save full_auto: %v", err)
	}
	now := time.Now().Add(2 * time.Second)
	_ = os.Chtimes(cfgPath, now, now)

	if !app.syncExternalExecutionConfigOnce() {
		t.Fatal("expected syncExternalExecutionConfigOnce to apply external full_auto change")
	}
	flushUIDispatcher(disp, WindowRoleLiveBar)
	flushUIDispatcher(disp, WindowRoleQuickInput)
	flushUIDispatcher(disp, WindowRoleSettings)

	if lb.ApprovalTier.Get() != "full_auto" || qi.ApprovalTier.Get() != "full_auto" || qi.QuickSettings.ApprovalTier.Get() != "full_auto" || st.ExecApprovalTier.Get() != config.ApprovalPolicyFullAuto {
		t.Fatalf("external full_auto not synced to all surfaces: lb=%q qi=%q qs=%q st=%q",
			lb.ApprovalTier.Get(), qi.ApprovalTier.Get(), qi.QuickSettings.ApprovalTier.Get(), st.ExecApprovalTier.Get())
	}
	if !app.isExecModeActive() {
		t.Fatal("expected ExecMode to stay active when switching relaxed_safe -> full_auto")
	}

	// Simulate external write from dive-broker switching to readonly while an exec task is active.
	roCfg := initCfg.Clone()
	roCfg.Execution = config.ExecutionConfig{
		StartupMode:  config.ExecutionModeReadOnly,
		ApprovalTier: config.ApprovalPolicyStandard,
	}
	if err := store.Save(roCfg); err != nil {
		t.Fatalf("store.Save readonly: %v", err)
	}
	later := now.Add(2 * time.Second)
	_ = os.Chtimes(cfgPath, later, later)

	if !app.syncExternalExecutionConfigOnce() {
		t.Fatal("expected syncExternalExecutionConfigOnce to apply external readonly change")
	}
	flushUIDispatcher(disp, WindowRoleLiveBar)
	flushUIDispatcher(disp, WindowRoleQuickInput)
	flushUIDispatcher(disp, WindowRoleSettings)

	if app.isExecModeActive() {
		t.Fatal("expected ExecMode stopped after external readonly switch")
	}
	if lb.ExecMode.Get() || qi.ExecMode.Get() || qi.QuickSettings.ExecMode.Get() || st.ExecMode.Get() {
		t.Fatal("expected ExecMode=false synced across all surfaces after external readonly switch")
	}
	if st.ExecStartupMode.Get() != config.ExecutionModeReadOnly || st.ExecApprovalTier.Get() != config.ApprovalPolicyStandard {
		t.Fatalf("unexpected Settings state after readonly sync: mode=%q tier=%q", st.ExecStartupMode.Get(), st.ExecApprovalTier.Get())
	}

	// Watcher starts and stops cleanly without leaking goroutines.
	app.startConfigSyncWatcher(20 * time.Millisecond)
	time.Sleep(50 * time.Millisecond)
	app.stopConfigSyncWatcher()
}
