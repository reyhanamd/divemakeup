package ui

import (
	"fmt"
	"runtime"
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/web-casa/divemakeup/internal/buildflags"
	"github.com/web-casa/divemakeup/internal/config"
)

const (
	// QuickSettingsDrawerWidth matches Opensky v0.9.9's exact 352px inline Night-Blue Settings Sheet.
	QuickSettingsDrawerWidth = osSheetWidth
	// MaxCustomInstructionsRunes caps user-entered guidance instructions at 3,000 runes (Opensky SET).
	MaxCustomInstructionsRunes = config.MaxCustomInstructionsRunes
	defaultQuickSettingsVer    = "v0.7.13"
)

// QuickSettingsPage identifies the active page inside the inline 352px Night-Blue Settings drawer.
type QuickSettingsPage int

const (
	QSRoot QuickSettingsPage = iota
	QSYourAI
	QSSwitchAI
	QSSkills
	QSVoice
	QSLanguage
	QSSafety
	QSAccess
	QSChecks
	QSShortcut
	QSMore
	QSCommands
	QSInstructions
	QSUpdates
)

// QuickSettingsShowIn selects where Dive Makeup stays accessible in the OS chrome.
type QuickSettingsShowIn string

const (
	ShowInMenuBar QuickSettingsShowIn = "menubar"
	ShowInDock    QuickSettingsShowIn = "dock"
	ShowInBoth    QuickSettingsShowIn = "both"
)

// QuickSettingsAIModelCard describes a plain-language selectable AI model preset.
type QuickSettingsAIModelCard struct {
	ID          string
	Title       string
	Provider    string
	Subtitle    string
	Recommended bool
	Active      bool
	Configured  bool
}

// QuickSettingsSkillItem describes a built-in or installed community Desktop Skill for quick launch.
type QuickSettingsSkillItem struct {
	ID          string
	Name        string
	Description string
	Community   bool
}

// QuickSettingsState holds reactive signals and instant-apply callbacks for the 8-row Night-Blue
// Settings Sheet (only Instructions has an explicit Save button per Opensky v0.9.9).
type QuickSettingsState struct {
	Lang            *ui.Signal[Language]
	Theme           *ui.Signal[ThemeMode]
	Page            *ui.Signal[QuickSettingsPage]
	AppVersionLabel *ui.Signal[string]

	// Row 1: Your AI (+ Switch AI inline 4-way switcher)
	AIConfigured             *ui.Signal[bool]
	AISummary                *ui.Signal[string]
	ActiveProviderName       *ui.Signal[string]
	ActiveProviderID         *ui.Signal[string]
	ChatGPTFastMode          *ui.Signal[bool]
	LiveConversation         *ui.Signal[bool]
	LiveConversationCapable  *ui.Signal[bool]
	RoutingPreset            *ui.Signal[string]
	ModelCards               *ui.Signal[[]QuickSettingsAIModelCard]
	ActiveSwitchNotice       *ui.Signal[string]
	SwitchKeyInput           *ui.Signal[string]
	SwitchServerURL          *ui.Signal[string]
	SwitchServerModel        *ui.Signal[string]
	SwitchSelectedAmbiguous  *ui.Signal[string]
	SwitchFeedback           *ui.Signal[string]
	OnSwitchAIModel          func(cardID string)
	OnRoutingPresetChange    func(preset string)
	OnChatGPTFastChange      func(fast bool)
	OnLiveConversationChange func(enabled bool)
	OnOpenAISetup            func()
	OnSwitchChatGPT          func()
	OnSwitchLocalModel       func()
	OnSwitchAPIKey           func(provider config.PlatformID, key string)
	OnSwitchCustomServer     func(serverURL, model, optionalKey string)

	// Legacy Desktop Skills fields kept for compatibility.
	AvailableSkillCount  *ui.Signal[int]
	ActiveSkillName      *ui.Signal[string]
	Skills               *ui.Signal[[]QuickSettingsSkillItem]
	OnRunSkill           func(skillID string)
	OnStartSkillRecorder func()
	OnOpenSkillsManager  func()

	// Row 2: Voice (+ Language picker)
	VoiceEnabled            *ui.Signal[bool]
	MicPermissionOK         *ui.Signal[bool]
	AutoListen              *ui.Signal[bool]
	ChatGPTLocalSTT         *ui.Signal[bool]
	EarconsEnabled          *ui.Signal[bool]
	LanguageSearch          *ui.Signal[string]
	OnVoiceEnabledChange    func(enabled bool)
	OnAutoListenChange      func(enabled bool)
	OnChatGPTLocalSTTChange func(enabled bool)
	OnEarconsChange         func(enabled bool)
	OnLangChange            func(lang Language)

	// Row 3: Ask before (3 radio modes: Only when it matters / Every click and keystroke / Never)
	ExecMode               *ui.Signal[bool]
	ApprovalTier           *ui.Signal[string]
	ConfirmingFullAuto     *ui.Signal[bool]
	LauncherConnected      *ui.Signal[bool]
	ExecPermNeeded         *ui.Signal[string]
	CloudConsentActive     *ui.Signal[bool]
	CloudConsentSummary    *ui.Signal[string]
	SessionBudgetSummary   *ui.Signal[string]
	WindowLockEnabled      *ui.Signal[bool]
	LockedAppLabel         *ui.Signal[string]
	OnToggleWindowLock     func(enabled bool)
	OnSelectExecPreset     func(mode config.ExecutionStartupMode, tier config.ApprovalPolicyTier)
	OnOpenExecPermSettings func(target string)
	OnRetryEnableExec      func()
	OnRevokeAIConsent      func()
	fullAutoGesture        fullAutoConfirmGesture

	// Row 4: Access (+ Computer check 5-row diagnostics)
	ShowExecPermRows     bool
	ScreenPermissionOK   *ui.Signal[bool]
	SelfCheckReport      *ui.Signal[*SelfCheckReport]
	SelfCheckRunning     *ui.Signal[bool]
	OnRunSelfCheck       func()
	OnOpenOSSettings     func(target string)
	OnRevealAppInFinder  func()
	OnRefreshPermissions func()

	// Row 5: Shortcut (3D keycaps + instant press-to-record + conflict notice)
	ShortcutLabel          *ui.Signal[string]
	ShortcutRecording      *ui.Signal[bool]
	ShortcutConflictText   *ui.Signal[string]
	ShortcutFallbackOption *ui.Signal[string]
	OnOpenShortcutEditor   func()
	OnShortcutRecordCommit func(accel string)

	// Row 6 & 7: Show Dive Makeup in + Open at login
	ShowIn                *ui.Signal[QuickSettingsShowIn]
	OpenAtLogin           *ui.Signal[bool]
	ActionMotionMode      *ui.Signal[config.ActionMotionMode]
	OnShowInChange        func(mode QuickSettingsShowIn)
	OnOpenAtLoginChange   func(enabled bool)
	OnSetActionMotionMode func(mode config.ActionMotionMode)

	// Row 8: More (exact 9 items)
	CustomInstructions            *ui.Signal[string]
	InstructionsDraft             *ui.Signal[string]
	DisplayCount                  *ui.Signal[int]
	DisplayOptions                *ui.Signal[[]string]
	PinnedDisplayLabel            *ui.Signal[string]
	SlowerMouse                   *ui.Signal[bool]
	ShareButtonNames              *ui.Signal[bool]
	LinuxMouseSensitivity         *ui.Signal[string]
	AutoCheckUpdates              *ui.Signal[bool]
	GitHubUpdateDisclosed         *ui.Signal[bool]
	UpdateStatusLabel             *ui.Signal[string]
	UpdateChecking                *ui.Signal[bool]
	OnCustomInstructionsChange    func(text string)
	OnSelectPinnedDisplay         func(label string)
	OnSlowerMouseChange           func(enabled bool)
	OnShareButtonNamesChange      func(enabled bool)
	OnLinuxMouseSensitivityChange func(sens string)
	OnAutoUpdateChange            func(enabled bool)
	OnOpenFullSettings            func()
	OnCheckUpdates                func()
	OnRerunOnboarding             func()
	OnCloseSheet                  func()

	OnPageChange func(page QuickSettingsPage)

	lastAppliedInstructions string
	customInstrPending      bool
	copiedPhrase            *ui.Signal[string]
}

// NewQuickSettingsState initializes QuickSettingsState with its own language signal.
func NewQuickSettingsState(lang Language) *QuickSettingsState {
	return NewQuickSettingsStateWithLang(ui.NewSignal(lang))
}

