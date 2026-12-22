package control

import (
	"slices"
	"strings"
	"time"
)

const (
	// OnboardingSchemaVersion is the persisted schema version for onboarding.json.
	OnboardingSchemaVersion = 1

	// MaxAutoTCCRestarts caps automatic macOS Screen Recording relaunches to 1 so an ungranted
	// or denied TCC state can NEVER enter an infinite relaunch loop (Pi P1-4).
	MaxAutoTCCRestarts = 1

	// DefaultTCCRestartExpiry bounds how long a pending TCC restart marker remains valid.
	DefaultTCCRestartExpiry = 15 * time.Minute
)

// OnboardingStep represents Opensky's 8-step climbing onboarding wizard flow.
// Voice (Mic -> VoiceTry) precedes AI selection (ProviderSetup), and Permissions is skipped on Windows.
type OnboardingStep string

const (
	OnboardingStepWelcome       OnboardingStep = "welcome"
	OnboardingStepMic           OnboardingStep = "mic"
	OnboardingStepVoiceTry      OnboardingStep = "voice_try"
	OnboardingStepProviderSetup OnboardingStep = "provider_setup"
	OnboardingStepPermissions   OnboardingStep = "permissions"
	OnboardingStepShortcut      OnboardingStep = "shortcut"
	OnboardingStepPractice      OnboardingStep = "practice"
	OnboardingStepComplete      OnboardingStep = "complete"
)

// PermissionSnapshot carries normalized permission statuses (Screen Recording, Accessibility, and optional Mic).
type PermissionSnapshot struct {
	ScreenRecording string `json:"screen_recording"`
	Accessibility   string `json:"accessibility,omitempty"`
	Microphone      string `json:"microphone"`
}

// ScreenGranted reports whether Screen Recording is explicitly authorized or ungated on this OS.
func (p PermissionSnapshot) ScreenGranted() bool {
	s := strings.ToLower(strings.TrimSpace(p.ScreenRecording))
	return s == "granted" || s == "not_required"
}

// ClickAndTypeGranted reports whether Accessibility / click-and-type control is explicitly authorized or ungated on this OS.
func (p PermissionSnapshot) ClickAndTypeGranted() bool {
	s := strings.ToLower(strings.TrimSpace(p.Accessibility))
	return s == "granted" || s == "not_required"
}

// MicGranted reports whether Microphone is explicitly authorized or ungated on this OS.
func (p PermissionSnapshot) MicGranted() bool {
	s := strings.ToLower(strings.TrimSpace(p.Microphone))
	return s == "granted" || s == "not_required"
}

// OnboardingFunnel tracks purely local, zero-PII activation counters.
type OnboardingFunnel struct {
	ShownCount           uint64 `json:"shown_count"`
	StepTransitions      uint64 `json:"step_transitions"`
	ScreenPromptClicks   uint64 `json:"screen_prompt_clicks"`
	MicPromptClicks      uint64 `json:"mic_prompt_clicks"`
	TCCRestartsInitiated uint64 `json:"tcc_restarts_initiated"`
	ProviderSkippedCount uint64 `json:"provider_skipped_count"`
	SandboxAttempts      uint64 `json:"sandbox_attempts"`
	SandboxPasses        uint64 `json:"sandbox_passes"`
	CompletedCount       uint64 `json:"completed_count"`
}

// OnboardingState is the pure-Go, zero-PII, JSON-serializable state of the onboarding wizard.
// Disk I/O lives exclusively in internal/config/onboarding_store.go.
type OnboardingState struct {
	SchemaVersion             int              `json:"schema_version"`
	Step                      OnboardingStep   `json:"step"`
	Completed                 bool             `json:"completed"`
	ProviderSkipped           bool             `json:"provider_skipped"`
	PendingTCCRestart         bool             `json:"pending_tcc_restart"`
	TCCRestartCount           int              `json:"tcc_restart_count"`
	TCCRestartRequestedAtUnix int64            `json:"tcc_restart_requested_at_unix,omitempty"`
	CompletedSandboxes        []string         `json:"completed_sandboxes"`
	PracticeTasksDone         [3]bool          `json:"practice_tasks_done,omitempty"`
	PracticeTaskIDs           []string         `json:"practice_task_ids,omitempty"`
	Funnel                    OnboardingFunnel `json:"funnel"`
}

