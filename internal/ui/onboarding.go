package ui

import (
	"fmt"
	"math"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/web-casa/divemakeup/internal/buildflags"
	"github.com/web-casa/divemakeup/internal/config"
	"github.com/web-casa/divemakeup/internal/control"
)

// Clean-room 1.8px stroke icons kept for backwards compatibility inside internal/ui.
var (
	iconOnbKey          = iconOSKey
	iconOnbTerminal     = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="4" width="18" height="16" rx="3"/><polyline points="7.5 9.5 10.5 12 7.5 14.5"/><line x1="12.5" y1="14.5" x2="16.5" y2="14.5"/></svg>`))
	iconOnbServer       = iconOSServer
	iconOnbFolder       = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M3.5 7.5a2 2 0 0 1 2-2h4.2l1.8 2h7a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2h-13a2 2 0 0 1-2-2v-10Z"/></svg>`))
	iconOnbChevronLeft  = iconOSBack
	iconOnbChevronRight = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><polyline points="9 18 15 12 9 6"/></svg>`))
	iconOnbSpinnerDot   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round"><path d="M12 3a9 9 0 0 1 9 9"/></svg>`))
)

// OnboardingCLIAgent represents discovery/probe metadata for one read-only CLI subscription agent.
type OnboardingCLIAgent struct {
	ID               string
	DisplayName      string
	Tier             int // 1 or 2
	Installed        bool
	Version          string
	SupportsVision   bool
	ReadOnlyVerified bool
	AuthHint         string
}

func defaultMultiPlatform(lang Language) config.PlatformID {
	switch lang {
	case LangZH, LangZHTW:
		return config.PlatformBailian
	default:
		return config.PlatformOpenRouter
	}
}

func defaultSingleAPIPlatform(lang Language) config.PlatformID {
	_ = lang
	return config.PlatformGemini
}

func firstPlatformPreset(id config.PlatformID) string {
	_, presets := config.PlatformPrimaryModelPresets(id)
	if len(presets) > 0 {
		return presets[0]
	}
	return ""
}

func setOnboardingPlatform(state *OnboardingUIState, id config.PlatformID) {
	if state == nil {
		return
	}
	if state.SelectedPlatform != nil {
		state.SelectedPlatform.Set(id)
	}
	if state.SelectedModel != nil {
		state.SelectedModel.Set(firstPlatformPreset(id))
	}
	if state.CustomModelDraft != nil {
		state.CustomModelDraft.Set("")
	}
	if state.PrefixHintText != nil {
		state.PrefixHintText.Set("")
	}
}

func effectiveModelDraftPeek(customSig, selectedSig *ui.Signal[string]) string {
	if customSig != nil {
		if c := strings.TrimSpace(customSig.Peek()); c != "" {
			return c
		}
	}
	if selectedSig != nil {
		return strings.TrimSpace(selectedSig.Peek())
	}
	return ""
}

func onboardingSubviewForPlatform(id config.PlatformID) string {
	if slices.Contains(config.MultiModelPlatformIDs(), id) {
		return "multi_platform"
	}
	return "apikey"
}

func hasUnappliedCLICustomDraft(st *OnboardingUIState) bool {
	if st == nil || st.CustomCLIModelDraft == nil {
		return false
	}
	draft := strings.TrimSpace(st.CustomCLIModelDraft.Get())
	if draft == "" {
		return false
	}
	applied := ""
	if st.AppliedCLIModel != nil {
		applied = strings.TrimSpace(st.AppliedCLIModel.Get())
	}
	return draft != applied
}

func defaultEndpointForLocalBackend(backend string) string {
	var mode config.LocalRuntimeMode
	switch strings.ToLower(strings.TrimSpace(backend)) {
	case string(config.LocalRuntimeOllama):
		mode = config.LocalRuntimeOllama
	case string(config.LocalRuntimeLMStudio):
		mode = config.LocalRuntimeLMStudio
	case string(config.LocalRuntimeLemonade):
		mode = config.LocalRuntimeLemonade
	case string(config.LocalRuntimeOMLX):
		mode = config.LocalRuntimeOMLX
	default:
		mode = config.LocalRuntimeEmbedded
	}
	return (config.LocalLLMConfig{}).LoopbackBaseURLForMode(mode)
}

func (st *OnboardingUIState) effectiveEndpointForLocalBackend(backend string) string {
	var local config.LocalLLMConfig
	if st != nil && st.SavedLocalLLM != nil {
		local = st.SavedLocalLLM.Peek()
	}
	switch strings.ToLower(strings.TrimSpace(backend)) {
	case string(config.LocalRuntimeOllama):
		return local.EffectiveOllamaBaseURL()
	case string(config.LocalRuntimeLMStudio):
		return local.EffectiveLMStudioBaseURL()
	case string(config.LocalRuntimeLemonade):
		return local.EffectiveLemonadeBaseURL()
	case string(config.LocalRuntimeOMLX):
		return local.EffectiveOMLXBaseURL()
	default:
		return local.LoopbackBaseURLForMode(config.LocalRuntimeEmbedded)
	}
}

// SyncLocalEndpointsFromConfig caches persisted local loopback URLs so Setup restores custom ports.
func (st *OnboardingUIState) SyncLocalEndpointsFromConfig(local config.LocalLLMConfig) {
	if st == nil {
		return
	}
	if st.SavedLocalLLM != nil {
		st.SavedLocalLLM.Set(local)
	}
	if st.LocalEndpointDraft != nil && strings.TrimSpace(st.LocalEndpointDraft.Peek()) == "" {
		backend := ""
		if st.SelectedLocalBackend != nil {
			backend = strings.ToLower(strings.TrimSpace(st.SelectedLocalBackend.Peek()))
		}
		if backend != "" && backend != string(config.LocalRuntimeEmbedded) {
			st.LocalEndpointDraft.Set(st.effectiveEndpointForLocalBackend(backend))
		}
	}
}

func localizedPrefixHint(lang Language, rawKey string) string {
	_, code := config.HintPlatformForKeyPrefixCode(rawKey)
	v := v070For(lang)
	switch code {
	case config.PrefixAdvisoryBailianCodingPlan:
		return v.OnbHintBailianCodingPlan
	case config.PrefixAdvisoryGemini:
		return v.OnbHintGemini
	case config.PrefixAdvisoryOpenRouter:
		return v.OnbHintOpenRouter
	case config.PrefixAdvisoryOpenAIProj:
		return v.OnbHintOpenAIProj
	case config.PrefixAdvisoryAnthropic:
		return v.OnbHintAnthropic
	case config.PrefixAdvisoryGroq:
		return v.OnbHintGroq
	case config.PrefixAdvisorySharedSK:
		return v.OnbHintSharedSK
	default:
		return ""
	}
}

func localizedPermissionStatus(lang Language, raw string) string {
	c := copyFor(lang)
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "granted":
		return c.PermGranted
	case "denied":
		return c.PermDenied
	case "not_determined":
		return c.PermNotDetermined
	case "not_required":
		return c.PermNotRequired
	default:
		return c.PermUnknown
	}
}

// OnboardingUIState holds reactive Signals for the Opensky v0.9.9 8-step Night-Blue Setup wizard.
// All previously exported fields and callbacks are preserved for zero-change compatibility with app.go.
type OnboardingUIState struct {
	Lang               *ui.Signal[Language]
	Theme              *ui.Signal[ThemeMode]
	ReduceMotion       *ui.Signal[bool]
	ReduceTransparency *ui.Signal[bool]
	Step               *ui.Signal[control.OnboardingStep]
	ScreenPermStatus   *ui.Signal[string]
	MicPermStatus      *ui.Signal[string]
	ShowRestartButton  *ui.Signal[bool]
	ProviderReady      *ui.Signal[bool]
	CompletedSandboxes *ui.Signal[*[]string]
	StatusMessage      *ui.Signal[string]

	HelpMode         *ui.Signal[OnboardingHelpMode]
	FullAutoSaved    *ui.Signal[bool]
	ExecActive       *ui.Signal[bool]
	ExecPermNeeded   *ui.Signal[string]
	ShowExecPermRows bool

	// Choose-AI & provider configuration signals.
	ChooseAICard          *ui.Signal[string] // "chatgpt", "local", "apikey", "server", "multi_platform", "cli", "store_cloud"
	ChooseAISubview       *ui.Signal[string] // "", "chatgpt", "local", "apikey", "server", "multi_platform", "cli"
	SelectedPlatform      *ui.Signal[config.PlatformID]
	SelectedModel         *ui.Signal[string]
	CustomModelDraft      *ui.Signal[string]
	ShowAllPlatforms      *ui.Signal[bool]
	APIKeyDraft           *ui.Signal[string]
	SecondaryKeyDraft     *ui.Signal[string]
	CustomBaseURLDraft    *ui.Signal[string]
	BailianRegion         *ui.Signal[string]
	BailianWorkspaceDraft *ui.Signal[string]
	PrefixHintText        *ui.Signal[string]
	ProbeStatusText       *ui.Signal[string]
	ProbeStatusError      *ui.Signal[bool]
	ActivatedRoles        *ui.Signal[[]string]
	ProbeBusy             *ui.Signal[bool]
	LocalDownloadBusy     *ui.Signal[bool]
	LocalDownloadPct      *ui.Signal[int]
	SelectedLocalBackend  *ui.Signal[string]
	SelectedLocalModel    *ui.Signal[string]
	CustomLocalModelDraft *ui.Signal[string]
	LocalEndpointDraft    *ui.Signal[string]
	LocalAPIKeyDraft      *ui.Signal[string]
	LocalDiscoveredModels *ui.Signal[[]string]
	LocalStatusText       *ui.Signal[string]
	LocalStatusError      *ui.Signal[bool]
	SavedLocalLLM         *ui.Signal[config.LocalLLMConfig]
	CLIAgents             *ui.Signal[[]OnboardingCLIAgent]
	CLITier2OptIn         *ui.Signal[bool]
	SelectedCLIID         *ui.Signal[string]
	SelectedCLIModel      *ui.Signal[string]
	AppliedCLIModel       *ui.Signal[string]
	CustomCLIModelDraft   *ui.Signal[string]
	CLIProbing            *ui.Signal[bool]
	TextOnlyMode          *ui.Signal[bool]
	ShortcutLabel         *ui.Signal[string]
	ShortcutVerified      *ui.Signal[bool]
	CoachTaskCircleDone   *ui.Signal[bool]
	CoachTaskSkillDone    *ui.Signal[bool]
	CoachTaskSafetyDone   *ui.Signal[bool]

	// Opensky 0.9.9 8-step Setup sub-state signals.
	VoiceTryHeard          *ui.Signal[bool]
	VoiceTrySilentHint     *ui.Signal[bool]
	MicDeniedRecovery      *ui.Signal[bool]
	LinuxWhisperReady      *ui.Signal[bool]
	ChatGPTConnected       *ui.Signal[bool]
	ChatGPTError           *ui.Signal[bool]
	LocalDownloadStopped   *ui.Signal[bool]
	LocalSpaceInsufficient *ui.Signal[bool]
	LocalDownloadedGB      *ui.Signal[float64]
	LocalMemoryGB          *ui.Signal[int]
	LocalFreeDiskGB        *ui.Signal[int]
	LocalShowAltBackends   *ui.Signal[bool]
	ServerURLDraft         *ui.Signal[string]
	ServerAPIKeyDraft      *ui.Signal[string]
	ServerConnected        *ui.Signal[bool]
	ServerNoAnswer         *ui.Signal[bool]
	ServerManualModelMode  *ui.Signal[bool]
	ServerManualModelDraft *ui.Signal[string]
	ServerModels           *ui.Signal[[]string]
	ServerSelectedModel    *ui.Signal[string]
	AccessPermStatus       *ui.Signal[string]
	AccessDragHelperActive *ui.Signal[bool]
	KeyAmbiguousChoice     *ui.Signal[config.PlatformID]
	KeySuggestedModel      *ui.Signal[string]
	ShortcutPressed        *ui.Signal[bool]
	PracticeActiveIdx      *ui.Signal[int]
	OpenAtLogin            *ui.Signal[bool]
	ProviderDisplayName    *ui.Signal[string]
	ProviderSkippedFlag    *ui.Signal[bool]

	// Existing callbacks preserved identically.
	OnStart             func()
	OnBack              func()
	OnOpenScreenSetting func()
	OnOpenMicSetting    func()
	OnRecheckPerms      func()
	OnRestartAfterTCC   func()
	OnSkipOffline       func()
	OnContinuePerms     func()
	OnOpenSettings      func()
	OnOpenURL           func(rawURL string)
	OnContinueProvider  func()
	OnSkipProvider      func()
	OnRunSandbox        func(sandboxID string)
	OnResetGuide        func()
	OnFinish            func()
	OnContext           func(ctx *ui.Context)

	OnTrySandbox                      func()
	OnVerifyAndApplyPlatform          func(platform config.PlatformID, primaryKey, secondaryKey, region, workspaceID, customURL string)
	OnVerifyAndApplyPlatformWithModel func(platform config.PlatformID, primaryKey, secondaryKey, region, workspaceID, customURL, selectedModel string)
	OnContinueLocalBackground         func()
	OnProbeLocalBackend               func(backend, endpoint, apiKey string)
	OnApplyLocalBackend               func(backend, endpoint, apiKey, modelID string)
	OnDiscoverCLI                     func(allowTier2 bool)
	OnSelectCLI                       func(agentID string, allowTier2 bool)
	OnSelectCLIWithModel              func(agentID string, allowTier2 bool, modelID string)
	OnRevealAppInFinder               func()
	OnPollPermissions                 func()
	OnRunCoachTask                    func(taskID string)
	OnTextOnlyModeChange              func(textOnly bool)
	OnOpenExecPermSettings            func(target string)

	// Optional Opensky 8-step callbacks (nil-safe with clean local state fallbacks).
	OnAdvanceMic          func(skipped bool)
	OnAdvanceVoiceTry     func(heard bool)
	OnAdvanceShortcut     func()
	OnAdvancePractice     func()
	OnOpenAtLoginChange   func(on bool)
	OnConnectChatGPT      func()
	OnConnectServer       func(url, apiKey string)
	OnCancelLocalDownload func()
	OnResumeLocalDownload func()
	OnCheckLocalSpace     func()
	OnOpenAccessSettings  func(target string)

	// Unexported animation & test hooks.
	sky                     *skyAltimeterState
	previewCycleIdx         *ui.Signal[int]
	micPulsePhase           *ui.Signal[int]
	osOverride              string
	showFinderRevealForTest bool
	storeModeForTest        *bool
}