// NewQuickSettingsStateWithLang initializes QuickSettingsState sharing an externally owned language signal.
func NewQuickSettingsStateWithLang(langSig *ui.Signal[Language]) *QuickSettingsState {
	if langSig == nil {
		langSig = ui.NewSignal(LangZH)
	}
	return &QuickSettingsState{
		Lang:                    langSig,
		Theme:                   ui.NewSignal(ThemeDark),
		Page:                    ui.NewSignal(QSRoot),
		AppVersionLabel:         ui.NewSignal(defaultQuickSettingsVer),
		AIConfigured:            ui.NewSignal(false),
		AISummary:               ui.NewSignal(""),
		ActiveProviderName:      ui.NewSignal("Dive Makeup AI"),
		ActiveProviderID:        ui.NewSignal(""),
		ChatGPTFastMode:         ui.NewSignal(false),
		LiveConversation:        ui.NewSignal(false),
		LiveConversationCapable: ui.NewSignal(false),
		RoutingPreset:           ui.NewSignal("balanced"),
		ModelCards:              ui.NewSignalFunc[[]QuickSettingsAIModelCard](nil, slices.Equal),
		ActiveSwitchNotice:      ui.NewSignal(""),
		SwitchKeyInput:          ui.NewSignal(""),
		SwitchServerURL:         ui.NewSignal(""),
		SwitchServerModel:       ui.NewSignal(""),
		SwitchSelectedAmbiguous: ui.NewSignal(""),
		SwitchFeedback:          ui.NewSignal(""),
		AvailableSkillCount:     ui.NewSignal(13),
		ActiveSkillName:         ui.NewSignal(""),
		Skills:                  ui.NewSignalFunc[[]QuickSettingsSkillItem](nil, slices.Equal),
		VoiceEnabled:            ui.NewSignal(true),
		MicPermissionOK:         ui.NewSignal(false),
		AutoListen:              ui.NewSignal(false),
		ChatGPTLocalSTT:         ui.NewSignal(true),
		EarconsEnabled:          ui.NewSignal(true),
		LanguageSearch:          ui.NewSignal(""),
		ExecMode:                ui.NewSignal(false),
		ApprovalTier:            ui.NewSignal("relaxed_safe"),
		ConfirmingFullAuto:      ui.NewSignal(false),
		LauncherConnected:       ui.NewSignal(false),
		ExecPermNeeded:          ui.NewSignal(""),
		CloudConsentActive:      ui.NewSignal(false),
		CloudConsentSummary:     ui.NewSignal(""),
		SessionBudgetSummary:    ui.NewSignal(""),
		WindowLockEnabled:       ui.NewSignal(false),
		LockedAppLabel:          ui.NewSignal(""),
		ShowExecPermRows:        runtime.GOOS == "darwin",
		ScreenPermissionOK:      ui.NewSignal(false),
		SelfCheckReport:         ui.NewSignal[*SelfCheckReport](nil),
		SelfCheckRunning:        ui.NewSignal(false),
		ShortcutLabel:           ui.NewSignal(defaultShortcutForOS(runtime.GOOS)),
		ShortcutRecording:       ui.NewSignal(false),
		ShortcutConflictText:    ui.NewSignal(""),
		ShortcutFallbackOption:  ui.NewSignal(""),
		ShowIn:                  ui.NewSignal(ShowInBoth),
		OpenAtLogin:             ui.NewSignal(false),
		ActionMotionMode:        ui.NewSignal(config.ActionMotionFollowSystem),
		CustomInstructions:      ui.NewSignal(""),
		InstructionsDraft:       ui.NewSignal(""),
		copiedPhrase:            ui.NewSignal(""),
		DisplayCount:            ui.NewSignal(1),
		DisplayOptions:          ui.NewSignalFunc[[]string](nil, slices.Equal),
		PinnedDisplayLabel:      ui.NewSignal(""),
		SlowerMouse:             ui.NewSignal(false),
		ShareButtonNames:        ui.NewSignal(false),
		LinuxMouseSensitivity:   ui.NewSignal("easily"),
		AutoCheckUpdates:        ui.NewSignal(true),
		GitHubUpdateDisclosed:   ui.NewSignal(false),
		UpdateStatusLabel:       ui.NewSignal(""),
		UpdateChecking:          ui.NewSignal(false),
	}
}

func defaultShortcutForOS(goos string) string {
	return formatShortcutDisplayLabelForOS("Ctrl+Space", goos)
}

func showInLabelsForOS(lang Language, goos string) (menuBar, dock, both string) {
	return osShowInLabels(lang, goos)
}

func clampRunes(text string, maxRunes int) string {
	if maxRunes <= 0 {
		return ""
	}
	runes := []rune(text)
	if len(runes) <= maxRunes {
		return text
	}
	return string(runes[:maxRunes])
}

func (st *QuickSettingsState) effectiveLang() Language {
	if st == nil || st.Lang == nil {
		return LangZH
	}
	return st.Lang.Get()
}

func (st *QuickSettingsState) effectiveVersion() string {
	if st != nil && st.AppVersionLabel != nil {
		if v := strings.TrimSpace(st.AppVersionLabel.Get()); v != "" {
			return v
		}
	}
	return defaultQuickSettingsVer
}

func (st *QuickSettingsState) effectiveShortcut() string {
	if st != nil && st.ShortcutLabel != nil {
		if v := strings.TrimSpace(st.ShortcutLabel.Get()); v != "" {
			return v
		}
	}
	return defaultShortcutForOS(runtime.GOOS)
}

func (st *QuickSettingsState) goPage(p QuickSettingsPage) {
	if st == nil || st.Page == nil {
		return
	}
	if st.ConfirmingFullAuto != nil && st.ConfirmingFullAuto.Peek() {
		st.ConfirmingFullAuto.Set(false)
	}
	if st.ShortcutRecording != nil && p != QSShortcut {
		st.ShortcutRecording.Set(false)
	}
	if p == QSInstructions && st.InstructionsDraft != nil && st.CustomInstructions != nil {
		st.InstructionsDraft.Set(st.CustomInstructions.Peek())
	}
	st.fullAutoGesture.reset()
	st.Page.Set(p)
	if st.OnPageChange != nil {
		st.OnPageChange(p)
	}
}

// MarkCustomInstructionsApplied records the last successfully persisted custom instructions text.
func (st *QuickSettingsState) MarkCustomInstructionsApplied(text string) {
	if st == nil {
		return
	}
	st.lastAppliedInstructions = clampRunes(text, MaxCustomInstructionsRunes)
	if st.CustomInstructions == nil || clampRunes(st.CustomInstructions.Peek(), MaxCustomInstructionsRunes) == st.lastAppliedInstructions {
		st.customInstrPending = false
	}
}

func (st *QuickSettingsState) applyCustomInstructions() {
	if st == nil || st.CustomInstructions == nil {
		return
	}
	raw := st.CustomInstructions.Peek()
	clamped := clampRunes(raw, MaxCustomInstructionsRunes)
	if clamped != raw {
		st.CustomInstructions.Set(clamped)
	}
	if st.OnCustomInstructionsChange != nil {
		st.customInstrPending = true
		st.OnCustomInstructionsChange(clamped)
		return
	}
	st.lastAppliedInstructions = clamped
	st.customInstrPending = false
}

// QuickSettingsDesiredHeightWithConfirm returns the tight non-clipping height for each 352px Night-Blue Settings page.
func QuickSettingsDesiredHeightWithConfirm(page QuickSettingsPage, masReadOnly bool, showExecPermRows bool, hasPermNeeded bool, confirmingFullAuto bool) int {
	switch page {
	case QSYourAI:
		return 370
	case QSSwitchAI:
		return 468
	case QSSkills:
		return 340
	case QSVoice:
		return 320
	case QSLanguage:
		return 380
	case QSSafety:
		h := 290
		if confirmingFullAuto {
			h += 64
		}
		return h
	case QSAccess:
		return 284
	case QSChecks:
		return 390
	case QSShortcut:
		return 232
	case QSMore:
		return 472
	case QSCommands:
		return 432
	case QSInstructions:
		return 296
	case QSUpdates:
		return 264
	default:
		// Root 8-row Settings Sheet below the 42px top Bar (exact settings.jpg proportions).
		return 424
	}
}

// QuickSettingsDesiredHeightFor returns the tight height for each drawer page.
func QuickSettingsDesiredHeightFor(page QuickSettingsPage, masReadOnly bool, showExecPermRows bool, hasPermNeeded bool) int {
	return QuickSettingsDesiredHeightWithConfirm(page, masReadOnly, showExecPermRows, hasPermNeeded, false)
}

// QuickSettingsDesiredHeight returns the default height for each drawer page.
func QuickSettingsDesiredHeight(page QuickSettingsPage) int {
	return QuickSettingsDesiredHeightFor(page, buildflags.DisableControlledExecution, runtime.GOOS == "darwin", true)
}

var (
	qsGearIconSVG  = osSVGSlidersGear
	qsChevronRight = osSVGChevronRight
	qsChevronLeft  = osSVGChevronLeft
)

// RenderQuickSettings renders Opensky v0.9.9's exact 352px Night-Blue inline 8-row Settings Sheet
// (and its nested subpages up to 3 levels deep).
func RenderQuickSettings(state *QuickSettingsState) {
	if state == nil {
		return
	}
	rad := osActiveRadii()
	ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
		ui.Dynamic(func() {
			page := QSRoot
			if state.Page != nil {
				page = state.Page.Get()
			}
			switch page {
			case QSYourAI:
				renderQSYourAI(state, rad)
			case QSSwitchAI:
				renderQSSwitchAI(state, rad)
			case QSSkills:
				renderQSSkills(state, rad)
			case QSVoice:
				renderQSVoice(state, rad)
			case QSLanguage:
				renderQSLanguage(state, rad)
			case QSSafety:
				renderQSSafety(state, rad)
			case QSAccess:
				renderQSAccess(state, rad)
			case QSChecks:
				renderQSChecks(state, rad)
			case QSShortcut:
				renderQSShortcut(state, rad)
			case QSMore:
				renderQSMore(state, rad)
			case QSCommands:
				renderQSCommands(state, rad)
			case QSInstructions:
				renderQSInstructions(state, rad)
			case QSUpdates:
				renderQSUpdates(state, rad)
			default:
				renderQSRoot(state, rad)
			}
		})
	})
}

func renderOSDivider() {
	ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(osLine))
}

func renderOSRow(title, subtitle string, subColor s.Color, trailingText string, rad osRadiusSet, onClick func()) {
	ui.Row().Style(
		s.Width(s.Fill),
		s.Padding(s.Pad(9, 16)),
		s.Gap(8),
		s.Align(s.Center),
		s.Cursor(s.CursorPointer),
		s.Hover(s.Background(osFill)),
	).Label(title).OnClick(onClick).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			ui.Text(title).Style(s.FontSize(osFontLabel), s.FontWeight(s.Semibold), s.TextColor(osText), s.NoWrap(true))
			if strings.TrimSpace(subtitle) != "" {
				ui.Text(subtitle).Style(s.FontSize(osFontCaption), s.TextColor(subColor), s.MaxLines(2))
			}
		})
		if trailingText != "" {
			ui.Text(trailingText).Style(s.FontSize(osFontCaption), s.TextColor(osText2), s.NoWrap(true))
		}
		ui.Icon(osSVGChevronRight).Style(s.Width(14), s.Height(14), s.TextColor(osText3), s.NoShrink(true))
	})
}

