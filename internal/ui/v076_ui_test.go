package ui

import (
	"context"
	"errors"
	"runtime"
	"testing"

	"github.com/web-casa/divemakeup/internal/buildflags"
	"github.com/web-casa/divemakeup/internal/config"
	"github.com/web-casa/divemakeup/internal/control"
	"github.com/web-casa/divemakeup/internal/domain"
	"github.com/web-casa/divemakeup/internal/platform/observe"
	"github.com/web-casa/divemakeup/internal/ports"

	mygoui "github.com/egoist/mygo/ui"
)

func TestV076_ClassifyExecPermTarget(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"", ""},
		{"store_locked", ""},
		{"broker exited: macos_accessibility_required", "accessibility"},
		{"MACOS_INPUT_MONITORING_REQUIRED", "input_monitoring"},
		{"os_execution_permission_required", "both"},
		{"macos_accessibility_required and macos_input_monitoring_required", "both"},
		{"unsafe_db_path", ""},
	}
	for _, tc := range cases {
		if got := classifyExecPermTarget(tc.in); got != tc.want {
			t.Fatalf("classifyExecPermTarget(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestV076_LiveBarModeBadgeAndPermBanner(t *testing.T) {
	if buildflags.DisableControlledExecution {
		t.Skip("controlled execution disabled in MAS build")
	}
	langSig := mygoui.NewSignal(LangEN)
	lb := NewCompactLiveBarStateWithLang(langSig, 1)
	var toggleCalls, retryCalls int
	var openedTargets []string
	lb.OnQuickToggleExec = func() { toggleCalls++ }
	lb.OnOpenExecPermSettings = func(target string) { openedTargets = append(openedTargets, target) }
	lb.OnRetryEnableExec = func() { retryCalls++ }

	tt := mygoui.NewTester(func() { RenderLiveBar(lb) }, 560, 260)
	defer tt.Close()

	// Hidden when LauncherConnected is false.
	tt.Frame()
	v := v076For(LangEN)
	if tt.HasText(v.ModeBadgeAuto) || tt.HasText(v.ModeBadgeApproval) || tt.HasText(v.ModeBadgeReadOnly) {
		t.Fatal("mode badge must stay hidden while LauncherConnected is false")
	}

	// Opensky 0.9.9 BAR-1: idle LiveBar is badge-free (zero resting AI Auto/Approval/Read-Only pill clutter).
	lb.LauncherConnected.Set(true)
	lb.ExecMode.Set(true)
	lb.ApprovalTier.Set(string(config.ApprovalPolicyRelaxedSafe))
	tt.Frame()
	if tt.HasText(v.ModeBadgeAuto) || tt.HasText(v.ModeBadgeApproval) || tt.HasText(v.ModeBadgeReadOnly) {
		t.Fatal("Opensky v0.9.9 LiveBar must keep resting capsule badge-free")
	}

	// Permission-needed banner ("both") renders both open buttons + retry button.
	baseW, baseH := lb.DesiredSize()
	lb.ExecPermNeeded.Set("both")
	permW, permH := lb.DesiredSize()
	if permH <= baseH || permW < baseW {
		t.Fatalf("expected LiveBar DesiredSize height to grow with ExecPermNeeded: base=%dx%d perm=%dx%d", baseW, baseH, permW, permH)
	}
	tt.Frame()
	for _, want := range []string{v.PermNeededBannerTitle, v.OpenAccessibilityBtn, v.OpenInputMonBtn, v.RetryExecBtn} {
		if !tt.HasText(want) {
			t.Fatalf("LiveBar perm banner missing %q", want)
		}
	}
	if err := tt.Click(v.OpenAccessibilityBtn); err != nil {
		t.Fatalf("click OpenAccessibilityBtn: %v", err)
	}
	if err := tt.Click(v.OpenInputMonBtn); err != nil {
		t.Fatalf("click OpenInputMonBtn: %v", err)
	}
	if err := tt.Click(v.RetryExecBtn); err != nil {
		t.Fatalf("click RetryExecBtn: %v", err)
	}
	if len(openedTargets) != 2 || openedTargets[0] != "accessibility" || openedTargets[1] != "input_monitoring" {
		t.Fatalf("unexpected openedTargets=%v", openedTargets)
	}
	if retryCalls != 1 {
		t.Fatalf("expected retryCalls=1, got %d", retryCalls)
	}
}

func TestV076_QuickInputModeBadgeAndPermStrip(t *testing.T) {
	if buildflags.DisableControlledExecution {
		t.Skip("controlled execution disabled in MAS build")
	}
	langSig := mygoui.NewSignal(LangEN)
	qi := NewQuickInputStateWithLang(langSig)
	var toggleCalls, retryCalls int
	var openedTargets []string
	qi.OnQuickToggleExec = func() { toggleCalls++ }
	qi.OnOpenExecPermSettings = func(target string) { openedTargets = append(openedTargets, target) }
	qi.OnRetryEnableExec = func() { retryCalls++ }

	_ = toggleCalls
	baseW, baseH := qi.DesiredSize()
	qi.LauncherConnected.Set(true)
	qi.ExecMode.Set(true)
	qi.ApprovalTier.Set(string(config.ApprovalPolicyRelaxedSafe))
	badgeW, badgeH := qi.DesiredSize()
	// Opensky 0.9.9 BAR-1: Typing Bar stays compact 320x42 with zero resting exec badge.
	if badgeW != osBarTypingWidth || badgeH != osBarHeight {
		t.Fatalf("expected badge-free QuickInput %dx%d, got %dx%d", osBarTypingWidth, osBarHeight, badgeW, badgeH)
	}
	qi.ExecPermNeeded.Set("accessibility")
	permW, permH := qi.DesiredSize()
	if permH <= badgeH || permW < badgeW {
		t.Fatalf("expected QuickInput size to grow for perm strip: badge=%dx%d perm=%dx%d", badgeW, badgeH, permW, permH)
	}

	tt := mygoui.NewTester(func() { RenderQuickInput(qi) }, float32(permW), float32(permH))
	defer tt.Close()
	tt.Frame()

	v := v076For(LangEN)
	if !tt.HasText(v.OpenAccessibilityBtn) || !tt.HasText(v.RetryExecBtn) {
		t.Fatalf("QuickInput perm strip missing buttons")
	}
	if tt.HasText(v.OpenInputMonBtn) {
		t.Fatalf("accessibility-only perm strip should not render Input Monitoring button")
	}
	if err := tt.Click(v.OpenAccessibilityBtn); err != nil {
		t.Fatalf("click QuickInput OpenAccessibilityBtn: %v", err)
	}
	if err := tt.Click(v.RetryExecBtn); err != nil {
		t.Fatalf("click QuickInput RetryExecBtn: %v", err)
	}
	if retryCalls != 1 || len(openedTargets) != 1 || openedTargets[0] != "accessibility" {
		t.Fatalf("unexpected callbacks: retry=%d targets=%v", retryCalls, openedTargets)
	}
	_ = baseW
	_ = baseH
}

func TestV076_QuickSettingsSafetySwitcherAndAccessRows(t *testing.T) {
	if buildflags.DisableControlledExecution {
		t.Skip("controlled execution disabled in MAS build")
	}
	langSig := mygoui.NewSignal(LangEN)
	qs := NewQuickSettingsStateWithLang(langSig)
	qs.LauncherConnected.Set(true)
	qs.Page.Set(QSSafety)
	var gotMode config.ExecutionStartupMode
	var gotTier config.ApprovalPolicyTier
	var gotPermTargets []string
	qs.OnSelectExecPreset = func(mode config.ExecutionStartupMode, tier config.ApprovalPolicyTier) {
		gotMode = mode
		gotTier = tier
	}
	qs.OnOpenExecPermSettings = func(target string) {
		gotPermTargets = append(gotPermTargets, target)
	}

	tt := mygoui.NewTester(func() { RenderQuickSettings(qs) }, 380, 560)
	defer tt.Close()
	tt.Frame()

	v := v076For(LangEN)
	oc := osCopyFor(LangEN)
	if err := tt.Click(oc.AskMattersTitle); err != nil {
		t.Fatalf("click QSSafety AskMatters: %v", err)
	}
	if gotMode != config.ExecutionModeAuto || gotTier != config.ApprovalPolicyRelaxedSafe {
		t.Fatalf("AskMatters got (%q, %q)", gotMode, gotTier)
	}
	if err := tt.Click(oc.AskEveryTitle); err != nil {
		t.Fatalf("click QSSafety AskEvery: %v", err)
	}
	if gotMode != config.ExecutionModeApproval || gotTier != config.ApprovalPolicyStrict {
		t.Fatalf("AskEvery got (%q, %q)", gotMode, gotTier)
	}
	if err := tt.Click(oc.AskNeverTitle); err != nil {
		t.Fatalf("click QSSafety AskNever: %v", err)
	}
	if gotMode != config.ExecutionModeAuto || gotTier != config.ApprovalPolicyFullAuto {
		t.Fatalf("AskNever got (%q, %q), want (auto, full_auto)", gotMode, gotTier)
	}

	// Default ShowExecPermRows matches platform capability (false on Linux/Windows).
	if qs.ShowExecPermRows != (runtime.GOOS == "darwin") {
		t.Fatalf("default ShowExecPermRows=%v, want %v", qs.ShowExecPermRows, runtime.GOOS == "darwin")
	}

	// Opensky 0.9.9 QSAccess always renders the 3 clear rows: Mic, Click & type, See screen.
	qs.Page.Set(QSAccess)
	tt.Frame()
	for _, want := range []string{oc.PermMic, oc.PermClickType, oc.PermSeeScreen} {
		if !tt.HasText(want) {
			t.Fatalf("QSAccess missing %q; texts=%v", want, tt.Texts())
		}
	}
	if err := tt.Click(oc.PermClickType); err != nil {
		t.Fatalf("click Click & type row: %v", err)
	}
	if len(gotPermTargets) != 1 || gotPermTargets[0] != "accessibility" {
		t.Fatalf("unexpected QSAccess targets=%v", gotPermTargets)
	}
	_ = v
}

func TestV076_ControlCenterExecutionSafetyCard(t *testing.T) {
	if buildflags.DisableControlledExecution {
		t.Skip("controlled execution disabled in MAS build")
	}
	langSig := mygoui.NewSignal(LangEN)
	st := NewSettingsState(langSig, config.DefaultConfig(), false, nil)
	st.ActiveTab.Set(TabPrivacyBudget)
	var appliedMode config.ExecutionStartupMode
	var appliedTier config.ApprovalPolicyTier
	var opened []string
	var retryCalls int
	st.OnApplyExecSettings = func(mode config.ExecutionStartupMode, tier config.ApprovalPolicyTier) {
		appliedMode = mode
		appliedTier = tier
	}
	st.OnOpenExecPermSettings = func(target string) { opened = append(opened, target) }
	st.OnRetryEnableExec = func() { retryCalls++ }

	tt := mygoui.NewTester(func() { RenderSettings(st) }, 980, 760)
	defer tt.Close()
	tt.Frame()

	v := v076For(LangEN)
	if !tt.HasText(v.ExecCardTitle) {
		t.Fatalf("Control Center Privacy tab missing %q", v.ExecCardTitle)
	}
	if err := tt.Click(v.ExecModeApproval); err != nil {
		t.Fatalf("click ExecModeApproval: %v", err)
	}
	if appliedMode != config.ExecutionModeApproval || appliedTier != config.ApprovalPolicyStandard {
		t.Fatalf("ExecModeApproval applied (%q, %q)", appliedMode, appliedTier)
	}
	if err := tt.Click(v.TierStrict); err != nil {
		t.Fatalf("click TierStrict: %v", err)
	}
	if appliedMode != config.ExecutionModeApproval || appliedTier != config.ApprovalPolicyStrict {
		t.Fatalf("TierStrict applied (%q, %q)", appliedMode, appliedTier)
	}

	st.ExecPermNeeded.Set("input_monitoring")
	tt.Frame()
	if !tt.HasText(v.PermNeededInputMonDesc) || !tt.HasText(v.OpenInputMonBtn) || !tt.HasText(v.RetryExecBtn) {
		t.Fatalf("Control Center perm banner missing Input Monitoring controls")
	}
	if tt.HasText(v.OpenAccessibilityBtn) {
		t.Fatalf("input_monitoring-only banner should not show Accessibility button")
	}
	if err := tt.Click(v.OpenInputMonBtn); err != nil {
		t.Fatalf("click OpenInputMonBtn: %v", err)
	}
	if err := tt.Click(v.RetryExecBtn); err != nil {
		t.Fatalf("click RetryExecBtn: %v", err)
	}
	if len(opened) != 1 || opened[0] != "input_monitoring" || retryCalls != 1 {
		t.Fatalf("unexpected callbacks: opened=%v retry=%d", opened, retryCalls)
	}
}

type stubDisplayObserver struct {
	displays []domain.DisplayInfo
}

func (s *stubDisplayObserver) CaptureDetailed(context.Context, ports.CaptureRequest) (observe.CaptureOutcome, error) {
	return observe.CaptureOutcome{}, errors.New("not implemented")
}
func (s *stubDisplayObserver) DisplayRevision() uint64 { return 1 }
func (s *stubDisplayObserver) Close() error            { return nil }
func (s *stubDisplayObserver) Displays(context.Context) ([]domain.DisplayInfo, error) {
	return s.displays, nil
}

func TestV076_SubmitControlledExecTaskFreshInstallPinnedDisplay(t *testing.T) {
	if buildflags.DisableControlledExecution {
		t.Skip("controlled execution disabled in MAS build")
	}
	// Granted screen permission + primary display resolves fresh-install empty AuthorizedDisplayIDs.
	app, _, _, _ := newV075ExecTestApp(t, config.ShareConfig{
		DefaultShareMode:     domain.SharePinnedDisplay,
		AuthorizedDisplayIDs: nil,
	})
	app.Core.permissions = fakePermInspector{snap: control.PermissionSnapshot{ScreenRecording: "granted"}}
	app.Core.observer = &stubDisplayObserver{displays: []domain.DisplayInfo{
		{ID: "disp-ext", IsPrimary: false},
		{ID: "disp-primary", IsPrimary: true},
	}}
	stub := &stubExecTaskClient{}
	app.execTaskClientOverride = stub
	app.setExecMode(true, "")
	if _, err := app.SubmitActivePrompt(context.Background(), "click save"); err != nil {
		t.Fatalf("fresh-install pinned display with granted permission failed: %v", err)
	}
	stub.mu.Lock()
	if stub.runShareMode != domain.SharePinnedDisplay.String() || len(stub.runDisplays) != 1 || stub.runDisplays[0] != "disp-primary" {
		t.Fatalf("unexpected resolved args: mode=%q displays=%v", stub.runShareMode, stub.runDisplays)
	}
	stub.mu.Unlock()

	// Denied screen permission stays strictly fail-closed.
	appDenied, _, _, _ := newV075ExecTestApp(t, config.ShareConfig{
		DefaultShareMode:     domain.SharePinnedDisplay,
		AuthorizedDisplayIDs: nil,
	})
	appDenied.Core.permissions = fakePermInspector{snap: control.PermissionSnapshot{ScreenRecording: "denied"}}
	appDenied.Core.observer = &stubDisplayObserver{displays: []domain.DisplayInfo{
		{ID: "disp-primary", IsPrimary: true},
	}}
	stubDenied := &stubExecTaskClient{}
	appDenied.execTaskClientOverride = stubDenied
	appDenied.setExecMode(true, "")
	if _, err := appDenied.SubmitActivePrompt(context.Background(), "click save"); !errors.Is(err, errExecShareDisabled) {
		t.Fatalf("expected errExecShareDisabled when screen permission denied, got %v", err)
	}

	// Explicit ShareDisabled remains strictly fail-closed even with granted permission and displays.
	appOff, _, _, _ := newV075ExecTestApp(t, config.ShareConfig{
		DefaultShareMode:     domain.ShareDisabled,
		AuthorizedDisplayIDs: []string{"disp-primary"},
	})
	appOff.Core.permissions = fakePermInspector{snap: control.PermissionSnapshot{ScreenRecording: "granted"}}
	appOff.Core.observer = &stubDisplayObserver{displays: []domain.DisplayInfo{
		{ID: "disp-primary", IsPrimary: true},
	}}
	appOff.execTaskClientOverride = &stubExecTaskClient{}
	appOff.setExecMode(true, "")
	if _, err := appOff.SubmitActivePrompt(context.Background(), "click save"); !errors.Is(err, errExecShareDisabled) {
		t.Fatalf("expected errExecShareDisabled for explicit ShareDisabled, got %v", err)
	}
}

func TestV076_SetExecStatusAndLauncherSyncAllSurfaces(t *testing.T) {
	app, disp, lb, qi := newV075ExecTestApp(t, config.ShareConfig{
		DefaultShareMode: domain.ShareFollowActive,
	})
	st := NewSettingsState(lb.Lang, config.DefaultConfig(), false, nil)
	app.Settings = st

	app.syncLauncherConnected(true)
	app.setExecStatus(false, string(config.ApprovalPolicyStrict), "accessibility", "perm hint")
	flushUIDispatcher(disp, WindowRoleLiveBar)
	flushUIDispatcher(disp, WindowRoleQuickInput)
	flushUIDispatcher(disp, WindowRoleSettings)

	if !lb.LauncherConnected.Get() || !qi.LauncherConnected.Get() || !qi.QuickSettings.LauncherConnected.Get() || !st.LauncherConnected.Get() {
		t.Fatalf("LauncherConnected not synced across all 4 surfaces")
	}
	if lb.ApprovalTier.Get() != "strict" || qi.ApprovalTier.Get() != "strict" || qi.QuickSettings.ApprovalTier.Get() != "strict" || st.ExecApprovalTier.Get() != config.ApprovalPolicyStrict {
		t.Fatalf("ApprovalTier not synced across all 4 surfaces")
	}
	if lb.ExecPermNeeded.Get() != "accessibility" || qi.ExecPermNeeded.Get() != "accessibility" || qi.QuickSettings.ExecPermNeeded.Get() != "accessibility" || st.ExecPermNeeded.Get() != "accessibility" {
		t.Fatalf("ExecPermNeeded not synced across all 4 surfaces")
	}
	if lb.ExecStatusHint.Get() != "perm hint" {
		t.Fatalf("expected LiveBar ExecStatusHint=%q, got %q", "perm hint", lb.ExecStatusHint.Get())
	}

	app.setExecStatus(true, string(config.ApprovalPolicyRelaxedSafe), "", "")
	app.syncLauncherConnected(false)
	flushUIDispatcher(disp, WindowRoleLiveBar)
	flushUIDispatcher(disp, WindowRoleQuickInput)
	flushUIDispatcher(disp, WindowRoleSettings)

	if lb.LauncherConnected.Get() || qi.LauncherConnected.Get() || qi.QuickSettings.LauncherConnected.Get() || st.LauncherConnected.Get() {
		t.Fatalf("LauncherConnected=false not synced across all 4 surfaces")
	}
	if !lb.ExecMode.Get() || !qi.ExecMode.Get() || !qi.QuickSettings.ExecMode.Get() || !st.ExecMode.Get() {
		t.Fatalf("ExecMode=true not synced across all 4 surfaces")
	}
	if lb.ExecPermNeeded.Get() != "" || qi.ExecPermNeeded.Get() != "" || qi.QuickSettings.ExecPermNeeded.Get() != "" || st.ExecPermNeeded.Get() != "" {
		t.Fatalf("ExecPermNeeded was not cleared across all 4 surfaces")
	}
}

func TestV076_ResolveRestoreExecPolicy(t *testing.T) {
	cases := []struct {
		name     string
		cfg      config.ExecutionConfig
		wantMode config.ExecutionStartupMode
		wantTier config.ApprovalPolicyTier
	}{
		{
			name:     "readonly+strict",
			cfg:      config.ExecutionConfig{StartupMode: config.ExecutionModeReadOnly, ApprovalTier: config.ApprovalPolicyStrict},
			wantMode: config.ExecutionModeApproval,
			wantTier: config.ApprovalPolicyStrict,
		},
		{
			name:     "readonly+standard",
			cfg:      config.ExecutionConfig{StartupMode: config.ExecutionModeReadOnly, ApprovalTier: config.ApprovalPolicyStandard},
			wantMode: config.ExecutionModeApproval,
			wantTier: config.ApprovalPolicyStandard,
		},
		{
			name:     "readonly+relaxed_safe",
			cfg:      config.ExecutionConfig{StartupMode: config.ExecutionModeReadOnly, ApprovalTier: config.ApprovalPolicyRelaxedSafe},
			wantMode: config.ExecutionModeAuto,
			wantTier: config.ApprovalPolicyRelaxedSafe,
		},
		{
			name:     "readonly+empty",
			cfg:      config.ExecutionConfig{StartupMode: config.ExecutionModeReadOnly},
			wantMode: config.ExecutionModeAuto,
			wantTier: config.ApprovalPolicyRelaxedSafe,
		},
		{
			name:     "approval+relaxed_safe",
			cfg:      config.ExecutionConfig{StartupMode: config.ExecutionModeApproval, ApprovalTier: config.ApprovalPolicyRelaxedSafe},
			wantMode: config.ExecutionModeApproval,
			wantTier: config.ApprovalPolicyStandard,
		},
		{
			name:     "auto+strict",
			cfg:      config.ExecutionConfig{StartupMode: config.ExecutionModeAuto, ApprovalTier: config.ApprovalPolicyStrict},
			wantMode: config.ExecutionModeApproval,
			wantTier: config.ApprovalPolicyStrict,
		},
	}
	for _, tc := range cases {
		gotMode, gotTier := resolveRestoreExecPolicy(tc.cfg)
		if gotMode != tc.wantMode || gotTier != tc.wantTier {
			t.Fatalf("%s: resolveRestoreExecPolicy(%+v) = (%q, %q), want (%q, %q)", tc.name, tc.cfg, gotMode, gotTier, tc.wantMode, tc.wantTier)
		}
	}
}

func TestV076_ClearExecPermNeededAndDismissCallbacks(t *testing.T) {
	if buildflags.DisableControlledExecution {
		t.Skip("controlled execution disabled in MAS build")
	}
	app, disp, lb, qi := newV075ExecTestApp(t, config.ShareConfig{
		DefaultShareMode: domain.ShareFollowActive,
	})
	st := NewSettingsState(lb.Lang, config.DefaultConfig(), false, nil)
	app.Settings = st

	app.setExecStatus(false, string(config.ApprovalPolicyStrict), "both", "perm hint")
	flushUIDispatcher(disp, WindowRoleLiveBar)
	flushUIDispatcher(disp, WindowRoleQuickInput)
	flushUIDispatcher(disp, WindowRoleSettings)
	if app.currentExecPermNeeded() != "both" {
		t.Fatalf("expected currentExecPermNeeded=both, got %q", app.currentExecPermNeeded())
	}

	app.clearExecPermNeeded()
	flushUIDispatcher(disp, WindowRoleLiveBar)
	flushUIDispatcher(disp, WindowRoleQuickInput)
	flushUIDispatcher(disp, WindowRoleSettings)
	if app.currentExecPermNeeded() != "" {
		t.Fatalf("expected currentExecPermNeeded cleared, got %q", app.currentExecPermNeeded())
	}
	if lb.ExecPermNeeded.Get() != "" || qi.ExecPermNeeded.Get() != "" || qi.QuickSettings.ExecPermNeeded.Get() != "" || st.ExecPermNeeded.Get() != "" {
		t.Fatalf("clearExecPermNeeded did not clear all 4 surfaces: lb=%q qi=%q qs=%q st=%q",
			lb.ExecPermNeeded.Get(), qi.ExecPermNeeded.Get(), qi.QuickSettings.ExecPermNeeded.Get(), st.ExecPermNeeded.Get())
	}

	// Dismiss X buttons invoke OnDismissExecPerm on both LiveBar and QuickInput.
	var lbDismissed, qiDismissed int
	lb.Lang.Set(LangEN)
	lb.ExecPermNeeded.Set("accessibility")
	lb.OnDismissExecPerm = func() { lbDismissed++ }
	lbW, lbH := lb.DesiredSize()
	ttLB := mygoui.NewTester(func() { RenderLiveBar(lb) }, float32(lbW), float32(lbH))
	ttLB.Frame()
	if err := ttLB.Click(v076For(LangEN).PermNeededBannerTitle + " · " + copyFor(LangEN).Cancel); err != nil {
		ttLB.Close()
		t.Fatalf("click LiveBar perm banner dismiss: %v", err)
	}
	ttLB.Close()
	if lbDismissed != 1 {
		t.Fatalf("expected lbDismissed=1, got %d", lbDismissed)
	}

	qi.Lang.Set(LangEN)
	qi.Mode.Set(IslandModePrompt)
	qi.ExecPermNeeded.Set("accessibility")
	qi.OnDismissExecPerm = func() { qiDismissed++ }
	w, h := qi.DesiredSize()
	ttQI := mygoui.NewTester(func() { RenderQuickInput(qi) }, float32(w), float32(h))
	ttQI.Frame()
	if err := ttQI.Click(v076For(LangEN).PermNeededBannerTitle + " · " + copyFor(LangEN).Cancel); err != nil {
		ttQI.Close()
		t.Fatalf("click QuickInput perm strip dismiss: %v", err)
	}
	ttQI.Close()
	if qiDismissed != 1 {
		t.Fatalf("expected qiDismissed=1, got %d", qiDismissed)
	}
	// Re-render QuickInput in IslandModeSettings (QSRoot) to verify NO duplicate top permission strip is rendered.
	qi.Mode.Set(IslandModeSettings)
	qi.QuickSettings.Page.Set(QSRoot)
	qi.QuickSettings.ExecPermNeeded.Set("accessibility")
	rw, rh := qi.DesiredSize()
	wantRH := islandSheetBarHeight + islandSheetPadV + islandSheetOuterGap + QuickSettingsDesiredHeightFor(QSRoot, false, qi.QuickSettings.ShowExecPermRows, true)
	if rh != wantRH {
		t.Fatalf("IslandModeSettings QSRoot height=%d, want %d (must not add duplicate islandSheetPermStripH)", rh, wantRH)
	}
	ttRoot := mygoui.NewTester(func() { RenderQuickInput(qi) }, float32(rw), float32(rh))
	ttRoot.Frame()
	if ttRoot.HasText(v076For(LangEN).PermNeededAccessibilityDesc) {
		ttRoot.Close()
		t.Fatalf("IslandModeSettings QSRoot must not render duplicate top permission strip")
	}
	ttRoot.Close()
	// Re-render QuickInput in IslandModeSettings (QSSafety) to verify exact subpage height (no top Bar row on nested pages).
	qi.QuickSettings.Page.Set(QSSafety)
	sw, sh := qi.DesiredSize()
	wantSH := QuickSettingsDesiredHeightFor(QSSafety, false, qi.QuickSettings.ShowExecPermRows, true)
	if sh != wantSH {
		t.Fatalf("IslandModeSettings QSSafety height=%d, want %d", sh, wantSH)
	}
	ttSet := mygoui.NewTester(func() { RenderQuickInput(qi) }, float32(sw), float32(sh))
	defer ttSet.Close()
	ttSet.Frame()
	if ttSet.HasText(v076For(LangEN).PermNeededAccessibilityDesc) {
		t.Fatalf("IslandModeSettings QSSafety must keep clean Opensky 3-tier Ask-before radios without top perm strip")
	}
}

func TestV076_QuickSettingsDesiredHeightFor(t *testing.T) {
	if got := QuickSettingsDesiredHeightFor(QSSafety, true, false, false); got != 290 {
		t.Fatalf("MAS QSSafety height=%d, want 290", got)
	}
	if got := QuickSettingsDesiredHeightFor(QSSafety, false, true, false); got != 290 {
		t.Fatalf("Direct QSSafety without perm height=%d, want 290", got)
	}
	if got := QuickSettingsDesiredHeightWithConfirm(QSSafety, false, true, false, true); got != 354 {
		t.Fatalf("Direct QSSafety confirming full_auto height=%d, want 354", got)
	}
	if got := QuickSettingsDesiredHeightFor(QSRoot, true, false, false); got != 424 {
		t.Fatalf("MAS QSRoot height=%d, want 424", got)
	}
	if got := QuickSettingsDesiredHeightFor(QSRoot, false, true, false); got != 424 {
		t.Fatalf("Direct QSRoot height=%d, want 424", got)
	}
	if got := QuickSettingsDesiredHeightFor(QSAccess, false, false, false); got != 284 {
		t.Fatalf("QSAccess height=%d, want 284", got)
	}
}