// NewOnboardingUIState constructs OnboardingUIState synchronized with initial state.
func NewOnboardingUIState(langSig *ui.Signal[Language], initial control.OnboardingState, perms control.PermissionSnapshot) *OnboardingUIState {
	if langSig == nil {
		langSig = ui.NewSignal(LangZH)
	}
	sbCopy := slices.Clone(initial.CompletedSandboxes)
	initPlatform := defaultMultiPlatform(langSig.Peek())
	initLocalBackend := string(config.LocalRuntimeEmbedded)
	if buildflags.DisableExternalRuntimeDownload || buildflags.IsStoreBuild() {
		initLocalBackend = string(config.LocalRuntimeOllama)
	}
	initHelpMode := HelpModeOperate
	if buildflags.DisableControlledExecution {
		initHelpMode = HelpModeGuide
	}
	initAccess := perms.Accessibility
	if initAccess == "" {
		if runtime.GOOS == "windows" {
			initAccess = "not_required"
		} else {
			initAccess = "not_determined"
		}
	}
	return &OnboardingUIState{
		Lang:                   langSig,
		Theme:                  ui.NewSignal(ThemeDark),
		ReduceMotion:           ui.NewSignal(false),
		ReduceTransparency:     ui.NewSignal(false),
		Step:                   ui.NewSignal(initial.Step),
		ScreenPermStatus:       ui.NewSignal(perms.ScreenRecording),
		MicPermStatus:          ui.NewSignal(perms.Microphone),
		ShowRestartButton:      ui.NewSignal(false),
		ProviderReady:          ui.NewSignal(false),
		CompletedSandboxes:     ui.NewSignal(&sbCopy),
		StatusMessage:          ui.NewSignal(""),
		HelpMode:               ui.NewSignal(initHelpMode),
		FullAutoSaved:          ui.NewSignal(false),
		ExecActive:             ui.NewSignal(false),
		ExecPermNeeded:         ui.NewSignal(""),
		ShowExecPermRows:       false,
		ChooseAICard:           ui.NewSignal("chatgpt"),
		ChooseAISubview:        ui.NewSignal(""),
		SelectedPlatform:       ui.NewSignal(initPlatform),
		SelectedModel:          ui.NewSignal(firstPlatformPreset(initPlatform)),
		CustomModelDraft:       ui.NewSignal(""),
		ShowAllPlatforms:       ui.NewSignal(false),
		APIKeyDraft:            ui.NewSignal(""),
		SecondaryKeyDraft:      ui.NewSignal(""),
		CustomBaseURLDraft:     ui.NewSignal(""),
		BailianRegion:          ui.NewSignal(string(config.QwenRegionCN)),
		BailianWorkspaceDraft:  ui.NewSignal(""),
		PrefixHintText:         ui.NewSignal(""),
		ProbeStatusText:        ui.NewSignal(""),
		ProbeStatusError:       ui.NewSignal(false),
		ActivatedRoles:         ui.NewSignalFunc[[]string](nil, slices.Equal),
		ProbeBusy:              ui.NewSignal(false),
		LocalDownloadBusy:      ui.NewSignal(false),
		LocalDownloadPct:       ui.NewSignal(0),
		SelectedLocalBackend:   ui.NewSignal(initLocalBackend),
		SelectedLocalModel:     ui.NewSignal(config.DefaultOllamaVisionModel),
		CustomLocalModelDraft:  ui.NewSignal(""),
		LocalEndpointDraft:     ui.NewSignal(""),
		LocalAPIKeyDraft:       ui.NewSignal(""),
		LocalDiscoveredModels:  ui.NewSignalFunc[[]string](nil, slices.Equal),
		LocalStatusText:        ui.NewSignal(""),
		LocalStatusError:       ui.NewSignal(false),
		SavedLocalLLM:          ui.NewSignal(config.LocalLLMConfig{}),
		CLIAgents:              ui.NewSignalFunc[[]OnboardingCLIAgent](nil, slices.Equal),
		CLITier2OptIn:          ui.NewSignal(false),
		SelectedCLIID:          ui.NewSignal(""),
		SelectedCLIModel:       ui.NewSignal(""),
		AppliedCLIModel:        ui.NewSignal(""),
		CustomCLIModelDraft:    ui.NewSignal(""),
		CLIProbing:             ui.NewSignal(false),
		TextOnlyMode:           ui.NewSignal(false),
		ShortcutLabel:          ui.NewSignal(openskyTermsForOS(runtime.GOOS).ShortcutShort),
		ShortcutVerified:       ui.NewSignal(false),
		CoachTaskCircleDone:    ui.NewSignal(false),
		CoachTaskSkillDone:     ui.NewSignal(false),
		CoachTaskSafetyDone:    ui.NewSignal(false),
		VoiceTryHeard:          ui.NewSignal(false),
		VoiceTrySilentHint:     ui.NewSignal(false),
		MicDeniedRecovery:      ui.NewSignal(false),
		LinuxWhisperReady:      ui.NewSignal(runtime.GOOS != "linux"),
		ChatGPTConnected:       ui.NewSignal(false),
		ChatGPTError:           ui.NewSignal(false),
		LocalDownloadStopped:   ui.NewSignal(false),
		LocalSpaceInsufficient: ui.NewSignal(false),
		LocalDownloadedGB:      ui.NewSignal(0.0),
		LocalMemoryGB:          ui.NewSignal(16),
		LocalFreeDiskGB:        ui.NewSignal(128),
		LocalShowAltBackends:   ui.NewSignal(false),
		ServerURLDraft:         ui.NewSignal(""),
		ServerAPIKeyDraft:      ui.NewSignal(""),
		ServerConnected:        ui.NewSignal(false),
		ServerNoAnswer:         ui.NewSignal(false),
		ServerManualModelMode:  ui.NewSignal(false),
		ServerManualModelDraft: ui.NewSignal(""),
		ServerModels:           ui.NewSignalFunc[[]string](nil, slices.Equal),
		ServerSelectedModel:    ui.NewSignal(""),
		AccessPermStatus:       ui.NewSignal(initAccess),
		AccessDragHelperActive: ui.NewSignal(false),
		KeyAmbiguousChoice:     ui.NewSignal(config.PlatformID("")),
		KeySuggestedModel:      ui.NewSignal(""),
		ShortcutPressed:        ui.NewSignal(false),
		PracticeActiveIdx:      ui.NewSignal(0),
		OpenAtLogin:            ui.NewSignal(false),
		ProviderDisplayName:    ui.NewSignal(""),
		ProviderSkippedFlag:    ui.NewSignal(initial.ProviderSkipped),
		sky:                    newSkyAltimeterState(control.StepAltitude(initial.Step)),
		previewCycleIdx:        ui.NewSignal(0),
		micPulsePhase:          ui.NewSignal(0),
	}
}

func (st *OnboardingUIState) effectiveOS() string {
	if st != nil && strings.TrimSpace(st.osOverride) != "" {
		return strings.ToLower(strings.TrimSpace(st.osOverride))
	}
	return runtime.GOOS
}

// SetCompletedSandboxes safely updates the completed-sandboxes pointer Signal on the UI thread.
func (st *OnboardingUIState) SetCompletedSandboxes(ids []string) {
	cp := slices.Clone(ids)
	st.CompletedSandboxes.Set(&cp)
}

// SetActivatedRoles clones and publishes honestly activated model roles on the UI thread.
func (st *OnboardingUIState) SetActivatedRoles(roles []string) {
	if st == nil || st.ActivatedRoles == nil {
		return
	}
	st.ActivatedRoles.Set(slices.Clone(roles))
}

// SetCLIAgents clones and publishes discovered read-only CLI agents on the UI thread.
func (st *OnboardingUIState) SetCLIAgents(agents []OnboardingCLIAgent) {
	if st == nil || st.CLIAgents == nil {
		return
	}
	st.CLIAgents.Set(slices.Clone(agents))
}

// SetProbeStatus updates both ProbeStatusText and ProbeStatusError atomically on the UI thread.
func (st *OnboardingUIState) SetProbeStatus(msg string, isErr bool) {
	if st == nil {
		return
	}
	if st.ProbeStatusError != nil {
		st.ProbeStatusError.Set(isErr)
	}
	if st.ProbeStatusText != nil {
		st.ProbeStatusText.Set(msg)
	}
}

func looksLikeProbeFailureText(msg string) bool {
	lower := strings.ToLower(strings.TrimSpace(msg))
	if lower == "" {
		return false
	}
	for _, needle := range []string{
		"verification failed", "save failed", "unknown platform", "api key is required",
		"failed", "error", "invalid", "unauthorized", "forbidden", "timeout", "timed out",
		"失败", "错误", "錯誤", "失敗", "エラー", "fehler", "fehlgeschlagen", "오류", "실패",
		"erreur", "échec", "falló",
	} {
		if strings.Contains(lower, needle) {
			return true
		}
	}
	return false
}

// ResetTransientForOnboarding clears wizard drafts, probe status, CLI selection,
// shortcut verification, and practice task checkmarks so Setup starts clean.
func (st *OnboardingUIState) ResetTransientForOnboarding() {
	if st == nil {
		return
	}
	if st.ChooseAICard != nil {
		st.ChooseAICard.Set("chatgpt")
	}
	if st.ChooseAISubview != nil {
		st.ChooseAISubview.Set("")
	}
	resetLang := LangEN
	if st.Lang != nil {
		resetLang = st.Lang.Peek()
	}
	setOnboardingPlatform(st, defaultMultiPlatform(resetLang))
	if st.ShowAllPlatforms != nil {
		st.ShowAllPlatforms.Set(false)
	}
	if st.APIKeyDraft != nil {
		st.APIKeyDraft.Set("")
	}
	if st.SecondaryKeyDraft != nil {
		st.SecondaryKeyDraft.Set("")
	}
	if st.CustomBaseURLDraft != nil {
		st.CustomBaseURLDraft.Set("")
	}
	if st.BailianRegion != nil {
		st.BailianRegion.Set(string(config.QwenRegionCN))
	}
	if st.BailianWorkspaceDraft != nil {
		st.BailianWorkspaceDraft.Set("")
	}
	if st.PrefixHintText != nil {
		st.PrefixHintText.Set("")
	}
	if st.ProbeStatusText != nil {
		st.ProbeStatusText.Set("")
	}
	if st.ProbeStatusError != nil {
		st.ProbeStatusError.Set(false)
	}
	if st.ProbeBusy != nil {
		st.ProbeBusy.Set(false)
	}
	if st.LocalDownloadBusy != nil {
		st.LocalDownloadBusy.Set(false)
	}
	if st.LocalDownloadPct != nil {
		st.LocalDownloadPct.Set(0)
	}
	if st.LocalDownloadStopped != nil {
		st.LocalDownloadStopped.Set(false)
	}
	if st.LocalDownloadedGB != nil {
		st.LocalDownloadedGB.Set(0)
	}
	if st.LocalSpaceInsufficient != nil {
		st.LocalSpaceInsufficient.Set(false)
	}
	if st.LocalShowAltBackends != nil {
		st.LocalShowAltBackends.Set(false)
	}
	defaultLocalBackend := string(config.LocalRuntimeEmbedded)
	if !st.allowEmbeddedLocalBackend() {
		defaultLocalBackend = string(config.LocalRuntimeOllama)
	}
	if st.SelectedLocalBackend != nil {
		st.SelectedLocalBackend.Set(defaultLocalBackend)
	}
	if st.SelectedLocalModel != nil {
		st.SelectedLocalModel.Set(config.DefaultOllamaVisionModel)
	}
	if st.CustomLocalModelDraft != nil {
		st.CustomLocalModelDraft.Set("")
	}
	if st.LocalEndpointDraft != nil {
		st.LocalEndpointDraft.Set("")
	}
	if st.LocalAPIKeyDraft != nil {
		st.LocalAPIKeyDraft.Set("")
	}
	if st.LocalDiscoveredModels != nil {
		st.LocalDiscoveredModels.Set(nil)
	}
	if st.LocalStatusText != nil {
		st.LocalStatusText.Set("")
	}
	if st.LocalStatusError != nil {
		st.LocalStatusError.Set(false)
	}
	st.SetActivatedRoles(nil)
	st.SetCLIAgents(nil)
	if st.CLITier2OptIn != nil {
		st.CLITier2OptIn.Set(false)
	}
	if st.SelectedCLIID != nil {
		st.SelectedCLIID.Set("")
	}
	if st.SelectedCLIModel != nil {
		st.SelectedCLIModel.Set("")
	}
	if st.AppliedCLIModel != nil {
		st.AppliedCLIModel.Set("")
	}
	if st.CustomCLIModelDraft != nil {
		st.CustomCLIModelDraft.Set("")
	}
	if st.CLIProbing != nil {
		st.CLIProbing.Set(false)
	}
	if st.VoiceTryHeard != nil {
		st.VoiceTryHeard.Set(false)
	}
	if st.VoiceTrySilentHint != nil {
		st.VoiceTrySilentHint.Set(false)
	}
	if st.MicDeniedRecovery != nil {
		st.MicDeniedRecovery.Set(false)
	}
	if st.ChatGPTConnected != nil {
		st.ChatGPTConnected.Set(false)
	}
	if st.ChatGPTError != nil {
		st.ChatGPTError.Set(false)
	}
	if st.ServerURLDraft != nil {
		st.ServerURLDraft.Set("")
	}
	if st.ServerAPIKeyDraft != nil {
		st.ServerAPIKeyDraft.Set("")
	}
	if st.ServerConnected != nil {
		st.ServerConnected.Set(false)
	}
	if st.ServerNoAnswer != nil {
		st.ServerNoAnswer.Set(false)
	}
	if st.ServerManualModelMode != nil {
		st.ServerManualModelMode.Set(false)
	}
	if st.ServerManualModelDraft != nil {
		st.ServerManualModelDraft.Set("")
	}
	if st.ServerModels != nil {
		st.ServerModels.Set(nil)
	}
	if st.ServerSelectedModel != nil {
		st.ServerSelectedModel.Set("")
	}
	if st.AccessDragHelperActive != nil {
		st.AccessDragHelperActive.Set(false)
	}
	if st.KeyAmbiguousChoice != nil {
		st.KeyAmbiguousChoice.Set("")
	}
	if st.KeySuggestedModel != nil {
		st.KeySuggestedModel.Set("")
	}
	if st.ShortcutPressed != nil {
		st.ShortcutPressed.Set(false)
	}
	if st.ShortcutVerified != nil {
		st.ShortcutVerified.Set(false)
	}
	if st.PracticeActiveIdx != nil {
		st.PracticeActiveIdx.Set(0)
	}
	if st.CoachTaskCircleDone != nil {
		st.CoachTaskCircleDone.Set(false)
	}
	if st.CoachTaskSkillDone != nil {
		st.CoachTaskSkillDone.Set(false)
	}
	if st.CoachTaskSafetyDone != nil {
		st.CoachTaskSafetyDone.Set(false)
	}
	if st.ProviderDisplayName != nil {
		st.ProviderDisplayName.Set("")
	}
	if st.StatusMessage != nil {
		st.StatusMessage.Set("")
	}
}

func (st *OnboardingUIState) isStoreChannel() bool {
	if st != nil && st.storeModeForTest != nil {
		return *st.storeModeForTest
	}
	return buildflags.IsStoreBuild()
}

func (st *OnboardingUIState) allowEmbeddedLocalBackend() bool {
	return !buildflags.DisableExternalRuntimeDownload && !st.isStoreChannel()
}

func (st *OnboardingUIState) showFinderReveal() bool {
	return st.effectiveOS() == "darwin" || (st != nil && st.showFinderRevealForTest)
}

// OnboardingWindowOptions configures the Opensky v0.9.9 720×596 Setup Wizard window.
// Caller MUST apply win.SetContentProtection(true) immediately after creation.
func OnboardingWindowOptions(state *OnboardingUIState) mygo.WindowOptions {
	if runtime.GOOS == "darwin" {
		return mygo.WindowOptions{
			Title:          copyFor(state.Lang.Get()).OnbTitle,
			Width:          osSetupWidth,
			Height:         osSetupHeight,
			UseContentSize: true,
			Hidden:         true,
			DisableResize:  true,
			TitleBarStyle:  mygo.TitleBarHiddenInset,
			CornerRadius:   int(ActiveRadiusSpec().Window),
			Content:        ui.View(func() { RenderOnboarding(state) }),
		}
	}
	return mygo.WindowOptions{
		Title:          copyFor(state.Lang.Get()).OnbTitle,
		Width:          osSetupWidth,
		Height:         osSetupHeight,
		UseContentSize: true,
		Hidden:         true,
		DisableResize:  true,
		TitleBarStyle:  mygo.TitleBarHidden,
		CornerRadius:   int(ActiveRadiusSpec().Window),
		Content:        ui.View(func() { RenderOnboarding(state) }),
	}
}