func renderQSSubHeader(state *QuickSettingsState, title string, backTo QuickSettingsPage, rad osRadiusSet) {
	oc := osCopyFor(state.effectiveLang())
	ui.Row().Style(
		s.Width(s.Fill),
		s.Height(44),
		s.Padding(s.Pad(0, 10)),
		s.Gap(6),
		s.Align(s.Center),
	).Children(func() {
		ui.Box().Style(
			s.Width(30),
			s.Height(30),
			s.Radius(15),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Cursor(s.CursorPointer),
			s.Hover(s.Background(osFillHover)),
		).Label(oc.Back).OnClick(func() {
			state.goPage(backTo)
		}).Children(func() {
			ui.Icon(osSVGChevronLeft).Style(s.Width(16), s.Height(16), s.TextColor(osText))
		})
		ui.Text(title).Style(s.FontSize(osFontHeading), s.FontWeight(s.Semibold), s.TextColor(osText), s.Grow(1), s.MinWidth(0), s.NoWrap(true))
		ui.Box().Style(
			s.Width(30),
			s.Height(30),
			s.Radius(15),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Cursor(s.CursorPointer),
			s.Hover(s.Background(osFillHover)),
		).Label(oc.Close).OnClick(func() {
			if state.OnCloseSheet != nil {
				state.OnCloseSheet()
				return
			}
			state.goPage(QSRoot)
		}).Children(func() {
			ui.Icon(osSVGClose).Style(s.Width(15), s.Height(15), s.TextColor(osText2))
		})
	})
}

// renderQSRoot renders the EXACT 8 rows from Opensky v0.9.9 settings.jpg (zero Save button).
func renderQSRoot(state *QuickSettingsState, rad osRadiusSet) {
	lang := state.effectiveLang()
	oc := osCopyFor(lang)
	compTerm := osPlatformComputerTerm(lang, runtime.GOOS)

	ui.Column().Style(s.Width(s.Fill), s.Padding(s.Pad(2, 0, 8, 0))).Children(func() {
		// 1. Your AI
		aiSub, aiCol := oc.AINotConnected, osWarn
		if state.AIConfigured != nil && state.AIConfigured.Get() {
			aiCol = osText2
			if state.AISummary != nil && strings.TrimSpace(state.AISummary.Get()) != "" {
				aiSub = strings.TrimSpace(state.AISummary.Get())
			} else {
				aiSub = oc.Ready
			}
		}
		renderOSRow(oc.RowYourAI, aiSub, aiCol, "", rad, func() { state.goPage(QSYourAI) })
		renderOSDivider()

		// 2. Voice
		voiceSub := oc.VoiceTextOnly
		if state.VoiceEnabled != nil && state.VoiceEnabled.Get() {
			voiceSub = formatOSVoiceLocalSummary(lang, oc, compTerm)
		}
		renderOSRow(oc.RowVoice, voiceSub, osText2, "", rad, func() { state.goPage(QSVoice) })
		renderOSDivider()

		// 3. Ask before
		askSub := oc.AskSummaryMatters
		rawTier := ""
		if state.ApprovalTier != nil {
			rawTier = strings.ToLower(strings.TrimSpace(state.ApprovalTier.Get()))
		}
		switch config.ApprovalPolicyTier(rawTier) {
		case config.ApprovalPolicyStrict, config.ApprovalPolicyStandard:
			askSub = oc.AskSummaryEvery
		case config.ApprovalPolicyFullAuto:
			askSub = oc.AskSummaryNever
		}
		renderOSRow(oc.RowAskBefore, askSub, osText2, "", rad, func() { state.goPage(QSSafety) })
		renderOSDivider()

		// 4. Access
		accessSub, accessCol := oc.AccessAllOn, osText2
		if missing := state.missingAccessLabels(lang); len(missing) > 0 {
			accessSub = fmt.Sprintf(oc.AccessMissingFmt, strings.Join(missing, firstRunLabel(lang, "list_separator")))
			accessCol = osWarn
		}
		renderOSRow(oc.RowAccess, accessSub, accessCol, "", rad, func() { state.goPage(QSAccess) })
		renderOSDivider()

		// 5. Shortcut
		renderOSRow(oc.RowShortcut, state.effectiveShortcut(), osText2, "", rad, func() { state.goPage(QSShortcut) })
		renderOSDivider()

		// 6. Show Dive Makeup in (inline segmented control)
		lblFirst, lblSecond, lblBoth := osShowInLabels(lang, runtime.GOOS)
		curShow := ShowInBoth
		if state.ShowIn != nil {
			curShow = state.ShowIn.Get()
		}
		ui.Row().Style(s.Width(s.Fill), s.Padding(s.Pad(9, 16)), s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Text(oc.RowShowIn).Style(s.FontSize(osFontLabel), s.FontWeight(s.Semibold), s.TextColor(osText), s.Grow(1), s.MinWidth(0), s.NoWrap(true))
			ui.Row().Style(
				s.Height(28),
				s.Padding(2),
				s.Gap(2),
				s.Radius(rad.Control),
				s.Background(osWell),
			).Children(func() {
				seg := func(val QuickSettingsShowIn, lbl string) {
					selected := curShow == val
					bg := s.Transparent
					fg := osText2
					fw := s.Medium
					if selected {
						bg = osFillHover
						fg = osText
						fw = s.Semibold
					}
					ui.Box().Style(
						s.Padding(s.Pad(0, 8)),
						s.Height(24),
						s.Radius(rad.Small),
						s.Align(s.Center),
						s.Justify(s.Center),
						s.Background(bg),
						s.Cursor(s.CursorPointer),
					).Label(lbl).OnClick(func() {
						if state.ShowIn != nil {
							state.ShowIn.Set(val)
						}
						if state.OnShowInChange != nil {
							state.OnShowInChange(val)
						}
					}).Children(func() {
						ui.Text(lbl).Style(s.FontSize(osFontCaption), s.FontWeight(fw), s.TextColor(fg), s.NoWrap(true))
					})
				}
				seg(ShowInMenuBar, lblFirst)
				seg(ShowInDock, lblSecond)
				seg(ShowInBoth, lblBoth)
			})
		})
		renderOSDivider()

		// 7. Open at login (inline 36x21 #1763e6 switch)
		ui.Row().Style(s.Width(s.Fill), s.Padding(s.Pad(9, 16)), s.Gap(8), s.Align(s.Center), s.Cursor(s.CursorPointer)).OnClick(func() {
			if state.OpenAtLogin == nil {
				return
			}
			next := !state.OpenAtLogin.Peek()
			state.OpenAtLogin.Set(next)
			if state.OnOpenAtLoginChange != nil {
				state.OnOpenAtLoginChange(next)
			}
		}).Children(func() {
			ui.Text(oc.RowOpenAtLogin).Style(s.FontSize(osFontLabel), s.FontWeight(s.Semibold), s.TextColor(osText), s.Grow(1))
			osRenderSwitch(state.OpenAtLogin, oc.RowOpenAtLogin, func(next bool) {
				if state.OnOpenAtLoginChange != nil {
					state.OnOpenAtLoginChange(next)
				}
			})
		})
		renderOSDivider()

		// 8. More (Version X >)
		verText := strings.TrimSpace(state.effectiveVersion())
		if !strings.HasPrefix(strings.ToLower(verText), "version") && !strings.Contains(verText, oc.VersionPrefix) {
			verText = oc.VersionPrefix + " " + strings.TrimPrefix(verText, "v")
		}
		renderOSRow(oc.RowMore, "", osText2, verText, rad, func() { state.goPage(QSMore) })
	})
}

func defaultQuickSettingsAIModelCards(lang Language) []QuickSettingsAIModelCard {
	v := v070For(lang)
	bailianCard := QuickSettingsAIModelCard{
		ID:       "bailian_qwen38",
		Title:    v.OnbPlatformBailian + " · Qwen3.8",
		Provider: v071Label(lang, "provider_bailian_name"),
		Subtitle: v.QSCardBailianSub,
	}
	geminiCard := QuickSettingsAIModelCard{
		ID:       "gemini_4_live",
		Title:    "Google · Gemini 4 Live",
		Provider: "Google",
		Subtitle: v.QSCardGeminiSub,
	}
	openaiCard := QuickSettingsAIModelCard{
		ID:       "openai_realtime",
		Title:    "OpenAI · Realtime 2.1",
		Provider: "OpenAI",
		Subtitle: v.QSCardOpenAISub,
	}
	if defaultMultiPlatform(lang) == config.PlatformBailian {
		bailianCard.Recommended = true
		return []QuickSettingsAIModelCard{bailianCard, geminiCard, openaiCard}
	}
	geminiCard.Recommended = true
	return []QuickSettingsAIModelCard{geminiCard, bailianCard, openaiCard}
}