// DefaultOnboardingState returns a fresh initial onboarding state starting at Welcome.
func DefaultOnboardingState() OnboardingState {
	return OnboardingState{
		SchemaVersion:      OnboardingSchemaVersion,
		Step:               OnboardingStepWelcome,
		CompletedSandboxes: []string{},
	}
}

// Clone returns a deep copy of OnboardingState.
func (s OnboardingState) Clone() OnboardingState {
	out := s
	if s.CompletedSandboxes == nil {
		out.CompletedSandboxes = []string{}
	} else {
		out.CompletedSandboxes = slices.Clone(s.CompletedSandboxes)
	}
	if s.PracticeTaskIDs != nil {
		out.PracticeTaskIDs = slices.Clone(s.PracticeTaskIDs)
	}
	return out
}

// ValidOnboardingStep reports whether step is one of the 8 known Opensky onboarding steps.
func ValidOnboardingStep(step OnboardingStep) bool {
	switch step {
	case OnboardingStepWelcome,
		OnboardingStepMic,
		OnboardingStepVoiceTry,
		OnboardingStepProviderSetup,
		OnboardingStepPermissions,
		OnboardingStepShortcut,
		OnboardingStepPractice,
		OnboardingStepComplete:
		return true
	default:
		return false
	}
}

// StepAltitude returns the normalized [0.0, 1.0] sky altitude for the Opensky altimeter rail.
func StepAltitude(step OnboardingStep) float64 {
	switch step {
	case OnboardingStepWelcome:
		return 0.00
	case OnboardingStepMic:
		return 0.14
	case OnboardingStepVoiceTry:
		return 0.28
	case OnboardingStepProviderSetup:
		return 0.45
	case OnboardingStepPermissions:
		return 0.62
	case OnboardingStepShortcut:
		return 0.78
	case OnboardingStepPractice:
		return 0.90
	case OnboardingStepComplete:
		return 1.00
	default:
		return 0.00
	}
}

// OnboardingStepPosition returns the 1-indexed (current, total) display position for step on goos.
// Windows skips OnboardingStepPermissions, yielding 7 steps instead of 8.
func OnboardingStepPosition(step OnboardingStep, goos string) (current, total int) {
	isWin := strings.EqualFold(strings.TrimSpace(goos), "windows")
	if isWin {
		switch step {
		case OnboardingStepWelcome:
			return 1, 7
		case OnboardingStepMic:
			return 2, 7
		case OnboardingStepVoiceTry:
			return 3, 7
		case OnboardingStepProviderSetup, OnboardingStepPermissions:
			return 4, 7
		case OnboardingStepShortcut:
			return 5, 7
		case OnboardingStepPractice:
			return 6, 7
		case OnboardingStepComplete:
			return 7, 7
		default:
			return 1, 7
		}
	}
	switch step {
	case OnboardingStepWelcome:
		return 1, 8
	case OnboardingStepMic:
		return 2, 8
	case OnboardingStepVoiceTry:
		return 3, 8
	case OnboardingStepProviderSetup:
		return 4, 8
	case OnboardingStepPermissions:
		return 5, 8
	case OnboardingStepShortcut:
		return 6, 8
	case OnboardingStepPractice:
		return 7, 8
	case OnboardingStepComplete:
		return 8, 8
	default:
		return 1, 8
	}
}

// OnboardingMachine is a pure-Go state machine governing the 8-step Opensky onboarding sequence,
// bounded macOS TCC restart recovery, and practice task completion tracking.
type OnboardingMachine struct {
	state  OnboardingState
	goos   string
	expiry time.Duration
	nowFn  func() time.Time
}

