package ui

import (
	"errors"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/web-casa/divemakeup/internal/buildflags"
	"github.com/web-casa/divemakeup/internal/config"
)

// OnboardingHelpMode is the user's answer to "How should it help you?" on the Welcome step.
type OnboardingHelpMode string

const (
	// HelpModeGuide only points and explains; it maps to read-only execution.
	HelpModeGuide OnboardingHelpMode = "guide"
	// HelpModeOperate lets the AI click and type through the controlled execution plane.
	HelpModeOperate OnboardingHelpMode = "operate"
)

// errAINotConnected reports that a real question was asked while only the offline practice
// provider is configured, so nothing could answer it.
var errAINotConnected = errors.New("no AI provider connected")

// helpModeFromConfig preselects the Welcome choice so re-running onboarding shows the mode
// already in use. Direct fresh installs start in AI Auto and preselect HelpModeOperate.
func helpModeFromConfig(execCfg config.ExecutionConfig) OnboardingHelpMode {
	if execCfg.EffectiveStartupMode() == config.ExecutionModeReadOnly {
		return HelpModeGuide
	}
	return HelpModeOperate
}

// resolveHelpModePolicy maps the Welcome choice onto an execution policy. changed is false when
// the saved mode already matches, so an existing approval mode or tier is never overwritten.
// Choosing HelpModeOperate never enters Full Auto.
func resolveHelpModePolicy(choice OnboardingHelpMode, execCfg config.ExecutionConfig) (mode config.ExecutionStartupMode, tier config.ApprovalPolicyTier, changed bool) {
	if choice != HelpModeOperate {
		choice = HelpModeGuide
	}
	if choice == helpModeFromConfig(execCfg) {
		return execCfg.EffectiveStartupMode(), execCfg.EffectiveApprovalTier(), false
	}
	if choice == HelpModeGuide {
		return config.ExecutionModeReadOnly, execCfg.EffectiveApprovalTier(), true
	}
	mode, tier = resolveRestoreExecPolicy(execCfg)
	return mode, tier, true
}

// syncHelpModeFromConfig refreshes the Welcome choice. Call it on the onboarding UI thread.
func (st *OnboardingUIState) syncHelpModeFromConfig(execCfg config.ExecutionConfig) {
	if st == nil || st.HelpMode == nil || st.FullAutoSaved == nil {
		return
	}
	st.HelpMode.Set(helpModeFromConfig(execCfg))
	st.FullAutoSaved.Set(execCfg.EffectiveStartupMode() == config.ExecutionModeAuto &&
		execCfg.EffectiveApprovalTier() == config.ApprovalPolicyFullAuto)
}

func (st *OnboardingUIState) wantsOperate() bool {
	return !buildflags.DisableControlledExecution && st.HelpMode != nil && st.HelpMode.Get() == HelpModeOperate
}

func renderHelpModeChoice(state *OnboardingUIState, lang Language) {
	selected := state.HelpMode.Get()
	operateBody := firstRunLabel(lang, "help_operate_body")
	card := func(mode OnboardingHelpMode, title, body string) {
		active := selected == mode
		if state.FullAutoSaved.Get() && mode == HelpModeOperate && selected == HelpModeOperate {
			body = firstRunLabel(lang, "floor_full_body")
		}
		bg, border := osFill, osLine
		if active {
			bg, border = tokAccentSoft, osIce
		}
		ui.Column().Style(
			s.Grow(1), s.Basis(0), s.MinWidth(0),
			s.Padding(s.Pad(11, 14)), s.Gap(5), s.Radius(12),
			s.Background(bg), s.BorderWidth(1.5), s.BorderColor(border),
			s.Cursor(s.CursorPointer), motionState,
		).Label(title).AccessSelected(active).OnClick(func() {
			state.HelpMode.Set(mode)
		}).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Text(title).Style(s.FontSize(15), s.FontWeight(s.Semibold), s.TextColor(tokInkPrimary), s.Grow(1), s.MinWidth(0))
				if active {
					ui.Icon(iconCheck).Style(s.Width(16), s.Height(16), s.TextColor(tokAccentInk), s.NoShrink(true))
				}
			})
			ui.Text(body).Style(s.FontSize(MinBodyFontSize), s.TextColor(tokInkSecondary))
		})
	}
	ui.Column().Style(s.Width(s.Fill), s.MaxWidth(560), s.Gap(8), s.Align(s.Center)).Children(func() {
		ui.Text(firstRunLabel(lang, "help_heading")).Style(s.FontSize(15), s.FontWeight(s.Semibold), s.TextColor(tokInkPrimary))
		ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Stretch)).Children(func() {
			card(HelpModeOperate, firstRunLabel(lang, "help_operate_title"), operateBody)
			card(HelpModeGuide, firstRunLabel(lang, "help_guide_title"), firstRunLabel(lang, "help_guide_body"))
		})
		ui.Text(firstRunLabel(lang, "help_change_later")).Style(s.FontSize(MinBodyFontSize), s.TextColor(tokInkMuted), s.TextAlign(s.Center))
	})
}