// onboardingStageIndex maps all 8 Opensky onboarding steps monotonically (0..7).
func onboardingStageIndex(step control.OnboardingStep) int {
	switch step {
	case control.OnboardingStepWelcome:
		return 0
	case control.OnboardingStepMic:
		return 1
	case control.OnboardingStepVoiceTry:
		return 2
	case control.OnboardingStepProviderSetup:
		return 3
	case control.OnboardingStepPermissions:
		return 4
	case control.OnboardingStepShortcut:
		return 5
	case control.OnboardingStepPractice:
		return 6
	case control.OnboardingStepComplete:
		return 7
	default:
		return 0
	}
}

type welcomePreviewItem struct {
	Prompt string
	Phase  string
	Result string
}

func welcomePreviewItems(lang Language) [3]welcomePreviewItem {
	oc := openskyCopyFor(lang, runtime.GOOS)
	return [3]welcomePreviewItem{
		{Prompt: oc.Task1, Phase: oc.VoiceRow4Sub, Result: oc.VoiceHeardBar},
		{Prompt: oc.Task2, Phase: oc.VoiceRow1Sub, Result: oc.PracticeDone},
		{Prompt: oc.Task3, Phase: oc.VoiceRow3Sub, Result: oc.VoiceHeardBar},
	}
}

func platformDisplayLabel(id config.PlatformID, lang Language) string {
	switch id {
	case config.PlatformVercel:
		return "Vercel"
	case config.PlatformTrustedRouter:
		return "TrustedRouter"
	default:
		return v070PlatformLabel(id, lang)
	}
}

func defaultOnboardingCLICatalog() []OnboardingCLIAgent {
	return []OnboardingCLIAgent{
		{ID: "codex", DisplayName: "Codex", Tier: 1},
		{ID: "opencode", DisplayName: "OpenCode", Tier: 1},
		{ID: "claude", DisplayName: "Claude Code", Tier: 1},
		{ID: "pi", DisplayName: "Pi", Tier: 1},
		{ID: "agy", DisplayName: "Antigravity agy", Tier: 2},
		{ID: "kimi", DisplayName: "Kimi Code", Tier: 2},
		{ID: "cursor", DisplayName: "Cursor", Tier: 2},
		{ID: "copilot", DisplayName: "Copilot", Tier: 2},
		{ID: "gemini", DisplayName: "Gemini", Tier: 2},
		{ID: "qoder", DisplayName: "Qoder", Tier: 2},
		{ID: "codebuddy", DisplayName: "CodeBuddy", Tier: 2},
		{ID: "qwen-code", DisplayName: "Qwen Code", Tier: 2},
	}
}

func mergeOnboardingCLIAgents(discovered []OnboardingCLIAgent) []OnboardingCLIAgent {
	if len(discovered) == 0 {
		return defaultOnboardingCLICatalog()
	}
	byID := make(map[string]OnboardingCLIAgent, len(discovered))
	for _, a := range discovered {
		byID[strings.ToLower(strings.TrimSpace(a.ID))] = a
	}
	base := defaultOnboardingCLICatalog()
	for i := range base {
		if got, ok := byID[strings.ToLower(base[i].ID)]; ok {
			if strings.TrimSpace(got.DisplayName) != "" {
				base[i].DisplayName = got.DisplayName
			}
			base[i].Installed = got.Installed
			base[i].Version = got.Version
			base[i].SupportsVision = got.SupportsVision
			base[i].ReadOnlyVerified = got.ReadOnlyVerified
			base[i].AuthHint = got.AuthHint
			if got.Tier == 1 || got.Tier == 2 {
				base[i].Tier = got.Tier
			}
			delete(byID, strings.ToLower(base[i].ID))
		}
	}
	for _, extra := range discovered {
		if _, remaining := byID[strings.ToLower(strings.TrimSpace(extra.ID))]; remaining {
			base = append(base, extra)
		}
	}
	return base
}

func chooseAICtaLabel(lang Language, activeCard string, isStore bool) string {
	v := v070For(lang)
	switch activeCard {
	case "local":
		return v.OnbCTALocal
	case "apikey":
		return v.OnbCTAAPIKey
	case "store_cloud":
		return v.OnbCTAStoreCloud
	case "cli":
		if isStore {
			return v.OnbCTAStoreCloud
		}
		return v.OnbCTACLI
	default:
		return v.OnbCTAMultiPlatform
	}
}

func platformShortcutKeycaps() []string {
	return []string{openskyTermsForOS(runtime.GOOS).ShortcutShort}
}

func onboardingShortcutKeycaps(state *OnboardingUIState) []string {
	if state != nil && state.ShortcutLabel != nil {
		if label := strings.TrimSpace(state.ShortcutLabel.Get()); label != "" {
			return []string{label}
		}
	}
	return platformShortcutKeycaps()
}

// resolveSetupKeyDetection inspects raw API key material purely locally (zero network I/O)
// and returns the detected vendor, model choices, and privacy notice.
type keyModelOption struct {
	ID        string
	Title     string
	Sub       string
	Suggested bool
}

func setupKeyModelOptions(provider config.PlatformID, oc openskySetupCopy) []keyModelOption {
	switch provider {
	case config.PlatformGemini:
		return []keyModelOption{
			{ID: "gemini-4-live", Title: "Gemini 4 Live", Sub: oc.KeyModelLiveSub, Suggested: true},
			{ID: "gemini-3.8-live", Title: "Gemini 3.8 Live", Sub: oc.KeyModelLiveSub},
			{ID: "gemini-4-neon", Title: "Gemini 4 Neon", Sub: oc.KeyModelLocalSub},
		}
	case config.PlatformOpenRouter:
		return []keyModelOption{
			{ID: "gpt-6.1-terra", Title: "GPT-6.1 Terra", Sub: oc.KeyModelLocalSub, Suggested: true},
			{ID: "gemini-3.8-live", Title: "Gemini 3.8 Live", Sub: oc.KeyModelLiveSub},
		}
	case config.PlatformOpenAI:
		return []keyModelOption{
			{ID: "gpt-6.1-terra", Title: "GPT-6.1 Terra", Sub: oc.KeyModelLocalSub, Suggested: true},
			{ID: "gpt-realtime-2.1", Title: "GPT Realtime 2.1", Sub: oc.KeyModelLiveSub},
		}
	case config.PlatformVercel:
		return []keyModelOption{
			{ID: "gpt-6.1-terra", Title: "GPT-6.1 Terra", Sub: oc.KeyModelLocalSub, Suggested: true},
		}
	case config.PlatformDeepSeek:
		return []keyModelOption{
			{ID: "deepseek-flash", Title: "DeepSeek Flash", Sub: oc.KeyModelLocalSub, Suggested: true},
		}
	case config.PlatformTrustedRouter:
		return []keyModelOption{
			{ID: "claude-haiku-5.5", Title: "Claude Haiku 5.5", Sub: oc.KeyModelLocalSub, Suggested: true},
		}
	case config.PlatformBailian:
		return []keyModelOption{
			{ID: config.DefaultQwenModel, Title: config.DefaultQwenModel, Sub: oc.KeyModelLiveSub, Suggested: true},
			{ID: "qwen3.5-omni-flash-realtime", Title: "qwen3.5-omni-flash-realtime", Sub: oc.KeyModelLiveSub},
		}
	case config.PlatformDoubao:
		return []keyModelOption{
			{ID: config.DefaultDoubaoModel, Title: config.DefaultDoubaoModel, Sub: oc.KeyModelLiveSub, Suggested: true},
		}
	default:
		if spec, ok := config.LookupPlatform(provider); ok {
			_, presets := config.PlatformPrimaryModelPresets(provider)
			if len(presets) > 0 {
				opts := make([]keyModelOption, 0, min(len(presets), 3))
				for i, p := range presets {
					if i >= 3 {
						break
					}
					opts = append(opts, keyModelOption{
						ID:        p,
						Title:     p,
						Sub:       oc.KeyModelLocalSub,
						Suggested: i == 0,
					})
				}
				return opts
			}
			return []keyModelOption{{ID: spec.DefaultBaseURL, Title: platformDisplayLabel(provider, LangEN), Suggested: true}}
		}
		return nil
	}
}

func keyProviderLabel(id config.PlatformID, lang Language) string {
	switch id {
	case config.PlatformGemini:
		return "Google"
	case config.PlatformOpenAI:
		return "OpenAI"
	case config.PlatformOpenRouter:
		return "OpenRouter"
	case config.PlatformVercel:
		return "Vercel"
	case config.PlatformDeepSeek:
		return "DeepSeek"
	case config.PlatformTrustedRouter:
		return "TrustedRouter"
	case config.PlatformBailian:
		return openskyCopyFor(lang, runtime.GOOS).BrandBailian
	case config.PlatformDoubao:
		return openskyCopyFor(lang, runtime.GOOS).BrandDoubao
	case config.PlatformBigModel:
		return openskyCopyFor(lang, runtime.GOOS).BrandZhipu
	case config.PlatformSiliconFlow:
		return "SiliconFlow"
	case config.PlatformOpenCodeGo:
		return "OpenCode Go"
	default:
		return platformDisplayLabel(id, lang)
	}
}

// resolveProviderSummaryName computes the concise AI chip label for the Ready step.
func resolveProviderSummaryName(state *OnboardingUIState, lang Language) (label string, connected bool) {
	if state == nil {
		return "", false
	}
	if state.ProviderSkippedFlag != nil && state.ProviderSkippedFlag.Get() && !state.ProviderReady.Get() {
		return "", false
	}
	if state.ProviderDisplayName != nil {
		if n := strings.TrimSpace(state.ProviderDisplayName.Get()); n != "" {
			return n, true
		}
	}
	if state.ChatGPTConnected != nil && state.ChatGPTConnected.Get() {
		return "ChatGPT", true
	}
	if state.ServerConnected != nil && state.ServerConnected.Get() {
		return "Local server", true
	}
	if state.LocalDownloadBusy != nil && state.LocalDownloadBusy.Get() {
		return "Qwen3-VL 2B", true
	}
	if state.ProviderReady != nil && state.ProviderReady.Get() {
		return keyProviderLabel(state.SelectedPlatform.Get(), lang), true
	}
	return "", false
}

// RenderOnboarding renders the 1:1 Opensky v0.9.9 720×596 Night-Blue Setup Wizard
// with procedural GPU sky climb, 17-tick altimeter rail, and all 8 steps + subviews.
func RenderOnboarding(state *OnboardingUIState) {
	ctx := ui.Current()
	applyGlacierTheme(ctx, ThemeDark, false)
	if state.OnContext != nil {
		state.OnContext(ctx)
	}
	bindReduceMotion(ctx, state.ReduceMotion)

	if state.sky == nil {
		state.sky = newSkyAltimeterState(control.StepAltitude(state.Step.Peek()))
	} else if ctx != nil {
		// Defer sky sync via ctx.Post so RenderOnboarding never mutates Signals during build pass.
		target := control.StepAltitude(state.Step.Peek())
		if math.Abs(state.sky.altSig.Peek()-target) >= 1e-4 {
			ctx.Post(func() {
				if state.sky != nil {
					rm := state.ReduceMotion != nil && state.ReduceMotion.Peek()
					state.sky.syncAltitude(ctx, control.StepAltitude(state.Step.Peek()), rm)
				}
			})
		}
	}

	// Sync procedural sky altitude whenever Step or ReduceMotion changes.
	ui.Watch(func() float64 {
		return control.StepAltitude(state.Step.Get())
	}, func(target, _ float64) {
		rm := state.ReduceMotion != nil && state.ReduceMotion.Peek()
		state.sky.syncAltitude(ctx, target, rm)
	})
	ui.Watch(func() bool {
		return state.ReduceMotion != nil && state.ReduceMotion.Get()
	}, func(rm, _ bool) {
		if rm {
			state.sky.syncAltitude(ctx, control.StepAltitude(state.Step.Peek()), true)
		}
	})

	// Welcome Bar preview cycling timer (pauses cleanly under ReduceMotion or away from Welcome).
	var previewCancel func()
	stopPreview := func() {
		if previewCancel != nil {
			previewCancel()
			previewCancel = nil
		}
	}
	schedulePreview := func() {
		stopPreview()
		if ctx == nil || state.Step.Peek() != control.OnboardingStepWelcome {
			return
		}
		if state.ReduceMotion != nil && state.ReduceMotion.Peek() {
			return
		}
		previewCancel = ctx.After(3200*time.Millisecond, func() {
			previewCancel = nil
			if state.Step.Peek() != control.OnboardingStepWelcome {
				return
			}
			if state.ReduceMotion != nil && state.ReduceMotion.Peek() {
				return
			}
			state.previewCycleIdx.Set((state.previewCycleIdx.Peek() + 1) % 3)
		})
	}
	ui.Watch(func() int {
		if state.Step.Get() != control.OnboardingStepWelcome {
			return -1
		}
		if state.ReduceMotion != nil && state.ReduceMotion.Get() {
			return -2
		}
		return state.previewCycleIdx.Get()
	}, func(next, _ int) {
		if next >= 0 {
			schedulePreview()
		} else {
			stopPreview()
		}
	})

	// Voice-try 8-second silence hint timer.
	var silenceCancel func()
	stopSilence := func() {
		if silenceCancel != nil {
			silenceCancel()
			silenceCancel = nil
		}
	}
	ui.Watch(func() string {
		if state.Step.Get() != control.OnboardingStepVoiceTry {
			return "off"
		}
		if state.VoiceTryHeard != nil && state.VoiceTryHeard.Get() {
			return "heard"
		}
		return "wait"
	}, func(mode, _ string) {
		stopSilence()
		if mode != "wait" || ctx == nil {
			return
		}
		silenceCancel = ctx.After(8*time.Second, func() {
			silenceCancel = nil
			if state.Step.Peek() == control.OnboardingStepVoiceTry && (state.VoiceTryHeard == nil || !state.VoiceTryHeard.Peek()) {
				if state.VoiceTrySilentHint != nil {
					state.VoiceTrySilentHint.Set(true)
				}
			}
		})
	})

	// Mic concentric ripple timer (2.2s period, disabled under ReduceMotion).
	var micPulseCancel func()
	stopMicPulse := func() {
		if micPulseCancel != nil {
			micPulseCancel()
			micPulseCancel = nil
		}
	}
	scheduleMicPulse := func() {
		stopMicPulse()
		if ctx == nil || state.Step.Peek() != control.OnboardingStepMic {
			return
		}
		if state.ReduceMotion != nil && state.ReduceMotion.Peek() {
			return
		}
		if state.MicDeniedRecovery != nil && state.MicDeniedRecovery.Peek() {
			return
		}
		micPulseCancel = ctx.After(2200*time.Millisecond, func() {
			micPulseCancel = nil
			if state.Step.Peek() != control.OnboardingStepMic {
				return
			}
			if state.ReduceMotion != nil && state.ReduceMotion.Peek() {
				return
			}
			state.micPulsePhase.Set((state.micPulsePhase.Peek() + 1) % 2)
		})
	}
	ui.Watch(func() int {
		if state.Step.Get() != control.OnboardingStepMic {
			return -1
		}
		if state.ReduceMotion != nil && state.ReduceMotion.Get() {
			return -2
		}
		if state.MicDeniedRecovery != nil && state.MicDeniedRecovery.Get() {
			return -3
		}
		return state.micPulsePhase.Get()
	}, func(next, _ int) {
		if next >= 0 {
			scheduleMicPulse()
		} else {
			stopMicPulse()
		}
	})

	ui.OnCleanup(func() {
		stopPreview()
		stopSilence()
		stopMicPulse()
		if state.sky != nil {
			state.sky.stopTimer()
		}
	})
	if state.Step.Peek() == control.OnboardingStepWelcome && (state.ReduceMotion == nil || !state.ReduceMotion.Peek()) {
		schedulePreview()
	}

	rtFn := func() bool {
		return state.ReduceTransparency != nil && state.ReduceTransparency.Get()
	}

	// Root full-bleed window container (720×596) with procedural sky canvas & foreground steps.
	ui.Box().Style(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Position(s.Relative),
		s.Overflow(s.Clip),
		s.Background(osSurfaceBottomOpaque),
	).Children(func() {
		renderOpenskySkyBackdrop(state)

		// Foreground step content (absolute overlay filling 720×596).
		// On darwin, TitleBarHiddenInset already provides native macOS traffic lights at (18, 16).
		ui.Box().Style(
			s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0),
		).Children(func() {
			ui.DynamicOn(func() control.OnboardingStep {
				step := state.Step.Get()
				if step == control.OnboardingStepPermissions && state.effectiveOS() == "windows" {
					return control.OnboardingStepShortcut
				}
				return step
			}, func(step control.OnboardingStep) {
				// Step 7 (Practice) uses full-width bottom-docked coach layout matching practice-1.jpg.
				if step == control.OnboardingStepPractice {
					ui.Dynamic(func() {
						renderEmbeddedPracticeStep(state, state.Lang.Get(), state.effectiveOS(), RadiusSpecForOS(state.effectiveOS()), rtFn())
					})
					return
				}

				ui.Column().Style(
					s.Width(s.Fill),
					s.Height(s.Fill),
					s.Position(s.Relative),
					motionPageEnter,
				).Children(func() {
					ui.Dynamic(func() {
						lang := state.Lang.Get()
						osName := state.effectiveOS()
						rad := RadiusSpecForOS(osName)
						oc := openskyCopyFor(lang, osName)
						rt := rtFn()

						switch step {
						case control.OnboardingStepWelcome:
							renderOpenskyWelcomeStep(state, oc, rad, rt)
						case control.OnboardingStepMic:
							renderOpenskyMicStep(state, oc, rad, rt)
						case control.OnboardingStepVoiceTry:
							renderOpenskyVoiceTryStep(state, oc, rad, rt)
						case control.OnboardingStepProviderSetup:
							renderOpenskyProviderStep(state, lang, osName, oc, rad, rt)
						case control.OnboardingStepPermissions:
							renderOpenskyPermissionsStep(state, lang, osName, oc, rad, rt)
						case control.OnboardingStepShortcut:
							renderOpenskyShortcutStep(state, osName, oc, rad, rt)
						default: // OnboardingStepComplete
							renderOpenskyReadyStep(state, lang, osName, oc, rad, rt)
						}
					})
				})
			})
		})
	})
}