// NewOnboardingMachine creates a pure-Go OnboardingMachine from initial state (normalized safely).
func NewOnboardingMachine(initial OnboardingState, nowFn func() time.Time) *OnboardingMachine {
	return NewOnboardingMachineForOS(initial, "", nowFn)
}

// NewOnboardingMachineForOS creates an OS-aware OnboardingMachine (skipping Permissions on Windows).
func NewOnboardingMachineForOS(initial OnboardingState, goos string, nowFn func() time.Time) *OnboardingMachine {
	if nowFn == nil {
		nowFn = time.Now
	}
	st := initial.Clone()
	if st.SchemaVersion != OnboardingSchemaVersion || !ValidOnboardingStep(st.Step) {
		st = DefaultOnboardingState()
	}
	if st.TCCRestartCount < 0 {
		st.TCCRestartCount = 0
	}
	normOS := strings.ToLower(strings.TrimSpace(goos))
	if normOS == "windows" && st.Step == OnboardingStepPermissions {
		st.Step = OnboardingStepShortcut
	}
	return &OnboardingMachine{
		state:  st,
		goos:   normOS,
		expiry: DefaultTCCRestartExpiry,
		nowFn:  nowFn,
	}
}

// State returns a deep copy of the current onboarding state.
func (m *OnboardingMachine) State() OnboardingState {
	return m.state.Clone()
}

// MarkShown records that the onboarding surface was presented to the user.
func (m *OnboardingMachine) MarkShown() {
	m.state.Funnel.ShownCount++
}

// AdvanceFromWelcome moves from Welcome to Mic (Opensky puts voice before AI).
func (m *OnboardingMachine) AdvanceFromWelcome() OnboardingStep {
	if m.state.Step == OnboardingStepWelcome {
		m.state.Step = OnboardingStepMic
		m.state.Funnel.StepTransitions++
	}
	return m.state.Step
}

// AdvanceFromMic moves from Mic to VoiceTry (or directly to ProviderSetup when skipped).
func (m *OnboardingMachine) AdvanceFromMic(skipped bool) OnboardingStep {
	if m.state.Step == OnboardingStepMic {
		if skipped {
			m.state.Step = OnboardingStepProviderSetup
		} else {
			m.state.Step = OnboardingStepVoiceTry
		}
		m.state.Funnel.StepTransitions++
	}
	return m.state.Step
}

// AdvanceFromVoiceTry moves from VoiceTry to ProviderSetup ("Choose your AI").
func (m *OnboardingMachine) AdvanceFromVoiceTry(heard bool) OnboardingStep {
	_ = heard
	if m.state.Step == OnboardingStepVoiceTry {
		m.state.Step = OnboardingStepProviderSetup
		m.state.Funnel.StepTransitions++
	}
	return m.state.Step
}

// AdvanceFromShortcut moves from Shortcut to Practice.
func (m *OnboardingMachine) AdvanceFromShortcut() OnboardingStep {
	if m.state.Step == OnboardingStepShortcut {
		m.state.Step = OnboardingStepPractice
		m.state.Funnel.StepTransitions++
	}
	return m.state.Step
}

// AdvanceForOS advances the current step according to Opensky's 8-step sequence,
// automatically skipping OnboardingStepPermissions on Windows.
func (m *OnboardingMachine) AdvanceForOS(goos string) OnboardingStep {
	osName := strings.ToLower(strings.TrimSpace(goos))
	if osName == "" {
		osName = m.goos
	}
	switch m.state.Step {
	case OnboardingStepWelcome:
		m.state.Step = OnboardingStepMic
		m.state.Funnel.StepTransitions++
	case OnboardingStepMic:
		m.state.Step = OnboardingStepVoiceTry
		m.state.Funnel.StepTransitions++
	case OnboardingStepVoiceTry:
		m.state.Step = OnboardingStepProviderSetup
		m.state.Funnel.StepTransitions++
	case OnboardingStepProviderSetup:
		if osName == "windows" {
			m.state.Step = OnboardingStepShortcut
		} else {
			m.state.Step = OnboardingStepPermissions
		}
		m.state.Funnel.StepTransitions++
	case OnboardingStepPermissions:
		m.state.Step = OnboardingStepShortcut
		m.state.Funnel.StepTransitions++
	case OnboardingStepShortcut:
		m.state.Step = OnboardingStepPractice
		m.state.Funnel.StepTransitions++
	case OnboardingStepPractice:
		m.state.Step = OnboardingStepComplete
		m.state.Completed = true
		m.state.Funnel.CompletedCount++
		m.state.Funnel.StepTransitions++
	}
	return m.state.Step
}