func renderQSYourAI(state *QuickSettingsState, rad osRadiusSet) {
	lang := state.effectiveLang()
	oc := osCopyFor(lang)
	renderQSSubHeader(state, oc.RowYourAI, QSRoot, rad)

	ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(320)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(s.Pad(6, 16, 16, 16)), s.Gap(10)).Children(func() {
			// Current account + Switch >
			provName := oc.AINotConnected
			if state.ActiveProviderName != nil && strings.TrimSpace(state.ActiveProviderName.Get()) != "" {
				provName = strings.TrimSpace(state.ActiveProviderName.Get())
			}
			statusTxt := oc.AINotConnected
			if state.AIConfigured != nil && state.AIConfigured.Get() {
				statusTxt = oc.Ready
			}
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Cursor(s.CursorPointer)).Label(oc.SwitchAI).OnClick(func() {
				state.goPage(QSSwitchAI)
			}).Children(func() {
				ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
					ui.Text(provName).Style(s.FontSize(osFontLabel), s.FontWeight(s.Semibold), s.TextColor(osText))
					ui.Text(statusTxt).Style(s.FontSize(osFontCaption), s.TextColor(osText2))
				})
				ui.Text(oc.SwitchAI).Style(s.FontSize(osFontCaption), s.TextColor(osText2))
				ui.Icon(osSVGChevronRight).Style(s.Width(14), s.Height(14), s.TextColor(osText3))
			})
			renderOSDivider()

			// Radio model cards
			var cards []QuickSettingsAIModelCard
			if state.ModelCards != nil {
				cards = state.ModelCards.Get()
			}
			for _, c := range cards {
				card := c
				st := "radio_off"
				if card.Active {
					st = "radio_on"
				}
				ui.Row().Style(
					s.Width(s.Fill),
					s.Padding(s.Pad(8, 6)),
					s.Gap(10),
					s.Align(s.Center),
					s.Radius(rad.Control),
					s.Cursor(s.CursorPointer),
					s.Hover(s.Background(osFill)),
				).Label(card.Title).OnClick(func() {
					if state.OnSwitchAIModel != nil {
						state.OnSwitchAIModel(card.ID)
					}
				}).Children(func() {
					osPaintStatusCircle(20, st)
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
						ui.Text(card.Title).Style(s.FontSize(osFontLabel), s.FontWeight(s.Semibold), s.TextColor(osText))
						if card.Subtitle != "" {
							ui.Text(card.Subtitle).Style(s.FontSize(osFontCaption), s.TextColor(osText2), s.MaxLines(2))
						}
					})
					if card.Recommended {
						ui.Box().Style(s.Padding(s.Pad(3, 8)), s.Radius(rad.Pill), s.Background(osFillHover), s.NoShrink(true)).Children(func() {
							ui.Text(oc.Suggested).Style(s.FontSize(osFontCaption), s.FontWeight(s.Semibold), s.TextColor(osText))
						})
					}
				})
			}

			// ChatGPT Speed (Normal / Fast) segmented row — shown ONLY when active provider is ChatGPT/Codex.
			activeID := ""
			if state.ActiveProviderID != nil {
				activeID = strings.ToLower(strings.TrimSpace(state.ActiveProviderID.Get()))
			}
			activeName := ""
			if state.ActiveProviderName != nil {
				activeName = strings.ToLower(strings.TrimSpace(state.ActiveProviderName.Get()))
			}
			isChatGPT := activeID == "chatgpt" || activeID == "codex" || activeName == "chatgpt"
			if isChatGPT {
				renderOSDivider()
				fastOn := state.ChatGPTFastMode != nil && state.ChatGPTFastMode.Get()
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
					ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
						ui.Text(oc.Speed).Style(s.FontSize(osFontLabel), s.FontWeight(s.Semibold), s.TextColor(osText))
						ui.Text(oc.SpeedFastHint).Style(s.FontSize(osFontCaption), s.TextColor(osText2))
					})
					ui.Row().Style(s.Height(28), s.Padding(2), s.Gap(2), s.Radius(rad.Control), s.Background(osWell)).Children(func() {
						spd := func(fast bool, lbl string) {
							sel := fastOn == fast
							bg := s.Transparent
							if sel {
								bg = osFillHover
							}
							ui.Box().Style(s.Padding(s.Pad(0, 10)), s.Height(24), s.Radius(rad.Small), s.Align(s.Center), s.Justify(s.Center), s.Background(bg), s.Cursor(s.CursorPointer)).Label(lbl).OnClick(func() {
								if state.ChatGPTFastMode != nil {
									state.ChatGPTFastMode.Set(fast)
								}
								if state.OnChatGPTFastChange != nil {
									state.OnChatGPTFastChange(fast)
								}
							}).Children(func() {
								ui.Text(lbl).Style(s.FontSize(osFontCaption), s.FontWeight(s.Medium), s.TextColor(osText))
							})
						}
						spd(false, oc.SpeedNormal)
						spd(true, oc.SpeedFast)
					})
				})
			}

			// Live conversation switch (ONLY on supported providers: Google / OpenAI / OpenRouter).
			if state.LiveConversationCapable != nil && state.LiveConversationCapable.Get() {
				renderOSDivider()
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
					ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
						ui.Text(oc.LiveConversation).Style(s.FontSize(osFontLabel), s.FontWeight(s.Semibold), s.TextColor(osText))
						ui.Text(oc.LiveConversationHint).Style(s.FontSize(osFontCaption), s.TextColor(osText2))
					})
					osRenderSwitch(state.LiveConversation, oc.LiveConversation, func(on bool) {
						if state.OnLiveConversationChange != nil {
							state.OnLiveConversationChange(on)
						}
					})
				})
			}

			if state.ActiveSwitchNotice != nil {
				if msg := strings.TrimSpace(state.ActiveSwitchNotice.Get()); msg != "" {
					ui.Text(msg).Style(s.FontSize(osFontCaption), s.TextColor(osWarn))
				}
			}
		})
	})
}

// renderQSSwitchAI provides the inline 4-way AI switcher reusing Setup's DetectAPIKeyProvider (4A)
// and ValidateCustomServerURL (AI-8) with zero network traffic until user confirms.
func renderQSSwitchAI(state *QuickSettingsState, rad osRadiusSet) {
	lang := state.effectiveLang()
	oc := osCopyFor(lang)
	renderQSSubHeader(state, oc.SwitchAI, QSYourAI, rad)

	ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(416)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(s.Pad(8, 16, 16, 16)), s.Gap(10)).Children(func() {
			wayRow := func(title, sub string, fn func()) {
				ui.Row().Style(
					s.Width(s.Fill),
					s.Padding(s.Pad(10, 12)),
					s.Gap(8),
					s.Align(s.Center),
					s.Radius(rad.Tile),
					s.Background(osFill),
					s.Cursor(s.CursorPointer),
					s.Hover(s.Background(osFillHover)),
				).Label(title).OnClick(fn).Children(func() {
					ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
						ui.Text(title).Style(s.FontSize(osFontLabel), s.FontWeight(s.Semibold), s.TextColor(osText))
						ui.Text(sub).Style(s.FontSize(osFontCaption), s.TextColor(osText2))
					})
					ui.Icon(osSVGChevronRight).Style(s.Width(14), s.Height(14), s.TextColor(osText3))
				})
			}

			// 1. ChatGPT OAuth
			wayRow(oc.SwitchChatGPT, oc.SwitchChatGPTSub, func() {
				if state.OnSwitchChatGPT != nil {
					state.OnSwitchChatGPT()
					return
				}
				if state.OnOpenAISetup != nil {
					state.OnOpenAISetup()
				}
			})

			// 2. Local model
			wayRow(oc.SwitchLocal, oc.SwitchLocalSub, func() {
				if state.OnSwitchLocalModel != nil {
					state.OnSwitchLocalModel()
					return
				}
				if state.OnOpenAISetup != nil {
					state.OnOpenAISetup()
				}
			})

			// 3. Paste API key (4A live zero-network prefix detection)
			renderOSDivider()
			ui.Text(oc.SwitchAPIKey).Style(s.FontSize(osFontLabel), s.FontWeight(s.Semibold), s.TextColor(osText))
			if state.SwitchKeyInput != nil {
				ui.TextInput(state.SwitchKeyInput).Placeholder(oc.KeyPlaceholder).Password(true).Style(
					s.Width(s.Fill),
					s.Height(42),
					s.Padding(s.Pad(0, 12)),
					s.Radius(rad.Tile),
					s.Background(osWell),
					s.BorderWidth(1),
					s.BorderColor(osLine),
					s.FontSize(osFontLabel),
					s.TextColor(osText),
					s.PlaceholderColor(osText3),
				)
				det := config.DetectAPIKeyProvider(state.SwitchKeyInput.Get())
				rawKey := strings.TrimSpace(state.SwitchKeyInput.Get())
				if rawKey != "" {
					switch {
					case det.Recognized:
						ui.Text(fmt.Sprintf(oc.KeyRecognizedFmt, keyProviderLabel(det.Provider, lang))).Style(s.FontSize(osFontCaption), s.TextColor(osOK))
						if notice := localizedProviderPrivacyNotice(lang, det.Provider, false); notice != "" {
							ui.Text(notice).Style(s.FontSize(osFontCaption), s.TextColor(osText2))
						}
						ui.Row().Style(
							s.Width(s.Fill),
							s.Height(36),
							s.Radius(rad.Pill),
							s.Background(osPrimary),
							s.Align(s.Center),
							s.Justify(s.Center),
							s.Cursor(s.CursorPointer),
						).Label(oc.Connect).OnClick(func() {
							if state.OnSwitchAPIKey != nil {
								state.OnSwitchAPIKey(det.Provider, rawKey)
							}
						}).Children(func() {
							ui.Text(oc.Connect).Style(s.FontSize(osFontLabel), s.FontWeight(s.Semibold), s.TextColor(osOnLight))
						})
					case det.Ambiguous:
						ui.Text(oc.KeyAmbiguous).Style(s.FontSize(osFontCaption), s.TextColor(osWarn))
						ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Wrap(true)).Children(func() {
							for _, cand := range det.AmbiguousCandidates {
								pID := cand
								lbl := keyProviderLabel(pID, lang)
								ui.Box().Style(
									s.Padding(s.Pad(5, 10)),
									s.Radius(rad.Pill),
									s.Background(osFill),
									s.Cursor(s.CursorPointer),
									s.Hover(s.Background(osFillHover)),
								).Label(lbl).OnClick(func() {
									if state.OnSwitchAPIKey != nil {
										state.OnSwitchAPIKey(pID, rawKey)
									}
								}).Children(func() {
									ui.Text(lbl).Style(s.FontSize(osFontCaption), s.TextColor(osText))
								})
							}
						})
					default:
						ui.Text(oc.KeyUnknown).Style(s.FontSize(osFontCaption), s.TextColor(osWarn))
					}
				}
			}

			// 4. Own OpenAI-compatible server (AI-8 URL policy)
			renderOSDivider()
			ui.Text(oc.SwitchServer).Style(s.FontSize(osFontLabel), s.FontWeight(s.Semibold), s.TextColor(osText))
			if state.SwitchServerURL != nil {
				ui.TextInput(state.SwitchServerURL).Placeholder(oc.ServerPlaceholder).Style(
					s.Width(s.Fill),
					s.Height(40),
					s.Padding(s.Pad(0, 12)),
					s.Radius(rad.Tile),
					s.Background(osWell),
					s.BorderWidth(1),
					s.BorderColor(osLine),
					s.FontSize(osFontLabel),
					s.TextColor(osText),
					s.PlaceholderColor(osText3),
				)
				rawURL := strings.TrimSpace(state.SwitchServerURL.Get())
				if rawURL != "" {
					normURL, insecureLAN, err := config.ValidateCustomServerURL(rawURL)
					if err != nil {
						ui.Text(oc.ServerHTTPPublicErr).Style(s.FontSize(osFontCaption), s.TextColor(osWarn))
					} else {
						if insecureLAN {
							ui.Text(oc.ServerHTTPWarn).Style(s.FontSize(osFontCaption), s.TextColor(osWarn))
						}
						ui.Row().Style(
							s.Width(s.Fill),
							s.Height(36),
							s.Radius(rad.Pill),
							s.Background(osPrimary),
							s.Align(s.Center),
							s.Justify(s.Center),
							s.Cursor(s.CursorPointer),
						).Label(oc.Connect).OnClick(func() {
							model := ""
							if state.SwitchServerModel != nil {
								model = strings.TrimSpace(state.SwitchServerModel.Get())
							}
							key := ""
							if state.SwitchKeyInput != nil {
								key = strings.TrimSpace(state.SwitchKeyInput.Get())
							}
							if state.OnSwitchCustomServer != nil {
								state.OnSwitchCustomServer(normURL, model, key)
							}
						}).Children(func() {
							ui.Text(oc.Connect).Style(s.FontSize(osFontLabel), s.FontWeight(s.Semibold), s.TextColor(osOnLight))
						})
					}
				}
			}
			if state.SwitchFeedback != nil {
				if msg := strings.TrimSpace(state.SwitchFeedback.Get()); msg != "" {
					ui.Text(msg).Style(s.FontSize(osFontCaption), s.TextColor(osWarn))
				}
			}
		})
	})
}