// renderOnboardingExecPermRows lists the two extra macOS permissions that only HelpModeOperate
// needs. The launcher reports one missing permission at a time, so a permission it has not
// reported on is shown as unconfirmed rather than as granted.
func renderOnboardingExecPermRows(state *OnboardingUIState, lang Language) {
	v76 := v076For(lang)
	openBtn := v070For(lang).QSAccessOpenBtn
	active := state.ExecActive.Get()
	needed := normalizeExactExecPermTarget(state.ExecPermNeeded.Get())
	row := func(label, target string) {
		text, tone := firstRunLabel(lang, "perm_exec_unconfirmed"), toneNeutral
		switch {
		case active:
			text, tone = copyFor(lang).PermGranted, toneOK
		case needed == target || needed == "both":
			text, tone = v070For(lang).QSAccessNotEnabled, toneWarn
		}
		ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Center)).Children(func() {
			renderFluentTileCompact(icoNavPrivacy)
			ui.Column().Style(s.Gap(2), s.Align(s.Start), s.Grow(1), s.MinWidth(0)).Children(func() {
				ui.Text(label).Style(styleBodyLabel)
				renderStatusPill(func() string { return text }, func() statusTone { return tone })
			})
			ui.Row().Style(styleGhostPillBtn, s.Padding(s.Pad(5, 12))).Label(openBtn + " " + label).OnClick(func() {
				if state.OnOpenExecPermSettings != nil {
					state.OnOpenExecPermSettings(target)
				}
			}).Children(func() {
				ui.Text(openBtn).Style(s.FontSize(MinBodyFontSize), s.FontWeight(s.Medium), s.TextColor(tokAccentInk), s.NoWrap(true))
			})
		})
	}
	row(v76.AccessAccessibilityLabel, "accessibility")
	renderGlacierDivider()
	row(v76.AccessInputMonLabel, "input_monitoring")
	renderGlacierDivider()
}

// safetyFloorCopy describes what the AI can do right now, in the colours of the matching mode
// badge, so the Safety page can never contradict the selected mode.
func safetyFloorCopy(lang Language, execOn bool, tier string) (title, body string, visual execModeBadgeVisualSpec) {
	key := "readonly"
	if execOn {
		switch config.ApprovalPolicyTier(strings.ToLower(strings.TrimSpace(tier))) {
		case config.ApprovalPolicyFullAuto:
			key = "full"
		case config.ApprovalPolicyStandard, config.ApprovalPolicyStrict:
			key = "approval"
		default:
			key = "auto"
		}
	}
	return firstRunLabel(lang, "floor_"+key+"_title"), firstRunLabel(lang, "floor_"+key+"_body"), execModeBadgeVisual(lang, execOn, tier)
}

// missingAccessLabels names every permission the current setup still lacks. Accessibility and
// Input Monitoring only appear once the launcher reports that operating the computer needs them.
func (st *QuickSettingsState) missingAccessLabels(lang Language) []string {
	v, v76 := v070For(lang), v076For(lang)
	var missing []string
	if st.ScreenPermissionOK == nil || !st.ScreenPermissionOK.Get() {
		missing = append(missing, v.QSAccessScreenLabel)
	}
	voiceOff := st.VoiceEnabled != nil && !st.VoiceEnabled.Get()
	if !voiceOff && (st.MicPermissionOK == nil || !st.MicPermissionOK.Get()) {
		missing = append(missing, v.QSAccessMicLabel)
	}
	if buildflags.DisableControlledExecution || st.ExecPermNeeded == nil {
		return missing
	}
	target := normalizeExecPermTarget(st.ExecPermNeeded.Get())
	if target == "accessibility" || target == "both" {
		missing = append(missing, v76.AccessAccessibilityLabel)
	}
	if target == "input_monitoring" || target == "both" {
		missing = append(missing, v76.AccessInputMonLabel)
	}
	return missing
}