func renderOpenskyBackButton(oc openskySetupCopy, onClick func()) {
	ui.Row().Style(styleOpenskyBackCircle).Label(oc.Back).OnClick(func() {
		if onClick != nil {
			onClick()
		}
	}).Children(func() {
		ui.Icon(iconOSBack).Style(s.Width(17), s.Height(17), s.TextColor(osText))
	})
}

func renderOpenskyPrimaryButton(label string, rad RadiusSpec, enabled bool, onClick func()) {
	if !enabled {
		ui.Row().Style(styleOpenskyDisabledBtn, s.Radius(rad.Pill)).Label(label).Children(func() {
			ui.Text(label).Style(s.FontSize(osTypeBody), s.FontWeight(s.Semibold), s.TextColor(osText3), s.NoWrap(true))
		})
		return
	}
	ui.Row().Style(styleOpenskyPrimaryBtn, s.Radius(rad.Pill)).Label(label).OnClick(func() {
		if onClick != nil {
			onClick()
		}
	}).Children(func() {
		ui.Text(label).Style(s.FontSize(osTypeBody), s.FontWeight(s.Semibold), s.TextColor(osOnLight), s.NoWrap(true))
	})
}

func renderOpenskyQuietButton(label string, onClick func()) {
	ui.Row().Style(styleOpenskyQuietLink).Label(label).OnClick(func() {
		if onClick != nil {
			onClick()
		}
	}).Children(func() {
		ui.Text(label).Style(s.FontSize(osTypeBody), s.FontWeight(s.Medium), s.TextColor(osText2), s.NoWrap(true))
	})
}

// -----------------------------------------------------------------------------
// Step 1: Welcome (welcome.jpg / win-welcome.jpg, altitude = 0.00)
// -----------------------------------------------------------------------------
func renderOpenskyWelcomeStep(state *OnboardingUIState, oc openskySetupCopy, rad RadiusSpec, rt bool) {
	items := [3]string{oc.Task1, oc.Task2, oc.Task3}
	idx := 0
	if state.ReduceMotion == nil || !state.ReduceMotion.Get() {
		idx = state.previewCycleIdx.Get() % 3
		if idx < 0 {
			idx = 0
		}
	}

	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Padding(s.Pad(38, 36, 28, osSetupContentIndent)),
		s.Justify(s.End),
	).Children(func() {
		// Floating Night-Blue Bar preview centered vertically in the mountain sky.
		ui.Row().Style(s.Width(s.Fill), s.Grow(1), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Row().Style(
				openskyCardStyle(rt),
				s.Width(392), s.Height(52),
				s.Padding(s.Pad(0, 8, 0, 10)), s.Gap(12),
				s.Align(s.Center), s.Radius(rad.Bar),
			).Label("Preview bar").Children(func() {
				renderOpenskyAppIcon(32, 9)
				ui.Text(items[idx]).Style(
					s.FontSize(osTypeBody), s.FontWeight(s.Medium), s.TextColor(osText),
					s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"),
				)
				ui.Box().Style(
					s.Width(24), s.Height(24), s.Radius(12), s.NoShrink(true),
					s.BorderWidth(2), s.BorderColor(osRGBA(0xff, 0xff, 0xff, 0x38)),
				).AccessHidden(true).Children(func() {
					ui.Icon(iconOnbSpinnerDot).Style(s.Width(22), s.Height(22), s.TextColor(osRGBA(0xd3, 0xe3, 0xfa, 0xaa)))
				})
				ui.Box().Style(
					s.Width(34), s.Height(34), s.Radius(17), s.NoShrink(true),
					s.Align(s.Center), s.Justify(s.Center), s.Background(osPrimary),
				).AccessHidden(true).Children(func() {
					ui.Box().Style(s.Width(8), s.Height(8), s.Radius(2), s.Background(osOnLight))
				})
			})
		})

		// Bottom-left 36px headline + lead sentence, bottom-right single white pill.
		ui.Row().Style(s.Width(s.Fill), s.Align(s.End), s.Gap(24)).Children(func() {
			ui.Column().Style(s.Gap(12), s.Grow(1), s.MinWidth(0)).Children(func() {
				ui.Text(oc.WelcomeTitle).Style(
					s.FontSize(osTypeDisplay), s.FontWeight(700), s.LineHeight(1.06),
					s.TextColor(osText), s.LetterSpacing(-0.9),
				)
				ui.Text(oc.WelcomeBody).Style(
					s.FontSize(osTypeLead), s.LineHeight(1.42), s.TextColor(osText2), s.MaxWidth(400),
				)
			})
			renderOpenskyPrimaryButton(oc.WelcomeCTA, rad, true, func() {
				if state.OnStart != nil {
					state.OnStart()
				}
				if state.Step.Peek() == control.OnboardingStepWelcome {
					state.Step.Set(control.OnboardingStepMic)
				}
			})
		})
	})
}

// -----------------------------------------------------------------------------
// Step 2: Mic / off-mic / linux-voice (mic.jpg, altitude = 0.14)
// -----------------------------------------------------------------------------
func renderOpenskyMicStep(state *OnboardingUIState, oc openskySetupCopy, rad RadiusSpec, rt bool) {
	_ = rt
	isLinux := state.effectiveOS() == "linux"
	whisperReady := state.LinuxWhisperReady == nil || state.LinuxWhisperReady.Get()
	deniedRec := state.MicDeniedRecovery != nil && state.MicDeniedRecovery.Get()
	pulseOn := (state.ReduceMotion == nil || !state.ReduceMotion.Get()) && !deniedRec && state.micPulsePhase.Get() == 1

	title := oc.MicTitle
	body := oc.MicBody
	primaryLbl := oc.MicTurnOn
	skipLbl := oc.MicSkip
	if deniedRec {
		title = oc.MicOffTitle
		body = oc.MicOffBody
		primaryLbl = oc.MicOffOpenBtn
	} else if isLinux && !whisperReady {
		title = oc.LinuxVoiceTitle
		body = oc.LinuxVoiceBody
		skipLbl = oc.LinuxTypeInstead
	}

	turnOn := func() {
		if state.OnOpenMicSetting != nil {
			state.OnOpenMicSetting()
		}
		if deniedRec {
			return
		}
		if state.OnAdvanceMic != nil {
			state.OnAdvanceMic(false)
		}
		state.Step.Set(control.OnboardingStepVoiceTry)
	}
	skipVoice := func() {
		if state.TextOnlyMode != nil {
			state.TextOnlyMode.Set(true)
		}
		if state.OnAdvanceMic != nil {
			state.OnAdvanceMic(true)
		}
		state.Step.Set(control.OnboardingStepProviderSetup)
	}

	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Padding(s.Pad(38, 36, 26, osSetupContentIndent)),
		s.Justify(s.End),
	).Children(func() {
		// Centered 112px circular sky->indigo gradient mic button with concentric ripple ring.
		ui.Row().Style(s.Width(s.Fill), s.Grow(1), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ringSize := float32(138)
			ringAlpha := uint8(0x28)
			if pulseOn {
				ringSize = 158
				ringAlpha = 0x10
			}
			ui.Box().Style(
				s.Width(164), s.Height(164),
				s.Align(s.Center), s.Justify(s.Center),
			).Children(func() {
				if !deniedRec {
					ui.Box().Style(
						s.Position(s.Absolute),
						s.Width(ringSize), s.Height(ringSize), s.Radius(999),
						s.BorderWidth(1.5), s.BorderColor(osRGBA(0x66, 0xd7, 0xff, ringAlpha)),
						motionState,
					).AccessHidden(true)
				}
				micStyle := s.Of(
					s.Width(112), s.Height(112), s.Radius(56),
					s.Align(s.Center), s.Justify(s.Center),
					ui.GradientFill(gradOpenskyMic),
					s.Shadow(shadowOpenskyPrimary),
					s.Cursor(s.CursorPointer),
					motionState,
					s.Hover(ui.GradientFill(gradOpenskyMicHover)),
					s.Pressed(s.Scale(0.95)),
				)
				micIcon := iconOSMic
				if deniedRec {
					micStyle = s.Of(
						s.Width(112), s.Height(112), s.Radius(56),
						s.Align(s.Center), s.Justify(s.Center),
						s.Background(osOff),
						s.BorderWidth(1), s.BorderColor(osLine),
						s.Cursor(s.CursorPointer),
					)
					micIcon = iconOSMicOff
				}
				ui.Box().Style(micStyle).Label(primaryLbl).OnClick(turnOn).Children(func() {
					ui.Icon(micIcon).Style(s.Width(42), s.Height(42), s.TextColor(osText))
				})
			})
		})

		ui.Column().Style(s.Gap(20), s.Width(s.Fill)).Children(func() {
			ui.Column().Style(s.Gap(10), s.Align(s.Start)).Children(func() {
				ui.Text(title).Style(
					s.FontSize(osTypeDisplay), s.FontWeight(700), s.LineHeight(1.08),
					s.TextColor(osText), s.LetterSpacing(-0.8),
				)
				ui.Text(body).Style(
					s.FontSize(osTypeLead), s.LineHeight(1.42), s.TextColor(osText2), s.MaxWidth(500),
				)
			})
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(18)).Children(func() {
				renderOpenskyBackButton(oc, func() {
					if state.OnBack != nil {
						state.OnBack()
					}
					if state.Step.Peek() == control.OnboardingStepMic {
						state.Step.Set(control.OnboardingStepWelcome)
					}
				})
				ui.Spacer()
				renderOpenskyQuietButton(skipLbl, skipVoice)
				renderOpenskyPrimaryButton(primaryLbl, rad, true, turnOn)
			})
		})
	})
}

// -----------------------------------------------------------------------------
// Step 3: Voice Try -> Voice Heard (voice-try.jpg / voice-heard.jpg, altitude = 0.28)
// -----------------------------------------------------------------------------
func renderVoiceIllust(kind int) {
	switch kind {
	case 0: // Dark/light split card
		ui.Row().Style(s.Width(104), s.Height(64), s.Radius(12), s.Overflow(s.Clip), s.NoShrink(true)).AccessHidden(true).Children(func() {
			ui.Column().Style(s.Width(52), s.Height(64), s.Background(osRGBA(0x98, 0xc9, 0xfb, 0xff)), s.Align(s.End), s.Justify(s.Center)).Children(func() {
				ui.Column().Style(s.Width(34), s.Height(36), s.Radius(6), s.Background(osPrimary), s.Padding(s.Pad(10, 7)), s.Gap(5)).Children(func() {
					ui.Box().Style(s.Width(16), s.Height(3), s.Radius(2), s.Background(osRGBA(0xc2, 0xd4, 0xeb, 0xff)))
					ui.Box().Style(s.Width(11), s.Height(3), s.Radius(2), s.Background(osRGBA(0xc2, 0xd4, 0xeb, 0xff)))
				})
			})
			ui.Column().Style(s.Width(52), s.Height(64), s.Background(osRGBA(0x0c, 0x1a, 0x35, 0xff)), s.Align(s.Start), s.Justify(s.Center)).Children(func() {
				ui.Column().Style(s.Width(34), s.Height(36), s.Radius(6), s.Background(osRGBA(0x1f, 0x33, 0x57, 0xff)), s.Padding(s.Pad(10, 7)), s.Gap(5)).Children(func() {
					ui.Box().Style(s.Width(16), s.Height(3), s.Radius(2), s.Background(osRGBA(0x4a, 0x62, 0x8a, 0xff)))
					ui.Box().Style(s.Width(11), s.Height(3), s.Radius(2), s.Background(osRGBA(0x4a, 0x62, 0x8a, 0xff)))
				})
			})
		})
	case 1: // Captions ring highlight
		ui.Row().Style(
			s.Width(104), s.Height(64), s.Radius(12), s.Background(osRGBA(0xe6, 0xef, 0xfb, 0xff)),
			s.Padding(s.Pad(0, 12)), s.Gap(8), s.Align(s.Center), s.NoShrink(true),
		).AccessHidden(true).Children(func() {
			ui.Column().Style(s.Gap(6), s.Grow(1)).Children(func() {
				ui.Box().Style(s.Width(36), s.Height(4), s.Radius(2), s.Background(osRGBA(0xc2, 0xd4, 0xeb, 0xff)))
				ui.Box().Style(s.Width(42), s.Height(4), s.Radius(2), s.Background(osRGBA(0xc2, 0xd4, 0xeb, 0xff)))
				ui.Box().Style(s.Width(28), s.Height(4), s.Radius(2), s.Background(osRGBA(0xc2, 0xd4, 0xeb, 0xff)))
			})
			ui.Box().Style(
				s.Width(28), s.Height(20), s.Radius(10),
				s.BorderWidth(2.5), s.BorderColor(osSky),
				s.Align(s.Center), s.Justify(s.Center),
			).Children(func() {
				ui.Box().Style(s.Width(12), s.Height(8), s.Radius(4), s.Background(osRGBA(0x93, 0xb8, 0xe8, 0xff)))
			})
		})
	case 2: // Budget bar chart
		ui.Row().Style(
			s.Width(104), s.Height(64), s.Radius(12), s.Background(osRGBA(0xe8, 0xf0, 0xfb, 0xff)),
			s.Padding(s.Pad(10, 16)), s.Gap(5), s.Align(s.End), s.Justify(s.Center), s.NoShrink(true),
		).AccessHidden(true).Children(func() {
			heights := [5]float32{14, 22, 18, 28, 40}
			for i, bh := range heights {
				col := osRGBA(0xa4, 0xc4, 0xf2, 0xff)
				if i == 4 {
					col = osAccent
				}
				ui.Box().Style(s.Width(9), s.Height(bh), s.Radius(3), s.Background(col))
			}
		})
	case 3: // Folder screenshots
		ui.Row().Style(
			s.Width(104), s.Height(64), s.Radius(12), s.Background(osAccent),
			s.Align(s.Center), s.Justify(s.Center), s.Gap(6), s.NoShrink(true),
		).AccessHidden(true).Children(func() {
			ui.Box().Style(s.Width(38), s.Height(26), s.Radius(4), s.Background(osRGBA(0x8e, 0xc5, 0xff, 0xff)), s.BorderWidth(1.5), s.BorderColor(osPrimary))
			ui.Box().Style(s.Width(28), s.Height(24), s.Radius(4), s.Background(osRGBA(0xa8, 0xd4, 0xff, 0xff)))
		})
	case 4: // PDF form transfer
		ui.Row().Style(
			s.Width(104), s.Height(64), s.Radius(12), s.Background(osRGBA(0xe6, 0xef, 0xfb, 0xff)),
			s.Align(s.Center), s.Justify(s.Center), s.Gap(6), s.NoShrink(true),
		).AccessHidden(true).Children(func() {
			ui.Column().Style(s.Width(32), s.Height(40), s.Radius(4), s.Background(osPrimary), s.Padding(s.Pad(8, 5)), s.Gap(4)).Children(func() {
				ui.Box().Style(s.Width(18), s.Height(3), s.Radius(2), s.Background(osSky))
				ui.Box().Style(s.Width(20), s.Height(3), s.Radius(2), s.Background(osRGBA(0xc2, 0xd4, 0xeb, 0xff)))
			})
			ui.Column().Style(s.Width(32), s.Height(40), s.Radius(4), s.Background(osPrimary), s.Padding(s.Pad(7, 5)), s.Gap(4)).Children(func() {
				for j := 0; j < 3; j++ {
					ui.Box().Style(s.Width(20), s.Height(6), s.Radius(2), s.BorderWidth(1), s.BorderColor(osRGBA(0x8b, 0xb5, 0xe8, 0xff)))
				}
			})
		})
	default: // Error dialog explain
		ui.Row().Style(
			s.Width(104), s.Height(64), s.Radius(12), s.Background(osRGBA(0xd6, 0xe2, 0xf2, 0xff)),
			s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
		).AccessHidden(true).Children(func() {
			ui.Row().Style(s.Width(66), s.Height(38), s.Radius(6), s.Background(osPrimary), s.Padding(s.Pad(6, 8)), s.Gap(6), s.Align(s.Center)).Children(func() {
				ui.Box().Style(s.Width(9), s.Height(9), s.Radius(5), s.Background(osRGBA(0xf2, 0x62, 0x57, 0xff)))
				ui.Column().Style(s.Gap(4), s.Grow(1)).Children(func() {
					ui.Box().Style(s.Width(26), s.Height(3), s.Radius(2), s.Background(osRGBA(0x9b, 0xb0, 0xcb, 0xff)))
					ui.Box().Style(s.Width(18), s.Height(6), s.Radius(2), s.Background(osAccent))
				})
			})
		})
	}
}