func renderQSSkills(state *QuickSettingsState, rad osRadiusSet) {
	lang := state.effectiveLang()
	v := v070For(lang)
	renderQSSubHeader(state, v.QSDesktopSkills, QSRoot, rad)
	ui.Column().Style(s.Width(s.Fill), s.Padding(s.Pad(12, 16)), s.Gap(8)).Children(func() {
		ui.Text(v.QSSkillsEmpty).Style(s.FontSize(osFontCaption), s.TextColor(osText2))
	})
}

func renderQSVoice(state *QuickSettingsState, rad osRadiusSet) {
	lang := state.effectiveLang()
	oc := osCopyFor(lang)
	compTerm := osPlatformComputerTerm(lang, runtime.GOOS)
	renderQSSubHeader(state, oc.RowVoice, QSRoot, rad)

	ui.Column().Style(s.Width(s.Fill), s.Padding(s.Pad(4, 0, 14, 0))).Children(func() {
		// Voice switch
		ui.Row().Style(s.Width(s.Fill), s.Padding(s.Pad(10, 16)), s.Align(s.Center), s.Cursor(s.CursorPointer)).OnClick(func() {
			if state.VoiceEnabled == nil {
				return
			}
			next := !state.VoiceEnabled.Peek()
			state.VoiceEnabled.Set(next)
			if state.OnVoiceEnabledChange != nil {
				state.OnVoiceEnabledChange(next)
			}
		}).Children(func() {
			ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
				ui.Text(oc.RowVoice).Style(s.FontSize(osFontLabel), s.FontWeight(s.Semibold), s.TextColor(osText))
				ui.Text(oc.VoiceSwitchSub).Style(s.FontSize(osFontCaption), s.TextColor(osText2))
			})
			osRenderSwitch(state.VoiceEnabled, oc.RowVoice, func(next bool) {
				if state.OnVoiceEnabledChange != nil {
					state.OnVoiceEnabledChange(next)
				}
			})
		})
		renderOSDivider()

		// Language -> searchable picker page
		renderOSRow(oc.Language, nativeLanguageLabel(lang), osText2, "", rad, func() {
			state.goPage(QSLanguage)
		})
		renderOSDivider()

		// Listen when opened
		ui.Row().Style(s.Width(s.Fill), s.Padding(s.Pad(10, 16)), s.Align(s.Center)).Children(func() {
			ui.Text(oc.ListenWhenOpened).Style(s.FontSize(osFontLabel), s.FontWeight(s.Semibold), s.TextColor(osText), s.Grow(1), s.MinWidth(0))
			osRenderSwitch(state.AutoListen, oc.ListenWhenOpened, func(next bool) {
				if state.OnAutoListenChange != nil {
					state.OnAutoListenChange(next)
				}
			})
		})
		renderOSDivider()

		// ChatGPT local speech-to-text switch
		localSTTLbl := fmt.Sprintf(oc.LocalSTTFmt, compTerm)
		ui.Row().Style(s.Width(s.Fill), s.Padding(s.Pad(10, 16)), s.Align(s.Center)).Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
				ui.Text(localSTTLbl).Style(s.FontSize(osFontLabel), s.FontWeight(s.Semibold), s.TextColor(osText))
				ui.Text(oc.LocalSTTSub).Style(s.FontSize(osFontCaption), s.TextColor(osText2))
			})
			osRenderSwitch(state.ChatGPTLocalSTT, localSTTLbl, func(next bool) {
				if state.OnChatGPTLocalSTTChange != nil {
					state.OnChatGPTLocalSTTChange(next)
				}
			})
		})
		renderOSDivider()

		// Explicit "Who hears you" disclosure line
		who := fmt.Sprintf(oc.WhoHearsLocalFmt, compTerm)
		if state.LiveConversation != nil && state.LiveConversation.Get() {
			prov := "AI"
			if state.ActiveProviderName != nil && strings.TrimSpace(state.ActiveProviderName.Get()) != "" {
				prov = strings.TrimSpace(state.ActiveProviderName.Get())
			}
			who = fmt.Sprintf(oc.WhoHearsProviderFmt, prov)
		}
		ui.Row().Style(s.Width(s.Fill), s.Padding(s.Pad(10, 16))).Children(func() {
			ui.Text(who).Style(s.FontSize(osFontCaption), s.TextColor(osText2))
		})
	})
}

// renderQSLanguage renders the searchable native-script language picker (settings-language).
func renderQSLanguage(state *QuickSettingsState, rad osRadiusSet) {
	lang := state.effectiveLang()
	oc := osCopyFor(lang)
	renderQSSubHeader(state, oc.Language, QSVoice, rad)

	ui.Column().Style(s.Width(s.Fill), s.Padding(s.Pad(6, 16, 14, 16)), s.Gap(8)).Children(func() {
		if state.LanguageSearch != nil {
			ui.TextInput(state.LanguageSearch).Placeholder(oc.LanguageSearchPH).Style(
				s.Width(s.Fill),
				s.Height(36),
				s.Padding(s.Pad(0, 10)),
				s.Radius(rad.Tile),
				s.Background(osWell),
				s.BorderWidth(1),
				s.BorderColor(osLine),
				s.FontSize(osFontLabel),
				s.TextColor(osText),
				s.PlaceholderColor(osText3),
			)
		}
		q := ""
		if state.LanguageSearch != nil {
			q = strings.ToLower(strings.TrimSpace(state.LanguageSearch.Get()))
		}
		ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(268)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
				for _, l := range AllConcreteLanguages() {
					candidate := l
					native := nativeLanguageLabel(candidate)
					if q != "" && !strings.Contains(strings.ToLower(native), q) && !strings.Contains(strings.ToLower(string(candidate)), q) {
						continue
					}
					selected := candidate == lang
					st := "radio_off"
					if selected {
						st = "radio_on"
					}
					ui.Row().Style(
						s.Width(s.Fill),
						s.Padding(s.Pad(8, 10)),
						s.Gap(10),
						s.Align(s.Center),
						s.Radius(rad.Control),
						s.Cursor(s.CursorPointer),
						s.Hover(s.Background(osFill)),
					).Label(native).OnClick(func() {
						if state.Lang != nil {
							state.Lang.Set(candidate)
						}
						if state.OnLangChange != nil {
							state.OnLangChange(candidate)
						}
						state.goPage(QSVoice)
					}).Children(func() {
						osPaintStatusCircle(18, st)
						ui.Text(native).Style(s.FontSize(osFontLabel), s.FontWeight(s.Medium), s.TextColor(osText))
					})
				}
			})
		})
	})
}

// renderQSSafety renders the exact 3-radio Opensky "Ask before" sheet (settings-ask.jpg / settings-ask-never.jpg).
func renderQSSafety(state *QuickSettingsState, rad osRadiusSet) {
	lang := state.effectiveLang()
	oc := osCopyFor(lang)
	renderQSSubHeader(state, oc.RowAskBefore, QSRoot, rad)

	rawTier := ""
	if state.ApprovalTier != nil {
		rawTier = strings.ToLower(strings.TrimSpace(state.ApprovalTier.Get()))
	}
	curTier := config.ApprovalPolicyTier(rawTier)
	isEvery := curTier == config.ApprovalPolicyStrict || curTier == config.ApprovalPolicyStandard
	isNever := curTier == config.ApprovalPolicyFullAuto
	isMatters := !isEvery && !isNever

	radioRow := func(title, sub string, active bool, suggested bool, onSelect func()) {
		st := "radio_off"
		if active {
			st = "radio_on"
		}
		ui.Row().Style(
			s.Width(s.Fill),
			s.Padding(s.Pad(10, 16)),
			s.Gap(12),
			s.Align(s.Center),
			s.Cursor(s.CursorPointer),
			s.Hover(s.Background(osFill)),
		).Label(title).OnClick(onSelect).Children(func() {
			osPaintStatusCircle(20, st)
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
				ui.Text(title).Style(s.FontSize(osFontLabel), s.FontWeight(s.Semibold), s.TextColor(osText))
				ui.Text(sub).Style(s.FontSize(osFontCaption), s.TextColor(osText2))
			})
			if suggested {
				ui.Box().Style(s.Padding(s.Pad(3, 9)), s.Radius(rad.Pill), s.Background(osFillHover), s.NoShrink(true)).Children(func() {
					ui.Text(oc.Suggested).Style(s.FontSize(osFontCaption), s.FontWeight(s.Semibold), s.TextColor(osText))
				})
			}
		})
	}

	applyPreset := func(mode config.ExecutionStartupMode, tier config.ApprovalPolicyTier) {
		if state.ApprovalTier != nil {
			state.ApprovalTier.Set(string(tier))
		}
		if state.ExecMode != nil {
			state.ExecMode.Set(mode != config.ExecutionModeReadOnly)
		}
		if state.ConfirmingFullAuto != nil {
			state.ConfirmingFullAuto.Set(tier == config.ApprovalPolicyFullAuto)
		}
		if state.OnSelectExecPreset != nil {
			state.OnSelectExecPreset(mode, tier)
		}
	}

	ui.Column().Style(s.Width(s.Fill), s.Padding(s.Pad(4, 0, 14, 0)), s.Gap(2)).Children(func() {
		radioRow(oc.AskMattersTitle, oc.AskMattersSub, isMatters, true, func() {
			applyPreset(config.ExecutionModeAuto, config.ApprovalPolicyRelaxedSafe)
		})
		radioRow(oc.AskEveryTitle, oc.AskEverySub, isEvery, false, func() {
			applyPreset(config.ExecutionModeApproval, config.ApprovalPolicyStrict)
		})
		radioRow(oc.AskNeverTitle, oc.AskNeverSub, isNever, false, func() {
			applyPreset(config.ExecutionModeAuto, config.ApprovalPolicyFullAuto)
		})
		if isNever || (state.ConfirmingFullAuto != nil && state.ConfirmingFullAuto.Get()) {
			ui.Row().Style(s.Width(s.Fill), s.Padding(s.Pad(8, 16, 4, 16))).Children(func() {
				ui.Text(oc.AskNeverWarn).Style(s.FontSize(osFontCaption), s.TextColor(osWarn))
			})
		} else {
			ui.Row().Style(s.Width(s.Fill), s.Padding(s.Pad(8, 16, 4, 16))).Children(func() {
				ui.Text(oc.AskAlwaysStopHint).Style(s.FontSize(osFontCaption), s.TextColor(osText2))
			})
		}
	})
}