// SetPracticeTaskDone persists completion of one of the 3 real-desktop practice tasks (0..2).
func (m *OnboardingMachine) SetPracticeTaskDone(index int, done bool) {
	if index < 0 || index >= len(m.state.PracticeTasksDone) {
		return
	}
	m.state.PracticeTasksDone[index] = done
	id := practiceTaskIDForIndex(index)
	if id == "" {
		return
	}
	if done {
		if !slices.Contains(m.state.PracticeTaskIDs, id) {
			m.state.PracticeTaskIDs = append(m.state.PracticeTaskIDs, id)
			slices.Sort(m.state.PracticeTaskIDs)
		}
	} else {
		m.state.PracticeTaskIDs = slices.DeleteFunc(m.state.PracticeTaskIDs, func(v string) bool { return v == id })
	}
}

// PracticeTasksCompleted reports how many of the 3 practice tasks are done.
func (m *OnboardingMachine) PracticeTasksCompleted() int {
	n := 0
	for _, done := range m.state.PracticeTasksDone {
		if done {
			n++
		}
	}
	return n
}

func practiceTaskIDForIndex(index int) string {
	switch index {
	case 0:
		return "dark_mode"
	case 1:
		return "text_bigger"
	case 2:
		return "screenshots_folder"
	default:
		return ""
	}
}

// RecordScreenPermissionPrompt records a user-initiated click to request/open Screen Recording settings.
func (m *OnboardingMachine) RecordScreenPermissionPrompt() {
	m.state.Funnel.ScreenPromptClicks++
}

// RecordMicPermissionPrompt records a user-initiated click to request/open Microphone settings.
func (m *OnboardingMachine) RecordMicPermissionPrompt() {
	m.state.Funnel.MicPromptClicks++
}

// BeginTCCRestart prepares persisted state BEFORE invoking mygo.App.Relaunch("--after-tcc-restart").
// Hard invariants:
//   - Only permitted on darwin; returns allowed=false on non-darwin.
//   - Hard-capped at MaxAutoTCCRestarts (1) to prevent infinite restart loops when permission remains denied.
//   - Caller MUST atomically persist m.State() to onboarding.json BEFORE calling App.Relaunch,
//     and invoke RollbackState(prevState) if persistence fails so the retry quota is not lost (Pi P2-6).
func (m *OnboardingMachine) BeginTCCRestart(goos string) (allowed bool, issue *Issue) {
	if strings.ToLower(strings.TrimSpace(goos)) != "darwin" {
		return false, nil
	}
	if m.state.TCCRestartCount >= MaxAutoTCCRestarts {
		iss := NewIssue(IssueScreenPermissionRequired)
		return false, &iss
	}
	m.state.Step = OnboardingStepPermissions
	m.state.PendingTCCRestart = true
	m.state.TCCRestartCount++
	m.state.TCCRestartRequestedAtUnix = m.nowFn().UTC().Unix()
	m.state.Funnel.TCCRestartsInitiated++
	return true, nil
}

// BeginManualTCCRestart prepares persisted state for an explicit user-clicked "Restart to Apply"
// action on macOS. Unlike BeginTCCRestart (which caps automated relaunch prompts at MaxAutoTCCRestarts),
// an explicit user button click is never permanently locked out if the user restarted before toggling
// the System Settings switch and now wants to apply the granted permission (Audit P0-1, P1-2).
func (m *OnboardingMachine) BeginManualTCCRestart(goos string) bool {
	if strings.ToLower(strings.TrimSpace(goos)) != "darwin" {
		return false
	}
	m.state.Step = OnboardingStepPermissions
	m.state.PendingTCCRestart = true
	m.state.TCCRestartCount++
	m.state.TCCRestartRequestedAtUnix = m.nowFn().UTC().Unix()
	m.state.Funnel.TCCRestartsInitiated++
	return true
}