func renderAINotConnectedCard(state *QuickInputState, rad RadiusSpec) {
	lang := state.Lang.Get()
	button := func(label string, primary bool, onClick func()) {
		style, fg := styleGhostPillBtn, tokInkPrimary
		if primary {
			style, fg = stylePrimaryPillBtn, s.Hex("#FFFFFF")
		}
		ui.Row().Style(style, s.Padding(s.Pad(5, 12)), s.Radius(rad.Button), s.NoShrink(true)).Label(label).OnClick(func() {
			state.AINotConnected.Set(false)
			if onClick != nil {
				onClick()
			}
		}).Children(func() {
			ui.Text(label).Style(s.FontSize(CaptionFontSize), s.FontWeight(s.Semibold), s.TextColor(fg), s.NoWrap(true))
		})
	}
	ui.Column().Style(
		quickInputDrawerShell,
		s.Radius(rad.Card),
		s.Padding(s.Pad(10, 12)),
		s.Gap(6),
		s.Background(osSurfaceTop),
		s.BorderWidth(1),
		s.BorderColor(osLine),
	).Material(glacierGlassMaterial(false)).Children(func() {
		ui.Text(firstRunLabel(lang, "no_ai_title")).Style(s.FontSize(14), s.FontWeight(s.Semibold), s.TextColor(tokInkPrimary))
		ui.Text(firstRunLabel(lang, "no_ai_body")).Style(s.FontSize(CaptionFontSize), s.TextColor(tokInkSecondary))
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
			button(firstRunLabel(lang, "no_ai_connect"), true, state.OnConnectAI)
			button(firstRunLabel(lang, "no_ai_practice"), false, state.OnOpenPractice)
		})
	})
}

// aiNotConnected reports whether a question typed or spoken now would only reach the offline
// practice provider. Questions asked while the practice window is open are practice.
func (a *DesktopApp) aiNotConnected() bool {
	if a == nil || a.Core == nil || a.sandboxVisible.Load() {
		return false
	}
	if pol, active := a.Core.ActivePolicy(); active && a.Core.ActiveSandboxID() == "" {
		if pol.Provider() != config.ProviderMock {
			return false
		}
		if a.isExecModeActive() {
			cfg := a.Core.Config()
			return !cfg.Planner.Enabled && (cfg.Planner.CLIBridge == "" || cfg.Planner.CLIBridge == config.CLIBridgeNone)
		}
		return true
	}
	cfg := a.Core.Config()
	if cfg.Provider.Active != config.ProviderMock {
		return false
	}
	if a.isExecModeActive() {
		return !cfg.Planner.Enabled && (cfg.Planner.CLIBridge == "" || cfg.Planner.CLIBridge == config.CLIBridgeNone)
	}
	return true
}

// showAINotConnected opens the prompt sheet with the "no AI connected" card.
func (a *DesktopApp) showAINotConnected() {
	if a == nil || a.QuickInput == nil || a.Dispatcher == nil {
		return
	}
	if fn, ok := a.onShowAINotConnectedFunc.Load().(func()); ok && fn != nil {
		fn()
		return
	}
	a.Dispatcher.Post(WindowRoleQuickInput, func() {
		a.QuickInput.AINotConnected.Set(true)
	})
}

// applyOnboardingHelpMode persists the Welcome choice and starts or stops controlled execution.
func (a *DesktopApp) applyOnboardingHelpMode(choice OnboardingHelpMode) {
	if a == nil || a.Core == nil || buildflags.DisableControlledExecution {
		return
	}
	if mode, tier, changed := resolveHelpModePolicy(choice, a.Core.Config().Execution); changed {
		a.applyExecutionPolicy(mode, tier)
	}
}

// retryOnboardingExecution re-checks the operate permissions after the user returns from
// System Settings. It does nothing unless the launcher previously reported one missing.
func (a *DesktopApp) retryOnboardingExecution() {
	if a == nil || a.Core == nil || a.isExecModeActive() || a.currentExecPermNeeded() == "" {
		return
	}
	if a.Onboarding != nil && a.Onboarding.HelpMode != nil && a.Onboarding.HelpMode.Peek() != HelpModeOperate {
		return
	}
	execCfg := a.Core.Config().Execution
	if helpModeFromConfig(execCfg) != HelpModeOperate {
		return
	}
	a.applyExecutionPolicy(execCfg.EffectiveStartupMode(), execCfg.EffectiveApprovalTier())
}