func renderOpenskyVoiceTryStep(state *OnboardingUIState, oc openskySetupCopy, rad RadiusSpec, rt bool) {
	heard := state.VoiceTryHeard != nil && state.VoiceTryHeard.Get()
	silent := state.VoiceTrySilentHint != nil && state.VoiceTrySilentHint.Get()

	type rowData struct {
		title, sub string
		kind       int
	}
	rows := [3]rowData{
		{oc.VoiceRow1Title, oc.VoiceRow1Sub, 0},
		{oc.VoiceRow2Title, oc.VoiceRow2Sub, 1},
		{oc.VoiceRow3Title, oc.VoiceRow3Sub, 2},
	}
	if heard {
		rows = [3]rowData{
			{oc.VoiceRow4Title, oc.VoiceRow4Sub, 3},
			{oc.VoiceRow5Title, oc.VoiceRow5Sub, 4},
			{oc.VoiceRow6Title, oc.VoiceRow6Sub, 5},
		}
	}

	title := oc.VoiceTryTitle
	body := oc.VoiceTryBody
	if heard {
		title = oc.VoiceHeardTitle
		body = oc.VoiceHeardBody
	} else if silent {
		body = oc.VoiceTrySilent
	}

	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Padding(s.Pad(14, 42, 24, osSetupContentIndent)),
		s.Gap(14),
		s.Align(s.Center),
	).Children(func() {
		// Top mini live Bar preview (listening wave -> green check "Scrolled down").
		ui.Row().Style(
			openskyCardStyle(rt),
			s.Width(232), s.Height(40), s.Padding(s.Pad(0, 6)), s.Gap(9),
			s.Align(s.Center), s.Radius(rad.Bar), s.NoShrink(true),
		).Label("Voice bar preview").Children(func() {
			renderOpenskyAppIcon(28, 8)
			if heard {
				ui.Text(oc.VoiceHeardBar).Style(s.FontSize(osTypeLabel), s.FontWeight(s.Semibold), s.TextColor(osText), s.Grow(1), s.SingleLine(true))
				ui.Box().Style(s.Width(24), s.Height(24), s.Radius(12), s.Align(s.Center), s.Justify(s.Center), s.Background(osOK)).Children(func() {
					ui.Icon(iconOSCheck).Style(s.Width(14), s.Height(14), s.TextColor(osOnLight))
				})
			} else {
				ui.Box().Style(s.Grow(1), s.Height(24)).Draw(func(p *ui.Painter, r ui.Rect) {
					paintOpenskyVoiceWave(p, r, 0.36, 0.15)
				})
				ui.Box().Style(s.Width(28), s.Height(28), s.Radius(14), s.Align(s.Center), s.Justify(s.Center), s.Background(osPrimary)).Children(func() {
					ui.Box().Style(s.Width(8), s.Height(8), s.Radius(2), s.Background(osOnLight))
				})
			}
		})

		// Daylight-white scrollable card ("Things you can say"). Clicking triggers Scroll down preview.
		ui.Column().Style(
			s.Width(s.Fill),
			s.Background(osPrimary),
			s.Radius(rad.Card),
			s.Shadow(shadowOpenskySurface),
			s.Cursor(s.CursorPointer),
			s.Overflow(s.Clip),
		).Label(oc.VoiceTryCardTitle).OnClick(func() {
			if state.VoiceTryHeard != nil && !state.VoiceTryHeard.Peek() {
				state.VoiceTryHeard.Set(true)
			}
		}).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Padding(s.Pad(14, 20)), s.BorderWidth(0, 0, 1, 0), s.BorderColor(osRGBA(0x0a, 0x23, 0x50, 0x12))).Children(func() {
				ui.Text(oc.VoiceTryCardTitle).Style(s.FontSize(osTypeHeading), s.FontWeight(700), s.TextColor(osOnLight))
			})
			ui.Column().Style(s.Width(s.Fill), s.Padding(s.Pad(12, 20, 14, 20)), s.Gap(12)).Children(func() {
				for _, rd := range rows {
					ui.Row().Style(s.Width(s.Fill), s.Gap(16), s.Align(s.Center)).Children(func() {
						renderVoiceIllust(rd.kind)
						ui.Column().Style(s.Gap(3), s.Grow(1), s.MinWidth(0)).Children(func() {
							ui.Text(rd.title).Style(s.FontSize(osTypeLead), s.FontWeight(700), s.TextColor(osOnLight), s.SingleLine(true), s.Ellipsis("…"))
							ui.Text(rd.sub).Style(s.FontSize(osTypeLabel), s.TextColor(osOnLight2), s.SingleLine(true), s.Ellipsis("…"))
						})
					})
				}
			})
		})

		ui.Spacer()

		// Bottom heading + nav.
		ui.Column().Style(s.Width(s.Fill), s.Gap(14)).Children(func() {
			ui.Column().Style(s.Gap(6), s.Align(s.Start)).Children(func() {
				ui.Text(title).Style(
					s.FontSize(osTypeDisplay), s.FontWeight(700), s.LineHeight(1.08),
					s.TextColor(osText), s.LetterSpacing(-0.8),
				)
				ui.Text(body).Style(s.FontSize(osTypeLead), s.TextColor(osText2), s.MaxWidth(520))
			})
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
				renderOpenskyBackButton(oc, func() {
					if state.VoiceTryHeard != nil && state.VoiceTryHeard.Peek() {
						state.VoiceTryHeard.Set(false)
						return
					}
					if state.OnBack != nil {
						state.OnBack()
					}
					if state.Step.Peek() == control.OnboardingStepVoiceTry {
						state.Step.Set(control.OnboardingStepMic)
					}
				})
				ui.Spacer()
				if heard {
					renderOpenskyPrimaryButton(oc.Continue, rad, true, func() {
						if state.OnAdvanceVoiceTry != nil {
							state.OnAdvanceVoiceTry(true)
						}
						state.Step.Set(control.OnboardingStepProviderSetup)
					})
				} else {
					renderOpenskyQuietButton(oc.Skip, func() {
						if state.OnAdvanceVoiceTry != nil {
							state.OnAdvanceVoiceTry(false)
						}
						state.Step.Set(control.OnboardingStepProviderSetup)
					})
				}
			})
		})
	})
}

// -----------------------------------------------------------------------------
// Step 4: Choose your AI (ai.jpg + chatgpt + local + key + server, altitude = 0.45)
// -----------------------------------------------------------------------------
func renderOpenskyProviderStep(state *OnboardingUIState, lang Language, osName string, oc openskySetupCopy, rad RadiusSpec, rt bool) {
	sub := ""
	if state.ChooseAISubview != nil {
		sub = state.ChooseAISubview.Get()
	}
	// Map legacy subview identifiers cleanly so existing callers never hit a dead end.
	switch sub {
	case "chatgpt":
		renderOpenskyChatGPTSubview(state, oc, rad, rt)
	case "cli":
		if state.isStoreChannel() {
			renderOpenskyAPIKeySubview(state, lang, oc, rad, rt)
		} else {
			renderOpenskyChatGPTSubview(state, oc, rad, rt)
		}
	case "local":
		renderOpenskyLocalSubview(state, oc, rad, rt)
	case "apikey", "multi_platform":
		renderOpenskyAPIKeySubview(state, lang, oc, rad, rt)
	case "server":
		renderOpenskyServerSubview(state, oc, rad, rt)
	default:
		renderOpenskyAIGrid(state, oc, rad, rt)
	}
	_ = osName
}

func renderOpenskyAIGrid(state *OnboardingUIState, oc openskySetupCopy, rad RadiusSpec, rt bool) {
	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Padding(s.Pad(46, 40, 26, osSetupContentIndent)),
		s.Gap(18),
	).Children(func() {
		ui.Column().Style(s.Gap(8), s.Align(s.Start)).Children(func() {
			ui.Text(oc.AITitle).Style(
				s.FontSize(osTypeDisplay), s.FontWeight(700), s.LineHeight(1.06),
				s.TextColor(osText), s.LetterSpacing(-0.8),
			)
			ui.Text(oc.AISub).Style(s.FontSize(osTypeLead), s.LineHeight(1.4), s.TextColor(osText2), s.MaxWidth(480))
		})

		// Opensky 1.04x sky->indigo Hero Card (left) + 3 stacked Night-Blue cards (right).
		// Balanced split prevents "Connect your own server" truncation across all 8 locales.
		ui.Row().Style(s.Width(s.Fill), s.Grow(1), s.Gap(14), s.Align(s.Stretch)).Children(func() {
			ui.Column().Style(
				s.Grow(1.04), s.Basis(0), s.MinWidth(0),
				s.Padding(s.Pad(22, 20, 24, 20)),
				s.Radius(rad.Card),
				ui.GradientFill(gradOpenskyHeroCard),
				s.BorderWidth(1), s.BorderColor(osRGBA(0xff, 0xff, 0xff, 0x2a)),
				s.Shadow(shadowOpenskySurface),
				s.Cursor(s.CursorPointer),
				motionState,
				s.Hover(ui.GradientFill(gradOpenskyHeroCardHover)),
				s.Pressed(s.Scale(0.99)),
			).Label(oc.HeroTitle).OnClick(func() {
				state.ChooseAICard.Set("chatgpt")
				if state.isStoreChannel() {
					state.ChooseAISubview.Set("apikey")
					return
				}
				state.ChooseAISubview.Set("chatgpt")
			}).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
					ui.Icon(iconOSChat).Style(s.Width(26), s.Height(26), s.TextColor(osText))
					ui.Spacer()
					ui.Row().Style(
						s.Padding(s.Pad(4, 12)), s.Radius(rad.Pill),
						s.Background(osRGBA(0xff, 0xff, 0xff, 0x24)),
					).Children(func() {
						ui.Text(oc.HeroBadge).Style(s.FontSize(osTypeCaption), s.FontWeight(s.Semibold), s.TextColor(osText), s.NoWrap(true))
					})
				})
				ui.Spacer()
				ui.Column().Style(s.Gap(8), s.Align(s.Start)).Children(func() {
					ui.Text(oc.HeroTitle).Style(s.FontSize(osTypeTitle), s.FontWeight(700), s.TextColor(osText), s.LetterSpacing(-0.5))
					ui.Text(oc.HeroSub).Style(s.FontSize(osTypeBody), s.LineHeight(1.38), s.TextColor(osRGBA(0xff, 0xff, 0xff, 0xe8)))
				})
			})

			ui.Column().Style(s.Grow(1.0), s.Basis(0), s.MinWidth(0), s.Gap(12), s.Justify(s.SpaceBetween)).Children(func() {
				type smallCard struct {
					id, title, sub string
					icon           *ui.SVG
				}
				cards := [3]smallCard{
					{"local", oc.LocalCardTitle, oc.LocalCardSub, iconOSLaptop},
					{"apikey", oc.KeyCardTitle, oc.KeyCardSub, iconOSKey},
					{"server", oc.ServerCardTitle, oc.ServerCardSub, iconOSServer},
				}
				for _, sc := range cards {
					cItem := sc
					ui.Row().Style(
						openskyCardStyle(rt),
						s.Grow(1), s.Basis(0), s.MinHeight(0),
						s.Padding(s.Pad(13, 14)), s.Gap(12),
						s.Align(s.Center), s.Radius(rad.Card),
						s.Cursor(s.CursorPointer),
						motionState,
						s.Hover(s.BorderColor(osOutline)),
						s.Pressed(s.Scale(0.99)),
					).Label(cItem.title).OnClick(func() {
						state.ChooseAICard.Set(cItem.id)
						state.ChooseAISubview.Set(cItem.id)
					}).Children(func() {
						ui.Icon(cItem.icon).Style(s.Width(22), s.Height(22), s.TextColor(osIce), s.NoShrink(true))
						ui.Column().Style(s.Gap(3), s.Grow(1), s.MinWidth(0)).Children(func() {
							ui.Text(cItem.title).Style(s.FontSize(15), s.FontWeight(650), s.LineHeight(1.2), s.TextColor(osText), s.MaxLines(2))
							ui.Text(cItem.sub).Style(s.FontSize(osTypeCaption), s.LineHeight(1.3), s.TextColor(osText2))
						})
					})
				}
			})
		})

		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
			renderOpenskyBackButton(oc, func() {
				if state.OnBack != nil {
					state.OnBack()
				}
				if state.Step.Peek() == control.OnboardingStepProviderSetup {
					state.Step.Set(control.OnboardingStepVoiceTry)
				}
			})
			ui.Spacer()
			renderOpenskyQuietButton(oc.AIDecideLater, func() {
				if state.ProviderSkippedFlag != nil {
					state.ProviderSkippedFlag.Set(true)
				}
				if state.OnSkipProvider != nil {
					state.OnSkipProvider()
				}
				if state.Step.Peek() == control.OnboardingStepProviderSetup {
					if state.effectiveOS() == "windows" {
						state.Step.Set(control.OnboardingStepShortcut)
					} else {
						state.Step.Set(control.OnboardingStepPermissions)
					}
				}
			})
		})
	})
}