func renderQSAccess(state *QuickSettingsState, rad osRadiusSet) {
	lang := state.effectiveLang()
	oc := osCopyFor(lang)
	compTerm := osPlatformComputerTerm(lang, runtime.GOOS)
	renderQSSubHeader(state, oc.RowAccess, QSRoot, rad)

	screenOK := state.ScreenPermissionOK != nil && state.ScreenPermissionOK.Get()
	micOK := state.MicPermissionOK != nil && state.MicPermissionOK.Get()
	execOK := state.ExecMode != nil && state.ExecMode.Get()
	if state.ExecPermNeeded != nil && strings.TrimSpace(state.ExecPermNeeded.Get()) != "" {
		execOK = false
	}

	permRow := func(title, sub string, ok bool, onClick func()) {
		st := "warn"
		rightTxt := oc.Off
		if ok {
			st = "ok"
			rightTxt = oc.On
		}
		ui.Row().Style(
			s.Width(s.Fill),
			s.Padding(s.Pad(9, 16)),
			s.Gap(12),
			s.Align(s.Center),
			s.Cursor(s.CursorPointer),
			s.Hover(s.Background(osFill)),
		).Label(title).OnClick(onClick).Children(func() {
			osPaintStatusCircle(24, st)
			ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
				ui.Text(title).Style(s.FontSize(osFontLabel), s.FontWeight(s.Semibold), s.TextColor(osText))
				ui.Text(sub).Style(s.FontSize(osFontCaption), s.TextColor(osText2))
			})
			ui.Text(rightTxt).Style(s.FontSize(osFontCaption), s.TextColor(osText2))
		})
	}

	ui.Column().Style(s.Width(s.Fill), s.Padding(s.Pad(2, 0, 14, 0))).Children(func() {
		permRow(oc.PermMic, oc.PermMicSub, micOK, func() {
			if state.OnOpenOSSettings != nil {
				state.OnOpenOSSettings("mic")
			}
		})
		renderOSDivider()
		permRow(oc.PermClickType, oc.PermClickTypeSub, execOK, func() {
			if state.OnOpenExecPermSettings != nil {
				state.OnOpenExecPermSettings("accessibility")
			}
		})
		renderOSDivider()
		permRow(oc.PermSeeScreen, oc.PermSeeScreenSub, screenOK, func() {
			if state.OnOpenOSSettings != nil {
				state.OnOpenOSSettings("screen")
			}
		})
		ui.Row().Style(s.Width(s.Fill), s.Padding(s.Pad(10, 16, 6, 16))).Children(func() {
			ui.Text(fmt.Sprintf(oc.TestStaysLocalFmt, compTerm)).Style(s.FontSize(osFontCaption), s.TextColor(osText2))
		})
		ui.Row().Style(s.Width(s.Fill), s.Padding(s.Pad(2, 16, 0, 16))).Children(func() {
			ui.Row().Style(
				s.Width(s.Fill),
				s.Height(36),
				s.Radius(rad.Pill),
				s.Background(osFillHover),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.Cursor(s.CursorPointer),
			).Label(oc.CheckMyComputer).OnClick(func() {
				if state.OnRunSelfCheck != nil {
					state.OnRunSelfCheck()
				}
				state.goPage(QSChecks)
			}).Children(func() {
				ui.Text(oc.CheckMyComputer).Style(s.FontSize(osFontLabel), s.FontWeight(s.Semibold), s.TextColor(osText))
			})
		})
	})
}

// renderQSChecks renders the 5 non-destructive Computer Check results (settings-checks.jpg).
func renderQSChecks(state *QuickSettingsState, rad osRadiusSet) {
	lang := state.effectiveLang()
	oc := osCopyFor(lang)
	compTerm := osPlatformComputerTerm(lang, runtime.GOOS)
	renderQSSubHeader(state, oc.CheckTitle, QSAccess, rad)

	ui.Column().Style(s.Width(s.Fill), s.Padding(s.Pad(2, 0, 14, 0))).Children(func() {
		var rep *SelfCheckReport
		if state.SelfCheckReport != nil {
			rep = state.SelfCheckReport.Get()
		}
		if rep != nil && len(rep.Rows) > 0 {
			for i, row := range rep.Rows {
				st := "ok"
				rTxt := oc.Ready
				if row.Status == SelfCheckWarn {
					st = "warn"
					rTxt = oc.Off
				}
				ui.Row().Style(s.Width(s.Fill), s.Padding(s.Pad(9, 16)), s.Gap(12), s.Align(s.Center)).Children(func() {
					osPaintStatusCircle(24, st)
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
						ui.Text(row.Label).Style(s.FontSize(osFontLabel), s.FontWeight(s.Semibold), s.TextColor(osText))
						ui.Text(row.Detail).Style(s.FontSize(osFontCaption), s.TextColor(osText2), s.MaxLines(2))
					})
					ui.Text(rTxt).Style(s.FontSize(osFontCaption), s.TextColor(osText2))
				})
				if i < len(rep.Rows)-1 {
					renderOSDivider()
				}
			}
		} else {
			ui.Row().Style(s.Width(s.Fill), s.Padding(s.Pad(16, 16))).Children(func() {
				ui.Text(oc.Checking).Style(s.FontSize(osFontLabel), s.TextColor(osText2))
			})
		}
		ui.Row().Style(s.Width(s.Fill), s.Padding(s.Pad(10, 16, 8, 16))).Children(func() {
			ui.Text(fmt.Sprintf(oc.CheckFooterFmt, compTerm)).Style(s.FontSize(osFontCaption), s.TextColor(osText2))
		})
		ui.Row().Style(s.Width(s.Fill), s.Padding(s.Pad(0, 16))).Children(func() {
			ui.Row().Style(
				s.Width(s.Fill),
				s.Height(36),
				s.Radius(rad.Pill),
				s.Background(osFillHover),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.Cursor(s.CursorPointer),
			).Label(oc.CheckAgain).OnClick(func() {
				if state.OnRunSelfCheck != nil {
					state.OnRunSelfCheck()
				}
			}).Children(func() {
				ui.Text(oc.CheckAgain).Style(s.FontSize(osFontLabel), s.FontWeight(s.Semibold), s.TextColor(osText))
			})
		})
	})
}

// renderQSShortcut renders 3D keycaps (#d7e7fa / #7f9fc6) + instant press-to-record (settings-shortcut.jpg).
func renderQSShortcut(state *QuickSettingsState, rad osRadiusSet) {
	lang := state.effectiveLang()
	oc := osCopyFor(lang)
	renderQSSubHeader(state, oc.RowShortcut, QSRoot, rad)

	shortcut := state.effectiveShortcut()
	keys := strings.Fields(shortcut)
	if len(keys) == 0 {
		keys = []string{shortcut}
	}
	recording := state.ShortcutRecording != nil && state.ShortcutRecording.Get()

	if recording {
		ui.Box().Style(s.Width(s.Fill), s.Height(1)).AutoFocus().OnKey(func(ev ui.KeyEvent) bool {
			if ev.Key == ui.KeyEscape {
				state.ShortcutRecording.Set(false)
				return true
			}
			keyName := shortcutKeyNameFromEvent(ev.Key)
			if keyName == "" {
				return false
			}
			mods := []string{}
			if ev.Mods&ui.Ctrl != 0 {
				mods = append(mods, "Ctrl")
			}
			if ev.Mods&ui.Alt != 0 {
				mods = append(mods, "Alt")
			}
			if ev.Mods&ui.Shift != 0 {
				mods = append(mods, "Shift")
			}
			if ev.Mods&ui.Cmd != 0 {
				mods = append(mods, "Cmd")
			}
			if len(mods) == 0 {
				return false
			}
			accel := strings.Join(append(mods, keyName), "+")
			state.ShortcutRecording.Set(false)
			if state.ShortcutLabel != nil {
				state.ShortcutLabel.Set(formatShortcutDisplayLabelForOS(accel, runtime.GOOS))
			}
			if state.OnShortcutRecordCommit != nil {
				state.OnShortcutRecordCommit(accel)
			}
			return true
		})
	}

	ui.Column().Style(s.Width(s.Fill), s.Padding(s.Pad(8, 16, 16, 16)), s.Gap(12), s.Align(s.Center)).Children(func() {
		ui.Row().Style(
			s.Width(s.Fill),
			s.Height(78),
			s.Radius(rad.Tile),
			s.Background(osWell),
			s.Gap(10),
			s.Align(s.Center),
			s.Justify(s.Center),
		).Children(func() {
			if recording {
				ui.Text(oc.ShortcutRecordHint).Style(s.FontSize(osFontLabel), s.FontWeight(s.Medium), s.TextColor(osIce))
				return
			}
			for _, k := range keys {
				keyText := k
				ui.Box().Style(
					s.Padding(s.Pad(8, 14)),
					s.Radius(rad.Control),
					s.Background(osKeyFace),
					s.BorderWidth(2),
					s.BorderColor(osKeySide),
					s.Shadow(osShadowPrimary),
				).Children(func() {
					ui.Text(keyText).Style(s.FontSize(osFontBody), s.FontWeight(s.Semibold), s.TextColor(osOnLight))
				})
			}
		})
		if conflict := ""; state.ShortcutConflictText != nil {
			conflict = strings.TrimSpace(state.ShortcutConflictText.Get())
			if conflict != "" {
				ui.Text(conflict).Style(s.FontSize(osFontCaption), s.TextColor(osWarn))
			} else {
				ui.Text(oc.ShortcutHint).Style(s.FontSize(osFontCaption), s.TextColor(osText2))
			}
		} else {
			ui.Text(oc.ShortcutHint).Style(s.FontSize(osFontCaption), s.TextColor(osText2))
		}
		ui.Row().Style(
			s.Width(s.Fill),
			s.Height(36),
			s.Radius(rad.Pill),
			s.Background(osFillHover),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Cursor(s.CursorPointer),
		).Label(oc.Change).OnClick(func() {
			if state.ShortcutRecording != nil {
				state.ShortcutRecording.Set(!state.ShortcutRecording.Peek())
			}
		}).Children(func() {
			lbl := oc.Change
			if recording {
				lbl = oc.Cancel
			}
			ui.Text(lbl).Style(s.FontSize(osFontLabel), s.FontWeight(s.Semibold), s.TextColor(osText))
		})
	})
}