// GoBack transitions cleanly to the previous onboarding step when possible.
func (m *OnboardingMachine) GoBack() OnboardingStep {
	switch m.state.Step {
	case OnboardingStepMic:
		m.state.Step = OnboardingStepWelcome
		m.state.Funnel.StepTransitions++
	case OnboardingStepVoiceTry:
		m.state.Step = OnboardingStepMic
		m.state.Funnel.StepTransitions++
	case OnboardingStepProviderSetup:
		m.state.Step = OnboardingStepVoiceTry
		m.state.Funnel.StepTransitions++
	case OnboardingStepPermissions:
		m.state.Step = OnboardingStepProviderSetup
		m.state.Funnel.StepTransitions++
	case OnboardingStepShortcut:
		if m.goos == "windows" {
			m.state.Step = OnboardingStepProviderSetup
		} else {
			m.state.Step = OnboardingStepPermissions
		}
		m.state.Funnel.StepTransitions++
	case OnboardingStepPractice:
		m.state.Step = OnboardingStepShortcut
		m.state.Funnel.StepTransitions++
	case OnboardingStepComplete:
		m.state.Step = OnboardingStepPractice
		m.state.Funnel.StepTransitions++
	}
	return m.state.Step
}

// RollbackState restores a previously captured state snapshot (e.g. when atomic persistence fails).
func (m *OnboardingMachine) RollbackState(prev OnboardingState) {
	m.state = prev.Clone()
}

// ApplyStartupResume reconciles persisted TCC restart state with the CLI --after-tcc-restart flag
// and an authoritative CheckM1Permission snapshot.
// Hard security invariants (Pi P1-4):
//   - Non-darwin platforms strictly ignore afterTCCFlag and clear any stale PendingTCCRestart.
//   - afterTCCFlag ONLY selects UI resume positioning; it NEVER grants or infers Screen Recording access.
//   - PendingTCCRestart is consumed (cleared) immediately on startup so stale flags cannot replay.
//   - Expired markers (> DefaultTCCRestartExpiry) are cleared cleanly without granting anything.
func (m *OnboardingMachine) ApplyStartupResume(goos string, afterTCCFlag bool, perms PermissionSnapshot) (resumed bool, issue *Issue) {
	isDarwin := strings.ToLower(strings.TrimSpace(goos)) == "darwin"
	wasPending := m.state.PendingTCCRestart
	reqUnix := m.state.TCCRestartRequestedAtUnix

	// Always consume pending restart marker on startup (idempotent consumption).
	m.state.PendingTCCRestart = false
	m.state.TCCRestartRequestedAtUnix = 0

	if !isDarwin {
		return false, nil
	}

	if !afterTCCFlag && !wasPending {
		return false, nil
	}

	// Reject expired pending restart markers cleanly.
	if wasPending && reqUnix > 0 {
		age := m.nowFn().UTC().Sub(time.Unix(reqUnix, 0).UTC())
		if age < 0 || age > m.expiry {
			if !afterTCCFlag {
				return false, nil
			}
		}
	}

	// Sole authority for permission status is perms (from CheckM1Permission), NEVER afterTCCFlag!
	if perms.ScreenGranted() {
		// Resume at Shortcut ONLY when coming from Permissions — never skip Mic or VoiceTry.
		if m.state.Step == OnboardingStepPermissions {
			m.state.Step = OnboardingStepShortcut
			m.state.Funnel.StepTransitions++
		} else if m.state.Step == OnboardingStepWelcome {
			m.state.Step = OnboardingStepPermissions
			m.state.Funnel.StepTransitions++
		}
		return true, nil
	}

	// Still not granted after restart: stay on Permissions (never skip Mic/VoiceTry unless restarting from TCC).
	m.state.Step = OnboardingStepPermissions
	iss := NewIssue(IssueScreenPermissionRequired)
	return true, &iss
}