func renderOpenskyChatGPTSubview(state *OnboardingUIState, oc openskySetupCopy, rad RadiusSpec, rt bool) {
	connected := state.ChatGPTConnected != nil && state.ChatGPTConnected.Get()
	errored := state.ChatGPTError != nil && state.ChatGPTError.Get()

	title := oc.ChatGPTTitle
	sub := oc.ChatGPTSub
	if connected {
		title = oc.ChatGPTDoneTitle
		sub = oc.ChatGPTDoneSub
	} else if errored {
		title = oc.ChatGPTOffTitle
		sub = oc.ChatGPTOffBody
	}

	step2Status, step2Text := "busy", oc.ChatGPTWaiting
	step3Status := "idle"
	if connected {
		step2Status, step2Text = "ok", oc.ChatGPTConnected
		step3Status = "ok"
	} else if errored {
		step2Status, step2Text = "warn", oc.TryAgain
	}

	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Padding(s.Pad(50, 44, 26, osSetupContentIndent)),
		s.Gap(18),
	).Children(func() {
		ui.Column().Style(s.Gap(8)).Children(func() {
			ui.Text(title).Style(s.FontSize(osTypeDisplay), s.FontWeight(700), s.TextColor(osText), s.LetterSpacing(-0.8))
			ui.Text(sub).Style(s.FontSize(osTypeLead), s.TextColor(osText2), s.MaxWidth(520))
		})

		ui.Column().Style(openskyCardStyle(rt), s.Radius(rad.Card), s.Padding(s.Pad(8, 22))).Children(func() {
			renderOpenskyStatusRow("ok", oc.ChatGPTStep1, oc.ChatGPTStep1Sub, oc.ChatGPTAdded)
			ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(osLine))
			renderOpenskyStatusRow(step2Status, oc.ChatGPTStep2, oc.ChatGPTStep2Sub, step2Text)
			ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(osLine))
			right3 := ""
			if connected {
				right3 = "GPT-6.1 Terra"
			}
			renderOpenskyStatusRow(step3Status, oc.ChatGPTStep3, oc.ChatGPTStep3Sub, right3)
		})

		ui.Spacer()

		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(14)).Children(func() {
			renderOpenskyBackButton(oc, func() { state.ChooseAISubview.Set("") })
			ui.Spacer()
			if errored {
				renderOpenskyQuietButton(oc.ChatGPTChooseDiff, func() {
					state.ChatGPTError.Set(false)
					state.ChooseAISubview.Set("")
				})
				renderOpenskyPrimaryButton(oc.TryAgain, rad, true, func() {
					state.ChatGPTError.Set(false)
					if state.OnConnectChatGPT != nil {
						state.OnConnectChatGPT()
					}
				})
			} else if connected {
				renderOpenskyPrimaryButton(oc.Continue, rad, true, func() {
					if state.ProviderDisplayName != nil {
						state.ProviderDisplayName.Set("ChatGPT")
					}
					if state.ProviderReady != nil {
						state.ProviderReady.Set(true)
					}
					if state.OnContinueProvider != nil {
						state.OnContinueProvider()
					} else {
						nextStepAfterAI(state)
					}
				})
			} else {
				renderOpenskyPrimaryButton(oc.ChatGPTSignInBtn, rad, true, func() {
					if state.OnConnectChatGPT != nil {
						state.OnConnectChatGPT()
					}
				})
			}
		})
	})
}

func renderOpenskyStatusRow(circleState, title, sub, trailing string) {
	ui.Row().Style(s.Width(s.Fill), s.Padding(s.Pad(16, 0)), s.Gap(14), s.Align(s.Center)).Children(func() {
		renderOpenskyStatusCircle(circleState)
		ui.Column().Style(s.Gap(2), s.Grow(1), s.MinWidth(0)).Children(func() {
			ui.Text(title).Style(s.FontSize(osTypeBody), s.FontWeight(s.Semibold), s.TextColor(osText))
			ui.Text(sub).Style(s.FontSize(osTypeCaption), s.TextColor(osText2))
		})
		if trailing != "" {
			ui.Text(trailing).Style(s.FontSize(osTypeLabel), s.FontWeight(s.Medium), s.TextColor(osText2), s.NoWrap(true))
		}
	})
}

func renderOpenskyLocalSubview(state *OnboardingUIState, oc openskySetupCopy, rad RadiusSpec, rt bool) {
	busy := state.LocalDownloadBusy != nil && state.LocalDownloadBusy.Get()
	stopped := state.LocalDownloadStopped != nil && state.LocalDownloadStopped.Get()
	lowSpace := state.LocalSpaceInsufficient != nil && state.LocalSpaceInsufficient.Get()
	memGB := 16
	if state.LocalMemoryGB != nil {
		memGB = state.LocalMemoryGB.Get()
	}
	diskGB := 128
	if state.LocalFreeDiskGB != nil {
		diskGB = state.LocalFreeDiskGB.Get()
	}
	if lowSpace {
		diskGB = 1
	}
	pct := 0
	if state.LocalDownloadPct != nil {
		pct = state.LocalDownloadPct.Get()
	}
	if pct < 0 {
		pct = 0
	}
	if pct > 100 {
		pct = 100
	}
	dlGB := 0.0
	if state.LocalDownloadedGB != nil {
		dlGB = state.LocalDownloadedGB.Get()
	}
	if dlGB <= 0 && pct > 0 {
		dlGB = 1.9 * float64(pct) / 100.0
	}

	title := oc.LocalTitle
	sub := oc.LocalSub
	if stopped {
		title = oc.LocalStoppedTitle
		sub = oc.LocalStoppedBody
	} else if lowSpace {
		title = oc.LocalSpaceTitle
		sub = oc.LocalSpaceBody
	}

	memState := "ok"
	if memGB < 8 {
		memState = "warn"
	}
	diskState := "ok"
	if lowSpace || diskGB < 3 {
		diskState = "warn"
	}
	modelState := "idle"
	rightModel := "1.9 GB"
	if busy {
		modelState = "busy"
		rightModel = fmt.Sprintf(oc.LocalOfTotalFmt, dlGB)
	} else if stopped {
		modelState = "warn"
		rightModel = fmt.Sprintf(oc.LocalOfTotalFmt, dlGB)
	} else if pct >= 100 {
		modelState = "ok"
		rightModel = "1.9 GB"
	}

	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Padding(s.Pad(50, 44, 26, osSetupContentIndent)),
		s.Gap(18),
	).Children(func() {
		ui.Column().Style(s.Gap(8)).Children(func() {
			ui.Text(title).Style(s.FontSize(osTypeDisplay), s.FontWeight(700), s.TextColor(osText), s.LetterSpacing(-0.8))
			ui.Text(sub).Style(s.FontSize(osTypeLead), s.TextColor(osText2), s.MaxWidth(540))
		})

		ui.Column().Style(openskyCardStyle(rt), s.Radius(rad.Card), s.Padding(s.Pad(8, 22, 18, 22))).Children(func() {
			renderOpenskyStatusRow(memState, oc.LocalMemLabel, oc.LocalMemNeeds, fmt.Sprintf("%d GB", memGB))
			ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(osLine))
			renderOpenskyStatusRow(diskState, oc.LocalDiskLabel, oc.LocalDiskNeeds, fmt.Sprintf("%d GB %s", diskGB, oc.LocalFreeSuffix))
			ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(osLine))
			renderOpenskyStatusRow(modelState, oc.LocalModelTitle, oc.LocalModelSub, rightModel)

			// Progress track bar (always rendered for calm zero-shift layout, fills in osIce).
			ui.Box().Style(s.Width(s.Fill), s.Height(6), s.Radius(3), s.Background(osFill), s.Overflow(s.Clip)).Children(func() {
				if busy || stopped || pct > 0 {
					wPct := float32(pct)
					if wPct < 2 {
						wPct = 2
					}
					ui.Box().Style(s.Width(s.Percent(wPct)), s.Height(6), s.Radius(3), s.Background(osIce))
				}
			})
		})

		ui.Spacer()

		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(16)).Children(func() {
			renderOpenskyBackButton(oc, func() { state.ChooseAISubview.Set("") })
			ui.Spacer()
			switch {
			case lowSpace:
				renderOpenskyQuietButton(oc.LocalUseAnotherAI, func() { state.ChooseAISubview.Set("") })
				renderOpenskyPrimaryButton(oc.LocalCheckAgainBtn, rad, true, func() {
					if state.OnCheckLocalSpace != nil {
						state.OnCheckLocalSpace()
					}
				})
			case busy:
				renderOpenskyQuietButton(oc.Cancel, func() {
					if state.OnCancelLocalDownload != nil {
						state.OnCancelLocalDownload()
					}
					if state.LocalDownloadBusy != nil {
						state.LocalDownloadBusy.Set(false)
					}
					if state.LocalDownloadStopped != nil {
						state.LocalDownloadStopped.Set(true)
					}
				})
				renderOpenskyPrimaryButton(oc.LocalContinueBgBtn, rad, true, func() {
					if state.ProviderDisplayName != nil {
						state.ProviderDisplayName.Set("Qwen3-VL 2B")
					}
					if state.OnContinueLocalBackground != nil {
						state.OnContinueLocalBackground()
					} else {
						nextStepAfterAI(state)
					}
				})
			case stopped:
				renderOpenskyQuietButton(oc.LocalUseAnotherAI, func() { state.ChooseAISubview.Set("") })
				renderOpenskyPrimaryButton(oc.Resume, rad, true, func() {
					if state.LocalDownloadStopped != nil {
						state.LocalDownloadStopped.Set(false)
					}
					if state.LocalDownloadBusy != nil {
						state.LocalDownloadBusy.Set(true)
					}
					if state.OnResumeLocalDownload != nil {
						state.OnResumeLocalDownload()
					}
				})
			default:
				renderOpenskyQuietButton(oc.LocalOtherBackends, func() { state.ChooseAISubview.Set("server") })
				renderOpenskyPrimaryButton(oc.LocalDownloadBtn, rad, true, func() {
					if state.LocalDownloadBusy != nil {
						state.LocalDownloadBusy.Set(true)
					}
					if state.LocalDownloadPct != nil && state.LocalDownloadPct.Peek() == 0 {
						state.LocalDownloadPct.Set(1)
					}
					if state.OnApplyLocalBackend != nil {
						state.OnApplyLocalBackend("embedded", "", "", "qwen3-vl:2b")
					}
				})
			}
		})
	})
}