func shortcutKeyNameFromEvent(k ui.Key) string {
	switch k {
	case ui.KeySpace:
		return "Space"
	case ui.KeyA:
		return "A"
	case ui.KeyB:
		return "B"
	case ui.KeyC:
		return "C"
	case ui.KeyD:
		return "D"
	case ui.KeyE:
		return "E"
	case ui.KeyF:
		return "F"
	case ui.KeyG:
		return "G"
	case ui.KeyH:
		return "H"
	case ui.KeyI:
		return "I"
	case ui.KeyJ:
		return "J"
	case ui.KeyK:
		return "K"
	case ui.KeyL:
		return "L"
	case ui.KeyM:
		return "M"
	case ui.KeyN:
		return "N"
	case ui.KeyO:
		return "O"
	case ui.KeyP:
		return "P"
	case ui.KeyQ:
		return "Q"
	case ui.KeyR:
		return "R"
	case ui.KeyS:
		return "S"
	case ui.KeyT:
		return "T"
	case ui.KeyU:
		return "U"
	case ui.KeyV:
		return "V"
	case ui.KeyW:
		return "W"
	case ui.KeyX:
		return "X"
	case ui.KeyY:
		return "Y"
	case ui.KeyZ:
		return "Z"
	default:
		return ""
	}
}

type fullAutoConfirmGesture struct {
	pressed       bool
	releasedReady bool
	releasedAt    time.Time
}

func (g *fullAutoConfirmGesture) reset() {
	if g == nil {
		return
	}
	g.pressed = false
	g.releasedReady = false
	g.releasedAt = time.Time{}
}

func (g *fullAutoConfirmGesture) handlePointer(ev ui.PointerEvent) {
	if g == nil {
		return
	}
	switch ev.Kind {
	case ui.PointerPress:
		if ev.Button == 0 {
			g.pressed = true
			g.releasedReady = false
			g.releasedAt = time.Time{}
		} else {
			g.reset()
		}
	case ui.PointerRelease:
		if ev.Button == 0 && g.pressed {
			g.pressed = false
			g.releasedReady = true
			g.releasedAt = time.Now()
		} else {
			g.reset()
		}
	case ui.PointerCancel:
		g.reset()
	}
}

func (g *fullAutoConfirmGesture) consumeClick() bool {
	if g == nil || !g.releasedReady {
		g.reset()
		return false
	}
	elapsed := time.Since(g.releasedAt)
	g.reset()
	return elapsed >= 0 && elapsed <= 250*time.Millisecond
}

func renderFullAutoConfirmBanner(lang Language, rad RadiusSpec, gesture *fullAutoConfirmGesture, onCancel, onConfirm func()) {
	v78 := v078For(lang)
	ui.Column().Style(
		s.Width(s.Fill),
		s.Padding(s.Pad(8, 10)),
		s.Gap(8),
		s.Radius(rad.Input),
		s.Background(tokStatusWarnBg),
		s.BorderWidth(1),
		s.BorderColor(s.LightDark(s.Hex("#FDE68A"), s.RGBA(245, 158, 11, 0.38))),
	).Children(func() {
		ui.Text(v78.FullAutoConfirmBody).Style(s.FontSize(osFontCaption), s.TextColor(tokStatusWarnFg))
		ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Align(s.Center), s.Justify(s.End)).Children(func() {
			ui.Row().Style(styleGhostPillBtn, s.Padding(s.Pad(5, 10)), s.Radius(rad.Button), s.NoShrink(true)).Label(v78.FullAutoConfirmCancel).OnClick(func() {
				if gesture != nil {
					gesture.reset()
				}
				if onCancel != nil {
					onCancel()
				}
			}).Children(func() {
				ui.Text(v78.FullAutoConfirmCancel).Style(s.FontSize(osFontCaption), s.FontWeight(s.Medium), s.TextColor(tokInkPrimary), s.NoWrap(true))
			})
			ui.Row().Style(
				s.Padding(s.Pad(5, 12)),
				s.Radius(rad.Button),
				s.NoShrink(true),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.Background(s.Hex("#7C3AED")),
				s.BorderWidth(1),
				s.BorderColor(s.Hex("#F43F5E")),
				s.Cursor(s.CursorPointer),
			).Label(v78.FullAutoConfirmBtn).OnKey(func(k ui.KeyEvent) bool {
				if k.Key == ui.KeyEnter || k.Key == ui.KeySpace {
					if gesture != nil {
						gesture.reset()
					}
					return true
				}
				return false
			}).OnKeyUp(func(k ui.KeyEvent) bool {
				if k.Key == ui.KeyEnter || k.Key == ui.KeySpace {
					if gesture != nil {
						gesture.reset()
					}
					return true
				}
				return false
			}).OnFocus(func(focused bool) {
				if !focused && gesture != nil {
					gesture.reset()
				}
			}).OnPointer(func(ev ui.PointerEvent) {
				if gesture != nil {
					gesture.handlePointer(ev)
				}
			}).OnClick(func() {
				if gesture != nil && !gesture.consumeClick() {
					return
				}
				if onConfirm != nil {
					onConfirm()
				}
			}).Children(func() {
				ui.Text(v78.FullAutoConfirmBtn).Style(s.FontSize(osFontCaption), s.FontWeight(s.Semibold), s.TextColor(s.Hex("#FFFFFF")), s.NoWrap(true))
			})
		})
	})
}

// renderQSMore renders the EXACT 9 items under More (settings-more.jpg / settings-window.jpg).
// Zero legacy 7-Tab Control Center / sandbox / replay links per 2A.
func renderQSMore(state *QuickSettingsState, rad osRadiusSet) {
	lang := state.effectiveLang()
	oc := osCopyFor(lang)
	renderQSSubHeader(state, oc.RowMore, QSRoot, rad)

	ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(420)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(s.Pad(2, 0, 12, 0))).Children(func() {
			// 1. What you can say
			renderOSRow(oc.MoreWhatYouCanSay, oc.MoreWhatYouCanSaySub, osText2, "", rad, func() {
				state.goPage(QSCommands)
			})
			renderOSDivider()

			// 2. Instructions (only page with explicit Save)
			renderOSRow(oc.MoreInstructions, oc.MoreInstructionsSub, osText2, "", rad, func() {
				state.goPage(QSInstructions)
			})
			renderOSDivider()

			// 3. Screen to share until you quit (shown ONLY when multi-display)
			dispCount := 1
			if state.DisplayCount != nil {
				dispCount = state.DisplayCount.Get()
			}
			if dispCount > 1 {
				curDisp := oc.MoreScreenUsing
				if state.PinnedDisplayLabel != nil && strings.TrimSpace(state.PinnedDisplayLabel.Get()) != "" {
					curDisp = strings.TrimSpace(state.PinnedDisplayLabel.Get())
				}
				renderOSRow(oc.MoreScreenShare, curDisp, osText2, "", rad, func() {
					if state.DisplayOptions == nil {
						return
					}
					opts := state.DisplayOptions.Get()
					if len(opts) == 0 {
						return
					}
					next := opts[0]
					for i, opt := range opts {
						if opt == curDisp {
							next = opts[(i+1)%len(opts)]
							break
						}
					}
					if state.PinnedDisplayLabel != nil {
						state.PinnedDisplayLabel.Set(next)
					}
					if state.OnSelectPinnedDisplay != nil {
						state.OnSelectPinnedDisplay(next)
					}
				})
				renderOSDivider()
			}

			// 4. One window only (settings-window.jpg)
			oneWinSub := oc.MoreOneWindowSub
			if state.WindowLockEnabled != nil && state.WindowLockEnabled.Get() {
				oneWinSub = oc.MoreOneWindowOnSub
			}
			ui.Row().Style(s.Width(s.Fill), s.Padding(s.Pad(9, 16)), s.Gap(10), s.Align(s.Center)).Children(func() {
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
					ui.Text(oc.MoreOneWindow).Style(s.FontSize(osFontLabel), s.FontWeight(s.Semibold), s.TextColor(osText))
					ui.Text(oneWinSub).Style(s.FontSize(osFontCaption), s.TextColor(osText2))
				})
				osRenderSwitch(state.WindowLockEnabled, oc.MoreOneWindow, func(on bool) {
					if state.OnToggleWindowLock != nil {
						state.OnToggleWindowLock(on)
					}
				})
			})
			renderOSDivider()

			// 5. Slower mouse
			ui.Row().Style(s.Width(s.Fill), s.Padding(s.Pad(9, 16)), s.Gap(10), s.Align(s.Center)).Children(func() {
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
					ui.Text(oc.MoreSlowerMouse).Style(s.FontSize(osFontLabel), s.FontWeight(s.Semibold), s.TextColor(osText))
					ui.Text(oc.MoreSlowerMouseSub).Style(s.FontSize(osFontCaption), s.TextColor(osText2))
				})
				osRenderSwitch(state.SlowerMouse, oc.MoreSlowerMouse, func(on bool) {
					if state.OnSlowerMouseChange != nil {
						state.OnSlowerMouseChange(on)
					}
				})
			})
			renderOSDivider()

			// 6. Share button names
			ui.Row().Style(s.Width(s.Fill), s.Padding(s.Pad(9, 16)), s.Gap(10), s.Align(s.Center)).Children(func() {
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
					ui.Text(oc.MoreShareBtnNames).Style(s.FontSize(osFontLabel), s.FontWeight(s.Semibold), s.TextColor(osText))
					ui.Text(oc.MoreShareBtnNamesSub).Style(s.FontSize(osFontCaption), s.TextColor(osText2))
				})
				osRenderSwitch(state.ShareButtonNames, oc.MoreShareBtnNames, func(on bool) {
					if state.OnShareButtonNamesChange != nil {
						state.OnShareButtonNamesChange(on)
					}
				})
			})
			renderOSDivider()

			// 7. Pause when I move the mouse (Linux ONLY per spec)
			if runtime.GOOS == "linux" {
				curSens := "easily"
				if state.LinuxMouseSensitivity != nil && state.LinuxMouseSensitivity.Get() != "" {
					curSens = state.LinuxMouseSensitivity.Get()
				}
				ui.Row().Style(s.Width(s.Fill), s.Padding(s.Pad(9, 16)), s.Gap(8), s.Align(s.Center)).Children(func() {
					ui.Text(oc.MorePauseMouse).Style(s.FontSize(osFontLabel), s.FontWeight(s.Semibold), s.TextColor(osText), s.Grow(1), s.MinWidth(0))
					ui.Row().Style(s.Height(28), s.Padding(2), s.Gap(2), s.Radius(rad.Control), s.Background(osWell)).Children(func() {
						opt := func(val, lbl string) {
							bg := s.Transparent
							if curSens == val {
								bg = osFillHover
							}
							ui.Box().Style(s.Padding(s.Pad(0, 7)), s.Height(24), s.Radius(rad.Small), s.Align(s.Center), s.Justify(s.Center), s.Background(bg), s.Cursor(s.CursorPointer)).Label(lbl).OnClick(func() {
								if state.LinuxMouseSensitivity != nil {
									state.LinuxMouseSensitivity.Set(val)
								}
								if state.OnLinuxMouseSensitivityChange != nil {
									state.OnLinuxMouseSensitivityChange(val)
								}
							}).Children(func() {
								ui.Text(lbl).Style(s.FontSize(osFontCaption), s.TextColor(osText), s.NoWrap(true))
							})
						}
						opt("easily", oc.MorePauseEasily)
						opt("normal", oc.MorePauseNormal)
						opt("less", oc.MorePauseLess)
					})
				})
				renderOSDivider()
			}

			// 8. Updates
			updSub := oc.MoreUpdatesUpToDate
			if state.UpdateStatusLabel != nil && strings.TrimSpace(state.UpdateStatusLabel.Get()) != "" {
				updSub = strings.TrimSpace(state.UpdateStatusLabel.Get())
			}
			renderOSRow(oc.MoreUpdates, updSub, osText2, "", rad, func() {
				state.goPage(QSUpdates)
			})
			renderOSDivider()

			// 9. Set up again (re-opens Onboarding Setup)
			renderOSRow(oc.MoreSetUpAgain, "", osText2, "", rad, func() {
				if state.OnRerunOnboarding != nil {
					state.OnRerunOnboarding()
				}
			})
		})
	})
}