// AdvanceFromPermissions checks authoritative permissions (Screen Recording + optional Mic).
//   - If allowOfflineSkip is true, allows advancing straight to Shortcut without Screen Recording.
//   - If Screen Recording is denied/not_determined, stays on Permissions and returns IssueScreenPermissionRequired
//     (or IssueScreenPermissionRestartNeeded on darwin when userGuidedToSettings && TCCRestartCount < MaxAutoTCCRestarts).
//   - Microphone denial NEVER blocks onboarding; it returns ok=true with an advisory IssueMicPermissionDenied.
func (m *OnboardingMachine) AdvanceFromPermissions(
	goos string,
	perms PermissionSnapshot,
	userGuidedToSettings bool,
	allowOfflineSkip bool,
) (ok bool, advisory *Issue) {
	if allowOfflineSkip {
		m.state.Step = OnboardingStepShortcut
		m.state.Funnel.StepTransitions++
		return true, nil
	}
	if !perms.ScreenGranted() {
		if strings.ToLower(strings.TrimSpace(goos)) == "darwin" && userGuidedToSettings && m.state.TCCRestartCount < MaxAutoTCCRestarts {
			iss := NewIssue(IssueScreenPermissionRestartNeeded)
			return false, &iss
		}
		iss := NewIssue(IssueScreenPermissionRequired)
		return false, &iss
	}

	m.state.Step = OnboardingStepShortcut
	m.state.Funnel.StepTransitions++
	if !perms.MicGranted() {
		iss := NewIssue(IssueMicPermissionDenied)
		return true, &iss
	}
	return true, nil
}

// AdvanceFromProviderSetup progresses from ProviderSetup to Permissions (or Shortcut on Windows).
func (m *OnboardingMachine) AdvanceFromProviderSetup(skipped bool) OnboardingStep {
	return m.AdvanceFromProviderSetupForOS(skipped, m.goos)
}

// AdvanceFromProviderSetupForOS progresses from ProviderSetup to Permissions, skipping directly
// to Shortcut when goos is "windows".
func (m *OnboardingMachine) AdvanceFromProviderSetupForOS(skipped bool, goos string) OnboardingStep {
	m.state.ProviderSkipped = skipped
	if skipped {
		m.state.Funnel.ProviderSkippedCount++
	}
	if strings.EqualFold(strings.TrimSpace(goos), "windows") {
		m.state.Step = OnboardingStepShortcut
	} else {
		m.state.Step = OnboardingStepPermissions
	}
	m.state.Funnel.StepTransitions++
	return m.state.Step
}

// RecordSandboxResult tracks deterministic completion of an offline sandbox exercise.
func (m *OnboardingMachine) RecordSandboxResult(sandboxID string, passed bool) {
	id := strings.TrimSpace(sandboxID)
	if id == "" {
		return
	}
	m.state.Funnel.SandboxAttempts++
	if passed {
		m.state.Funnel.SandboxPasses++
		if !slices.Contains(m.state.CompletedSandboxes, id) {
			m.state.CompletedSandboxes = append(m.state.CompletedSandboxes, id)
			slices.Sort(m.state.CompletedSandboxes)
		}
	}
}

// Finish marks onboarding completed and advances to OnboardingStepComplete.
func (m *OnboardingMachine) Finish() OnboardingState {
	m.state.Step = OnboardingStepComplete
	m.state.Completed = true
	m.state.PendingTCCRestart = false
	m.state.TCCRestartRequestedAtUnix = 0
	m.state.Funnel.CompletedCount++
	m.state.Funnel.StepTransitions++
	return m.state.Clone()
}

// Reset restores onboarding back to Welcome while preserving zero-PII cumulative funnel stats.
func (m *OnboardingMachine) Reset() OnboardingState {
	funnel := m.state.Funnel
	m.state = DefaultOnboardingState()
	m.state.Funnel = funnel
	return m.state.Clone()
}