func renderOpenskyAPIKeySubview(state *OnboardingUIState, lang Language, oc openskySetupCopy, rad RadiusSpec, rt bool) {
	supportedChips := []struct {
		id    config.PlatformID
		label string
	}{
		{config.PlatformOpenAI, "OpenAI"},
		{config.PlatformGemini, "Google"},
		{config.PlatformOpenRouter, "OpenRouter"},
		{config.PlatformVercel, "Vercel"},
		{config.PlatformDeepSeek, "DeepSeek"},
		{config.PlatformTrustedRouter, "TrustedRouter"},
		{config.PlatformBailian, keyProviderLabel(config.PlatformBailian, lang)},
		{config.PlatformDoubao, keyProviderLabel(config.PlatformDoubao, lang)},
		{config.PlatformBigModel, keyProviderLabel(config.PlatformBigModel, lang)},
		{config.PlatformSiliconFlow, "SiliconFlow"},
		{config.PlatformOpenCodeGo, "OpenCode Go"},
	}

	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Padding(s.Pad(50, 44, 26, osSetupContentIndent)),
		s.Gap(16),
	).Children(func() {
		ui.Column().Style(s.Gap(8)).Children(func() {
			ui.Text(oc.KeyTitle).Style(s.FontSize(osTypeDisplay), s.FontWeight(700), s.TextColor(osText), s.LetterSpacing(-0.8))
			ui.Text(oc.KeySub).Style(s.FontSize(osTypeLead), s.TextColor(osText2), s.MaxWidth(540))
		})

		ui.Column().Style(openskyCardStyle(rt), s.Radius(rad.Card), s.Padding(s.Pad(20, 22)), s.Gap(14)).Children(func() {
			// Single 52px well permanently masked monospace input + right-hand live vendor badge.
			// TextInput stays outside ui.Dynamic so focus is never lost across keystrokes.
			ui.Row().Style(
				s.Width(s.Fill), s.Height(52),
				s.Padding(s.Pad(0, 14)), s.Gap(10),
				s.Align(s.Center), s.Radius(rad.Tile),
				s.Background(osWell),
				s.BorderWidth(1), s.BorderColor(osLine),
			).Children(func() {
				ui.TextInput(state.APIKeyDraft).
					Password(true).
					Placeholder(oc.KeyPlaceholder).
					Style(
						s.Grow(1), s.MinWidth(0),
						s.Background(s.Transparent), s.BorderWidth(0),
						s.TextColor(osText), s.Font("monospace"), s.FontSize(osTypeBody),
					).
					Label(oc.KeyPlaceholder)

				ui.Dynamic(func() {
					det := config.DetectAPIKeyProvider(strings.TrimSpace(state.APIKeyDraft.Get()))
					if det.Recognized {
						name := keyProviderLabel(det.Provider, lang)
						ui.Row().Style(s.Gap(7), s.Align(s.Center), s.NoShrink(true)).Label(name).Children(func() {
							ui.Box().Style(s.Width(20), s.Height(20), s.Radius(10), s.Align(s.Center), s.Justify(s.Center), s.Background(osOK)).Children(func() {
								ui.Icon(iconOSCheck).Style(s.Width(12), s.Height(12), s.TextColor(osOnLight))
							})
							ui.Text(name).Style(s.FontSize(osTypeLabel), s.FontWeight(s.Semibold), s.TextColor(osText), s.NoWrap(true))
						})
					} else if det.Ambiguous && state.KeyAmbiguousChoice != nil {
						if chosen := state.KeyAmbiguousChoice.Get(); chosen != "" {
							name := keyProviderLabel(chosen, lang)
							ui.Row().Style(s.Gap(7), s.Align(s.Center), s.NoShrink(true)).Children(func() {
								ui.Box().Style(s.Width(20), s.Height(20), s.Radius(10), s.Align(s.Center), s.Justify(s.Center), s.Background(osOK)).Children(func() {
									ui.Icon(iconOSCheck).Style(s.Width(12), s.Height(12), s.TextColor(osOnLight))
								})
								ui.Text(name).Style(s.FontSize(osTypeLabel), s.FontWeight(s.Semibold), s.TextColor(osText), s.NoWrap(true))
							})
						}
					}
				})
			})

			// Dynamic encryption line + supported chips / key-which disambiguation / suggested model radio list.
			ui.Dynamic(func() {
				raw := strings.TrimSpace(state.APIKeyDraft.Get())
				det := config.DetectAPIKeyProvider(raw)
				ambChoice := config.PlatformID("")
				if state.KeyAmbiguousChoice != nil {
					ambChoice = state.KeyAmbiguousChoice.Get()
				}
				effectiveProvider := det.Provider
				if !det.Recognized && det.Ambiguous && ambChoice != "" {
					effectiveProvider = ambChoice
				}

				encLine := oc.KeyEncryptedGen
				if effectiveProvider != "" {
					encLine = fmt.Sprintf(oc.KeyEncryptedFmt, keyProviderLabel(effectiveProvider, lang))
				}
				ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
					ui.Icon(iconOSLock).Style(s.Width(15), s.Height(15), s.TextColor(osOK), s.NoShrink(true))
					ui.Text(encLine).Style(s.FontSize(osTypeCaption), s.TextColor(osText2))
				})

				ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(osLine))

				switch {
				case raw == "":
					ui.Column().Style(s.Gap(10), s.Width(s.Fill)).Children(func() {
						ui.Text(oc.KeyWorksWith).Style(s.FontSize(osTypeCaption), s.TextColor(osText2))
						ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(8)).Children(func() {
							for _, ch := range supportedChips {
								ui.Row().Style(
									s.Height(30), s.Padding(s.Pad(0, 12)),
									s.Align(s.Center), s.Radius(rad.Pill),
									s.Background(osFill),
								).Children(func() {
									ui.Text(ch.label).Style(s.FontSize(osTypeCaption), s.FontWeight(s.Semibold), s.TextColor(osText), s.NoWrap(true))
								})
							}
						})
					})

				case det.Ambiguous && ambChoice == "":
					ui.Column().Style(s.Gap(10), s.Width(s.Fill)).Children(func() {
						ui.Text(oc.KeyWhichPrompt).Style(s.FontSize(osTypeLabel), s.TextColor(osText2))
						ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(8)).Children(func() {
							for _, cand := range det.AmbiguousCandidates {
								cID := cand
								lbl := keyProviderLabel(cID, lang)
								ui.Row().Style(styleOpenskySecondaryBtn, s.Radius(rad.Pill)).Label(lbl).OnClick(func() {
									state.KeyAmbiguousChoice.Set(cID)
									setOnboardingPlatform(state, cID)
								}).Children(func() {
									ui.Text(lbl).Style(s.FontSize(osTypeLabel), s.FontWeight(s.Semibold), s.TextColor(osText), s.NoWrap(true))
								})
							}
						})
					})

				case effectiveProvider != "":
					models := setupKeyModelOptions(effectiveProvider, oc)
					selected := ""
					if state.KeySuggestedModel != nil {
						selected = state.KeySuggestedModel.Get()
					}
					if selected == "" && len(models) > 0 {
						selected = models[0].ID
					}
					ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
						for _, mo := range models {
							opt := mo
							active := selected == opt.ID
							ui.Row().Style(
								s.Width(s.Fill), s.Gap(12), s.Align(s.Center),
								s.Padding(s.Pad(4, 0)), s.Cursor(s.CursorPointer),
							).Label(opt.Title).OnClick(func() {
								if state.KeySuggestedModel != nil {
									state.KeySuggestedModel.Set(opt.ID)
								}
								if state.SelectedModel != nil {
									state.SelectedModel.Set(opt.ID)
								}
							}).Children(func() {
								if active {
									ui.Box().Style(s.Width(20), s.Height(20), s.Radius(10), s.Background(osPrimary), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true)).Children(func() {
										ui.Box().Style(s.Width(8), s.Height(8), s.Radius(4), s.Background(osOnLight))
									})
								} else {
									ui.Box().Style(s.Width(20), s.Height(20), s.Radius(10), s.BorderWidth(1.6), s.BorderColor(osOutline), s.NoShrink(true))
								}
								ui.Column().Style(s.Gap(2), s.Grow(1), s.MinWidth(0)).Children(func() {
									ui.Text(opt.Title).Style(s.FontSize(osTypeBody), s.FontWeight(s.Semibold), s.TextColor(osText))
									if opt.Sub != "" {
										ui.Text(opt.Sub).Style(s.FontSize(osTypeCaption), s.TextColor(osText2))
									}
								})
								if opt.Suggested {
									ui.Row().Style(s.Height(26), s.Padding(s.Pad(0, 10)), s.Align(s.Center), s.Radius(rad.Pill), s.Background(osFill)).Children(func() {
										ui.Text(oc.KeySuggestedBadge).Style(s.FontSize(osTypeCaption), s.FontWeight(s.Semibold), s.TextColor(osText), s.NoWrap(true))
									})
								}
							})
						}
						if notice := localizedProviderPrivacyNotice(lang, det.Provider, det.Ambiguous); notice != "" {
							ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Align(s.Center)).Children(func() {
								ui.Icon(iconOSAlert).Style(s.Width(14), s.Height(14), s.TextColor(osWarn), s.NoShrink(true))
								ui.Text(notice).Style(s.FontSize(osTypeCaption), s.TextColor(osWarn))
							})
						}
					})

				default:
					ui.Column().Style(s.Gap(8), s.Width(s.Fill)).Children(func() {
						ui.Text(oc.KeyUnknownPrompt).Style(s.FontSize(osTypeCaption), s.TextColor(osWarn))
						ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(8)).Children(func() {
							for _, ch := range supportedChips[:6] {
								ui.Row().Style(s.Height(28), s.Padding(s.Pad(0, 10)), s.Align(s.Center), s.Radius(rad.Pill), s.Background(osFill)).Children(func() {
									ui.Text(ch.label).Style(s.FontSize(osTypeCaption), s.TextColor(osText2), s.NoWrap(true))
								})
							}
						})
					})
				}
			})
		})

		ui.Spacer()

		// Footer: < Back + dynamic Continue button (disabled until a provider is recognized or disambiguated).
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(16)).Children(func() {
			renderOpenskyBackButton(oc, func() { state.ChooseAISubview.Set("") })
			ui.Spacer()
			ui.Dynamic(func() {
				raw := strings.TrimSpace(state.APIKeyDraft.Get())
				det := config.DetectAPIKeyProvider(raw)
				ambChoice := config.PlatformID("")
				if state.KeyAmbiguousChoice != nil {
					ambChoice = state.KeyAmbiguousChoice.Get()
				}
				provider := det.Provider
				if !det.Recognized && det.Ambiguous {
					provider = ambChoice
				}
				canContinue := provider != "" && raw != ""
				renderOpenskyPrimaryButton(oc.Continue, rad, canContinue, func() {
					selModel := ""
					if state.KeySuggestedModel != nil {
						selModel = state.KeySuggestedModel.Peek()
					}
					if selModel == "" {
						selModel = det.DefaultModel
					}
					if state.ProviderDisplayName != nil {
						state.ProviderDisplayName.Set(keyProviderLabel(provider, lang))
					}
					if state.OnVerifyAndApplyPlatformWithModel != nil {
						state.OnVerifyAndApplyPlatformWithModel(provider, raw, "", "", "", "", selModel)
					} else if state.OnVerifyAndApplyPlatform != nil {
						state.OnVerifyAndApplyPlatform(provider, raw, "", "", "", "")
					} else {
						nextStepAfterAI(state)
					}
				})
			})
		})
	})
}

func renderOpenskyServerSubview(state *OnboardingUIState, oc openskySetupCopy, rad RadiusSpec, rt bool) {
	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Padding(s.Pad(50, 44, 26, osSetupContentIndent)),
		s.Gap(16),
	).Children(func() {
		ui.Column().Style(s.Gap(8)).Children(func() {
			ui.Text(oc.ServerTitle).Style(s.FontSize(osTypeDisplay), s.FontWeight(700), s.TextColor(osText), s.LetterSpacing(-0.8))
			ui.Text(oc.ServerSub).Style(s.FontSize(osTypeLead), s.TextColor(osText2), s.MaxWidth(540))
		})

		ui.Column().Style(openskyCardStyle(rt), s.Radius(rad.Card), s.Padding(s.Pad(20, 22)), s.Gap(12)).Children(func() {
			// Server URL well input (outside ui.Dynamic so focus stays stable).
			ui.Row().Style(
				s.Width(s.Fill), s.Height(52), s.Padding(s.Pad(0, 14)),
				s.Align(s.Center), s.Radius(rad.Tile),
				s.Background(osWell), s.BorderWidth(1), s.BorderColor(osLine),
			).Children(func() {
				ui.TextInput(state.ServerURLDraft).
					Placeholder(oc.ServerURLPH).
					Style(
						s.Grow(1), s.MinWidth(0),
						s.Background(s.Transparent), s.BorderWidth(0),
						s.TextColor(osText), s.Font("monospace"), s.FontSize(osTypeBody),
					).
					Label(oc.ServerURLPH)
			})

			// Optional API key input.
			ui.Row().Style(
				s.Width(s.Fill), s.Height(52), s.Padding(s.Pad(0, 14)),
				s.Align(s.Center), s.Radius(rad.Tile),
				s.Background(osWell), s.BorderWidth(1), s.BorderColor(osLine),
			).Children(func() {
				ui.TextInput(state.ServerAPIKeyDraft).
					Password(true).
					Placeholder(oc.ServerKeyPH).
					Style(
						s.Grow(1), s.MinWidth(0),
						s.Background(s.Transparent), s.BorderWidth(0),
						s.TextColor(osText), s.Font("monospace"), s.FontSize(osTypeBody),
					).
					Label(oc.ServerKeyPH)
			})

			// Live AI-8 URL validation banner + server-done / server-name / server-none states.
			ui.Dynamic(func() {
				rawURL := strings.TrimSpace(state.ServerURLDraft.Get())
				if rawURL != "" {
					_, insecureLAN, err := config.ValidateCustomServerURL(rawURL)
					if err != nil {
						ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Label("Server URL error").Children(func() {
							ui.Icon(iconOSAlert).Style(s.Width(15), s.Height(15), s.TextColor(osStop), s.NoShrink(true))
							ui.Text(oc.ServerPublicHTTPEr).Style(s.FontSize(osTypeCaption), s.TextColor(osStop))
						})
					} else if insecureLAN {
						ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Label("Server LAN warning").Children(func() {
							ui.Icon(iconOSAlert).Style(s.Width(15), s.Height(15), s.TextColor(osWarn), s.NoShrink(true))
							ui.Text(oc.ServerLANWarn).Style(s.FontSize(osTypeCaption), s.TextColor(osWarn))
						})
					}
				}

				ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
					ui.Icon(iconOSLock).Style(s.Width(15), s.Height(15), s.TextColor(osOK), s.NoShrink(true))
					ui.Text(oc.ServerPrivacy).Style(s.FontSize(osTypeCaption), s.TextColor(osText2))
				})

				if state.ServerNoAnswer != nil && state.ServerNoAnswer.Get() {
					ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(osLine))
					ui.Column().Style(s.Gap(4)).Children(func() {
						ui.Text(oc.ServerNoneTitle).Style(s.FontSize(osTypeLabel), s.FontWeight(s.Semibold), s.TextColor(osWarn))
						ui.Text("• "+oc.ServerNoneCheck1).Style(s.FontSize(osTypeCaption), s.TextColor(osText2))
						ui.Text("• "+oc.ServerNoneCheck2).Style(s.FontSize(osTypeCaption), s.TextColor(osText2))
						ui.Text("• "+oc.ServerNoneCheck3).Style(s.FontSize(osTypeCaption), s.TextColor(osText2))
					})
				} else if state.ServerConnected != nil && state.ServerConnected.Get() {
					models := state.ServerModels.Get()
					sel := state.ServerSelectedModel.Get()
					ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(osLine))
					ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(8)).Children(func() {
						for _, m := range models {
							mid := m
							active := sel == mid
							bg := osFill
							fg := osText
							if active {
								bg = osPrimary
								fg = osOnLight
							}
							ui.Row().Style(s.Height(30), s.Padding(s.Pad(0, 12)), s.Align(s.Center), s.Radius(rad.Pill), s.Background(bg), s.Cursor(s.CursorPointer)).Label(mid).OnClick(func() {
								state.ServerSelectedModel.Set(mid)
							}).Children(func() {
								ui.Text(mid).Style(s.FontSize(osTypeCaption), s.FontWeight(s.Semibold), s.TextColor(fg), s.NoWrap(true))
							})
						}
					})
				}
			})

			// Optional manual model name entry (server-name).
			ui.Dynamic(func() {
				if state.ServerManualModelMode != nil && state.ServerManualModelMode.Get() {
					ui.TextInput(state.ServerManualModelDraft).
						Placeholder(oc.ServerModelPH).
						Style(styleOpenskyWellInput, s.Width(s.Fill), s.Height(42), s.Radius(rad.Tile)).
						Label(oc.ServerModelPH)
				}
			})
		})

		ui.Spacer()

		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(16)).Children(func() {
			renderOpenskyBackButton(oc, func() { state.ChooseAISubview.Set("") })
			renderOpenskyQuietButton(oc.ServerManualToggle, func() {
				if state.ServerManualModelMode != nil {
					state.ServerManualModelMode.Set(!state.ServerManualModelMode.Peek())
				}
			})
			ui.Spacer()
			ui.Dynamic(func() {
				rawURL := strings.TrimSpace(state.ServerURLDraft.Get())
				_, _, urlErr := config.ValidateCustomServerURL(rawURL)
				canConnect := rawURL != "" && urlErr == nil
				btnLbl := oc.Connect
				if state.ServerConnected != nil && state.ServerConnected.Get() {
					btnLbl = oc.Continue
				} else if state.ServerNoAnswer != nil && state.ServerNoAnswer.Get() {
					btnLbl = oc.TryAgain
				}
				renderOpenskyPrimaryButton(btnLbl, rad, canConnect, func() {
					if state.ServerConnected != nil && state.ServerConnected.Peek() {
						if state.ProviderDisplayName != nil {
							state.ProviderDisplayName.Set(oc.ServerChipLabel)
						}
						if state.OnContinueProvider != nil {
							state.OnContinueProvider()
						} else {
							nextStepAfterAI(state)
						}
						return
					}
					if state.OnConnectServer != nil {
						state.OnConnectServer(rawURL, state.ServerAPIKeyDraft.Peek())
					} else if state.OnVerifyAndApplyPlatform != nil {
						state.OnVerifyAndApplyPlatform(config.PlatformCustomGateway, state.ServerAPIKeyDraft.Peek(), "", "", "", rawURL)
					}
				})
			})
		})
	})
}

func nextStepAfterAI(state *OnboardingUIState) {
	if state.effectiveOS() == "windows" {
		state.Step.Set(control.OnboardingStepShortcut)
	} else {
		state.Step.Set(control.OnboardingStepPermissions)
	}
}