func renderQSCommands(state *QuickSettingsState, rad osRadiusSet) {
	ctx := ui.Current()
	lang := state.effectiveLang()
	oc := osCopyFor(lang)
	renderQSSubHeader(state, oc.MoreWhatYouCanSay, QSMore, rad)

	copiedPhrase := state.copiedPhrase
	if copiedPhrase == nil {
		copiedPhrase = ui.NewSignal("")
		state.copiedPhrase = copiedPhrase
	}
	ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(380)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(s.Pad(6, 16, 14, 16)), s.Gap(6)).Children(func() {
			for _, item := range LocalCommandCheatSheet(lang) {
				it := item
				ui.Row().Style(
					s.Width(s.Fill),
					s.Padding(s.Pad(8, 10)),
					s.Gap(8),
					s.Align(s.Center),
					s.Radius(rad.Control),
					s.Background(osFill),
					s.Cursor(s.CursorPointer),
					s.Hover(s.Background(osFillHover)),
				).Label(it.Phrase).OnClick(func() {
					if ctx != nil {
						ctx.WriteClipboardThen(it.Phrase, func(err error) {
							if err == nil {
								copiedPhrase.Set(it.Phrase)
							}
						})
					}
				}).Children(func() {
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
						ui.Text(it.Phrase).Style(s.FontSize(osFontLabel), s.FontWeight(s.Semibold), s.TextColor(osText))
						ui.Text(it.Description).Style(s.FontSize(osFontCaption), s.TextColor(osText2))
					})
					if copiedPhrase.Get() == it.Phrase {
						ui.Text(oc.Copied).Style(s.FontSize(osFontCaption), s.TextColor(osOK))
					} else {
						ui.Icon(osSVGCopy).Style(s.Width(14), s.Height(14), s.TextColor(osText2))
					}
				})
			}
		})
	})
}

// renderQSInstructions is the ONLY Settings page with an explicit white Save pill button (settings-instructions.jpg).
func renderQSInstructions(state *QuickSettingsState, rad osRadiusSet) {
	lang := state.effectiveLang()
	oc := osCopyFor(lang)
	renderQSSubHeader(state, oc.MoreInstructions, QSMore, rad)

	provName := "AI"
	if state.ActiveProviderName != nil && strings.TrimSpace(state.ActiveProviderName.Get()) != "" {
		provName = strings.TrimSpace(state.ActiveProviderName.Get())
	}

	ui.Column().Style(s.Width(s.Fill), s.Padding(s.Pad(6, 16, 16, 16)), s.Gap(12)).Children(func() {
		draftSig := state.InstructionsDraft
		if draftSig == nil {
			draftSig = state.CustomInstructions
		}
		if draftSig != nil {
			ui.TextArea(draftSig).
				Lines(5, 6).
				MaxLength(MaxCustomInstructionsRunes).
				Style(
					s.Width(s.Fill),
					s.Padding(s.Pad(10, 12)),
					s.Radius(rad.Tile),
					s.Background(osWell),
					s.BorderWidth(1),
					s.BorderColor(osLine),
					s.FontSize(osFontLabel),
					s.TextColor(osText),
					s.PlaceholderColor(osText3),
				)
		}
		ui.Text(fmt.Sprintf(oc.MoreInstructionsWarnFmt, provName)).Style(s.FontSize(osFontCaption), s.TextColor(osText2))
		ui.Row().Style(
			s.Width(s.Fill),
			s.Height(38),
			s.Radius(rad.Pill),
			s.Background(osPrimary),
			s.Shadow(osShadowPrimary),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Cursor(s.CursorPointer),
			s.Pressed(s.Scale(0.97)),
		).Label(oc.Save).OnClick(func() {
			if draftSig != nil && state.CustomInstructions != nil {
				clamped := clampRunes(draftSig.Peek(), MaxCustomInstructionsRunes)
				draftSig.Set(clamped)
				state.CustomInstructions.Set(clamped)
				state.applyCustomInstructions()
			}
			state.goPage(QSMore)
		}).Children(func() {
			ui.Text(oc.Save).Style(s.FontSize(osFontLabel), s.FontWeight(s.Semibold), s.TextColor(osOnLight))
		})
	})
}

func renderQSUpdates(state *QuickSettingsState, rad osRadiusSet) {
	lang := state.effectiveLang()
	oc := osCopyFor(lang)
	renderQSSubHeader(state, oc.MoreUpdates, QSMore, rad)

	verText := strings.TrimSpace(state.effectiveVersion())
	if !strings.Contains(verText, oc.VersionPrefix) {
		verText = oc.VersionPrefix + " " + strings.TrimPrefix(verText, "v")
	}
	status := oc.MoreUpdatesUpToDate
	if state.UpdateStatusLabel != nil && strings.TrimSpace(state.UpdateStatusLabel.Get()) != "" {
		status = strings.TrimSpace(state.UpdateStatusLabel.Get())
	}

	ui.Column().Style(s.Width(s.Fill), s.Padding(s.Pad(8, 16, 16, 16)), s.Gap(12)).Children(func() {
		ui.Column().Style(s.Gap(2)).Children(func() {
			ui.Text(verText).Style(s.FontSize(osFontLabel), s.FontWeight(s.Semibold), s.TextColor(osText))
			ui.Text(status).Style(s.FontSize(osFontCaption), s.TextColor(osText2))
		})
		renderOSDivider()
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
			ui.Text(oc.MoreUpdatesDaily).Style(s.FontSize(osFontLabel), s.FontWeight(s.Semibold), s.TextColor(osText), s.Grow(1))
			osRenderSwitch(state.AutoCheckUpdates, oc.MoreUpdatesDaily, func(on bool) {
				if state.OnAutoUpdateChange != nil {
					state.OnAutoUpdateChange(on)
				}
			})
		})
		ui.Text(oc.MoreUpdatesGitHubNote).Style(s.FontSize(osFontCaption), s.TextColor(osText2))
		checkLbl := oc.CheckNow
		if state.UpdateChecking != nil && state.UpdateChecking.Get() {
			checkLbl = oc.Checking
		}
		ui.Row().Style(
			s.Width(s.Fill),
			s.Height(36),
			s.Radius(rad.Pill),
			s.Background(osPrimary),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Cursor(s.CursorPointer),
		).Label(checkLbl).OnClick(func() {
			if state.UpdateChecking != nil && state.UpdateChecking.Peek() {
				return
			}
			if state.GitHubUpdateDisclosed != nil {
				state.GitHubUpdateDisclosed.Set(true)
			}
			if state.OnCheckUpdates != nil {
				state.OnCheckUpdates()
			}
		}).Children(func() {
			ui.Text(checkLbl).Style(s.FontSize(osFontLabel), s.FontWeight(s.Semibold), s.TextColor(osOnLight))
		})
	})
}