// -----------------------------------------------------------------------------
// Step 5: Permissions (access.jpg / access-drag.jpg / access-done.jpg / linux-share.jpg, alt=0.62)
// -----------------------------------------------------------------------------
func renderOpenskyPermissionsStep(state *OnboardingUIState, lang Language, osName string, oc openskySetupCopy, rad RadiusSpec, rt bool) {
	_ = lang
	isLinux := osName == "linux"
	screenOK := strings.EqualFold(strings.TrimSpace(state.ScreenPermStatus.Get()), "granted") ||
		strings.EqualFold(strings.TrimSpace(state.ScreenPermStatus.Get()), "not_required")
	accessOK := !state.ShowExecPermRows ||
		strings.EqualFold(strings.TrimSpace(state.AccessPermStatus.Get()), "granted") ||
		strings.EqualFold(strings.TrimSpace(state.AccessPermStatus.Get()), "not_required")
	bothOK := screenOK && accessOK
	showDrag := !isLinux && !bothOK && (state.AccessDragHelperActive != nil && state.AccessDragHelperActive.Get() || state.ShowRestartButton.Get())

	title := oc.AccessTitle
	sub := oc.AccessSub
	if isLinux {
		title = oc.LinuxShareTitle
		sub = oc.LinuxShareSub
	} else if bothOK {
		title = oc.AccessDoneTitle
		sub = oc.AccessDoneSub
	}

	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Padding(s.Pad(50, 44, 26, osSetupContentIndent)),
		s.Gap(18),
	).Children(func() {
		ui.Column().Style(s.Gap(8)).Children(func() {
			ui.Text(title).Style(s.FontSize(osTypeDisplay), s.FontWeight(700), s.TextColor(osText), s.LetterSpacing(-0.8))
			ui.Text(sub).Style(s.FontSize(osTypeLead), s.TextColor(osText2), s.MaxWidth(520))
		})

		// Exact 2-row Night-Blue card matching access.jpg ("Click and type" + "See your screen").
		ui.Column().Style(openskyCardStyle(rt), s.Radius(rad.Card), s.Padding(s.Pad(4, 22))).Children(func() {
			renderPermRow := func(granted bool, rowTitle, rowSub string, onOpen func()) {
				cState := "idle"
				if granted {
					cState = "ok"
				}
				ui.Row().Style(
					s.Width(s.Fill), s.Padding(s.Pad(16, 0)), s.Gap(14),
					s.Align(s.Center), s.Cursor(s.CursorPointer),
				).OnClick(onOpen).Children(func() {
					renderOpenskyStatusCircle(cState)
					ui.Column().Style(s.Gap(3), s.Grow(1), s.MinWidth(0)).Children(func() {
						ui.Text(rowTitle).Style(s.FontSize(osTypeHeading), s.FontWeight(650), s.TextColor(osText))
						ui.Text(rowSub).Style(s.FontSize(osTypeLabel), s.TextColor(osText2))
					})
					if !granted {
						ui.Row().Style(styleOpenskySecondaryBtn, s.Radius(rad.Pill), s.NoShrink(true)).Label(oc.AccessTurnOn + " " + rowTitle).Children(func() {
							ui.Text(oc.AccessTurnOn).Style(s.FontSize(osTypeLabel), s.FontWeight(s.Semibold), s.TextColor(osText), s.NoWrap(true))
						})
					}
				})
			}

			// Gate Accessibility ("Click and type") strictly on ShowExecPermRows so standalone
			// M1 read-only ./cmd/dive never requests or exposes Accessibility settings (AGENTS.md §2.2).
			if state.ShowExecPermRows {
				renderPermRow(accessOK, oc.AccessClickTitle, oc.AccessClickSub, func() {
					if state.AccessDragHelperActive != nil {
						state.AccessDragHelperActive.Set(true)
					}
					if state.OnOpenAccessSettings != nil {
						state.OnOpenAccessSettings("accessibility")
					} else if state.OnOpenExecPermSettings != nil {
						state.OnOpenExecPermSettings("accessibility")
					}
				})
				ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(osLine))
			}
			renderPermRow(screenOK, oc.AccessScreenTitle, oc.AccessScreenSub, func() {
				if state.AccessDragHelperActive != nil {
					state.AccessDragHelperActive.Set(true)
				}
				if state.OnOpenScreenSetting != nil {
					state.OnOpenScreenSetting()
				}
			})
		})

		// Compact PERM-4 drag / + Finder helper strip when active.
		if showDrag {
			ui.Row().Style(
				openskyCardStyle(rt),
				s.Radius(rad.Tile), s.Padding(s.Pad(12, 16)), s.Gap(14), s.Align(s.Center),
			).Children(func() {
				renderOpenskyAppIcon(38, 10)
				ui.Column().Style(s.Gap(2), s.Grow(1), s.MinWidth(0)).Children(func() {
					ui.Text(oc.AccessDragTitle).Style(s.FontSize(osTypeLabel), s.FontWeight(s.Semibold), s.TextColor(osText))
					ui.Text(oc.AccessDragBody).Style(s.FontSize(osTypeCaption), s.TextColor(osText2))
				})
				if state.showFinderReveal() {
					ui.Row().Style(styleOpenskySecondaryBtn, s.Radius(rad.Pill), s.NoShrink(true)).Label(oc.AccessRevealBtn).OnClick(func() {
						if state.OnRevealAppInFinder != nil {
							state.OnRevealAppInFinder()
						}
					}).Children(func() {
						ui.Text(oc.AccessRevealBtn).Style(s.FontSize(osTypeCaption), s.FontWeight(s.Semibold), s.TextColor(osText), s.NoWrap(true))
					})
				}
			})
		}

		ui.Spacer()

		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(16)).Children(func() {
			renderOpenskyBackButton(oc, func() {
				if state.OnBack != nil {
					state.OnBack()
				}
				if state.Step.Peek() == control.OnboardingStepPermissions {
					state.Step.Set(control.OnboardingStepProviderSetup)
				}
			})
			ui.Spacer()
			if bothOK {
				renderOpenskyPrimaryButton(oc.Continue, rad, true, func() {
					if state.OnContinuePerms != nil {
						state.OnContinuePerms()
					}
					if state.Step.Peek() == control.OnboardingStepPermissions {
						state.Step.Set(control.OnboardingStepShortcut)
					}
				})
			} else {
				renderOpenskyQuietButton(oc.NotNow, func() {
					if state.OnSkipOffline != nil {
						state.OnSkipOffline()
					}
					state.Step.Set(control.OnboardingStepShortcut)
				})
				primaryLbl := oc.AccessOpenBtn
				if isLinux {
					primaryLbl = oc.LinuxShareBtn
				}
				renderOpenskyPrimaryButton(primaryLbl, rad, true, func() {
					if state.AccessDragHelperActive != nil {
						state.AccessDragHelperActive.Set(true)
					}
					if state.OnOpenScreenSetting != nil {
						state.OnOpenScreenSetting()
					}
				})
			}
		})
	})
}

// -----------------------------------------------------------------------------
// Step 6: Shortcut (shortcut.jpg -> shortcut-done.jpg, alt = 0.78)
// -----------------------------------------------------------------------------
func renderOpenskyShortcutStep(state *OnboardingUIState, osName string, oc openskySetupCopy, rad RadiusSpec, rt bool) {
	_ = rt
	terms := openskyTermsForOS(osName)
	pressed := (state.ShortcutPressed != nil && state.ShortcutPressed.Get()) ||
		(state.ShortcutVerified != nil && state.ShortcutVerified.Get())

	title := oc.ShortcutTitle
	sub := fmt.Sprintf(oc.ShortcutSubFmt, terms.ModKeySpoken, terms.SpaceSpoken)
	if pressed {
		title = oc.ShortcutDoneTitle
		sub = oc.ShortcutDoneSub
	}

	pressKey := func() {
		if state.ShortcutPressed != nil {
			state.ShortcutPressed.Set(true)
		}
		if state.ShortcutVerified != nil {
			state.ShortcutVerified.Set(true)
		}
	}

	// 11px depression animation on shortcut-done!
	var topPad float32
	var sideLip float32 = 9
	if pressed {
		topPad = 11
		sideLip = 2
	}

	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Padding(s.Pad(42, 44, 26, osSetupContentIndent)),
		s.Justify(s.End),
	).Children(func() {
		// Tactile 3D keycaps (#d7e7fa face + #7f9fc6 bottom 3D side + #0a2350 ink).
		ui.Row().Style(s.Width(s.Fill), s.Grow(1), s.Align(s.Center), s.Justify(s.Start), s.Gap(16)).Children(func() {
			// Modifier keycap (⌃ control / Ctrl)
			ui.Column().Style(s.Padding(s.Pad(topPad, 0, 0, 0)), motionState).Children(func() {
				ui.Column().Style(
					s.Width(132), s.Height(124), s.Radius(rad.Card),
					s.Padding(s.Pad(16, 18)), s.Justify(s.SpaceBetween),
					s.Background(osKeyFace),
					s.BorderWidth(1, 1, sideLip, 1), s.BorderColor(osKeySide),
					s.Shadow(shadowOpenskyKeycap),
					s.Cursor(s.CursorPointer),
					motionState,
				).Label(terms.ModKeyName).OnClick(pressKey).Children(func() {
					if osName == "darwin" {
						ui.Icon(iconOSCaretUp).Style(s.Width(20), s.Height(20), s.TextColor(osOnLight))
					} else {
						ui.Box().Style(s.Height(20))
					}
					ui.Text(terms.ModKeyName).Style(s.FontSize(osTypeHeading), s.FontWeight(s.Semibold), s.TextColor(osOnLight))
				})
			})

			// Wide Spacebar keycap
			ui.Column().Style(s.Padding(s.Pad(topPad, 0, 0, 0)), motionState).Children(func() {
				ui.Column().Style(
					s.Width(352), s.Height(124), s.Radius(rad.Card),
					s.Padding(s.Pad(16, 22)), s.Justify(s.End),
					s.Background(osKeyFace),
					s.BorderWidth(1, 1, sideLip, 1), s.BorderColor(osKeySide),
					s.Shadow(shadowOpenskyKeycap),
					s.Cursor(s.CursorPointer),
					motionState,
				).Label(terms.SpaceKeyName).OnClick(pressKey).Children(func() {
					ui.Text(terms.SpaceKeyName).Style(s.FontSize(osTypeHeading), s.FontWeight(s.Semibold), s.TextColor(osOnLight))
				})
			})
		})

		ui.Column().Style(s.Gap(18), s.Width(s.Fill)).Children(func() {
			ui.Column().Style(s.Gap(8), s.Align(s.Start)).Children(func() {
				ui.Text(title).Style(s.FontSize(osTypeDisplay), s.FontWeight(700), s.TextColor(osText), s.LetterSpacing(-0.8))
				ui.Text(sub).Style(s.FontSize(osTypeLead), s.TextColor(osText2))
			})
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
				renderOpenskyBackButton(oc, func() {
					if state.OnBack != nil {
						state.OnBack()
					}
					if state.Step.Peek() == control.OnboardingStepShortcut {
						if osName == "windows" {
							state.Step.Set(control.OnboardingStepProviderSetup)
						} else {
							state.Step.Set(control.OnboardingStepPermissions)
						}
					}
				})
				ui.Spacer()
				if pressed {
					renderOpenskyPrimaryButton(oc.Continue, rad, true, func() {
						if state.OnAdvanceShortcut != nil {
							state.OnAdvanceShortcut()
						}
						state.Step.Set(control.OnboardingStepPractice)
					})
				} else {
					renderOpenskyQuietButton(oc.Skip, func() {
						if state.OnAdvanceShortcut != nil {
							state.OnAdvanceShortcut()
						}
						state.Step.Set(control.OnboardingStepPractice)
					})
				}
			})
		})
	})
}

// -----------------------------------------------------------------------------
// Step 8: Ready (ready.jpg / off-ready.jpg, altitude = 1.00 daylight cloud-top)
// -----------------------------------------------------------------------------
func renderOpenskyReadyStep(state *OnboardingUIState, lang Language, osName string, oc openskySetupCopy, rad RadiusSpec, rt bool) {
	_ = rt
	terms := openskyTermsForOS(osName)
	voiceOK := (state.TextOnlyMode == nil || !state.TextOnlyMode.Get()) &&
		!strings.EqualFold(strings.TrimSpace(state.MicPermStatus.Get()), "denied")
	aiLabel, aiOK := resolveProviderSummaryName(state, lang)
	if aiLabel == "" {
		aiLabel = "AI"
	}
	screenOK := osName == "windows" ||
		strings.EqualFold(strings.TrimSpace(state.ScreenPermStatus.Get()), "granted") ||
		strings.EqualFold(strings.TrimSpace(state.ScreenPermStatus.Get()), "not_required")
	shortcutLbl := terms.ShortcutShort
	if state.ShortcutLabel != nil && strings.TrimSpace(state.ShortcutLabel.Get()) != "" {
		shortcutLbl = strings.TrimSpace(state.ShortcutLabel.Get())
	}

	renderChip := func(ok bool, text string, onFix func()) {
		iconBg := osOK
		iconSVG := iconOSCheck
		if !ok {
			iconBg = osWarn
			iconSVG = iconOSMinus
		}
		ui.Row().Style(
			s.Height(36), s.Padding(s.Pad(0, 14, 0, 10)), s.Gap(8),
			s.Align(s.Center), s.Radius(rad.Pill),
			s.Background(osDaylight),
			s.BorderWidth(1), s.BorderColor(osRGBA(0x0a, 0x23, 0x50, 0x10)),
			s.Cursor(s.CursorPointer),
		).Label(text).OnClick(func() {
			if !ok && onFix != nil {
				onFix()
			}
		}).Children(func() {
			ui.Box().Style(s.Width(18), s.Height(18), s.Radius(9), s.Align(s.Center), s.Justify(s.Center), s.Background(iconBg)).AccessHidden(true).Children(func() {
				ui.Icon(iconSVG).Style(s.Width(11), s.Height(11), s.TextColor(osOnLight))
			})
			ui.Text(text).Style(s.FontSize(osTypeLabel), s.FontWeight(s.Semibold), s.TextColor(osOnLight), s.NoWrap(true))
		})
	}

	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Padding(s.Pad(72, 40, 28, osSetupContentIndent)),
		s.Justify(s.SpaceBetween),
	).Children(func() {
		// Top 72px brand icon + up to 4 #eef6ff daylight summary chips.
		ui.Column().Style(s.Gap(24), s.Align(s.Start)).Children(func() {
			renderOpenskyAppIcon(72, 18)
			ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(10)).Children(func() {
				voiceText := oc.ReadyChipVoice
				if !voiceOK {
					voiceText = oc.ReadyChipVoiceOff
				}
				renderChip(voiceOK, voiceText, func() { state.Step.Set(control.OnboardingStepMic) })
				aiText := aiLabel
				if !aiOK {
					aiText = oc.ReadyChipAIOff
				}
				renderChip(aiOK, aiText, func() { state.Step.Set(control.OnboardingStepProviderSetup) })
				screenText := oc.ReadyChipScreen
				if !screenOK {
					screenText = oc.ReadyChipScreenOff
				}
				renderChip(screenOK, screenText, func() { state.Step.Set(control.OnboardingStepPermissions) })
				renderChip(true, shortcutLbl, func() { state.Step.Set(control.OnboardingStepShortcut) })
			})
		})

		// Bottom daylight section: #0a2350 headline, #2b4a76 lead, Open at login switch (default off), #1763e6 accent CTA.
		ui.Column().Style(s.Gap(20), s.Width(s.Fill)).Children(func() {
			ui.Column().Style(s.Gap(8), s.Align(s.Start)).Children(func() {
				ui.Text(oc.ReadyTitle).Style(s.FontSize(osTypeDisplay), s.FontWeight(700), s.TextColor(osOnLight), s.LetterSpacing(-0.8))
				ui.Text(fmt.Sprintf(oc.ReadySubFmt, terms.ShortcutLong)).Style(
					s.FontSize(osTypeLead), s.LineHeight(1.4), s.TextColor(osOnLight2), s.MaxWidth(480),
				)
			})
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(18)).Children(func() {
				// Subtle light back circle readable over daylight cloud sea.
				ui.Row().Style(
					s.Width(38), s.Height(38), s.Radius(999),
					s.Align(s.Center), s.Justify(s.Center),
					s.Background(osRGBA(0x0a, 0x23, 0x50, 0x14)),
					s.Cursor(s.CursorPointer),
				).Label(oc.Back).OnClick(func() {
					if state.OnBack != nil {
						state.OnBack()
					}
					if state.Step.Peek() == control.OnboardingStepComplete {
						state.Step.Set(control.OnboardingStepPractice)
					}
				}).Children(func() {
					ui.Icon(iconOSBack).Style(s.Width(17), s.Height(17), s.TextColor(osOnLight))
				})
				ui.Spacer()
				ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
					ui.Switch(state.OpenAtLogin, "").Label(oc.ReadyOpenAtLogin).OnChange(func() {
						if state.OnOpenAtLoginChange != nil {
							state.OnOpenAtLoginChange(state.OpenAtLogin.Get())
						}
					})
					ui.Text(oc.ReadyOpenAtLogin).Style(s.FontSize(osTypeLabel), s.FontWeight(s.Medium), s.TextColor(osOnLight), s.NoWrap(true))
				})
				ui.Row().Style(styleOpenskyAccentBtn, s.Radius(rad.Pill)).Label(oc.ReadyStartBtn).OnClick(func() {
					if state.OnFinish != nil {
						state.OnFinish()
					}
				}).Children(func() {
					ui.Text(oc.ReadyStartBtn).Style(s.FontSize(osTypeBody), s.FontWeight(s.Semibold), s.TextColor(osText), s.NoWrap(true))
				})
			})
		})
	})
}
