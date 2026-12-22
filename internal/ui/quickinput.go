package ui

import (
	"fmt"
	"math"
	"runtime"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/web-casa/divemakeup/internal/buildflags"
	"github.com/web-casa/divemakeup/internal/control"
)

const (
	islandSheetCompactWidth   = osBarTypingWidth // 320px exact Opensky v0.9.9 Typing Bar (bar-typing.jpg)
	islandSheetExecBadgeWidth = osSheetWidth     // 352px max unified sheet width
	islandSheetExpandedWidth  = osSheetWidth     // 352px exact Opensky v0.9.9 Sheet width (settings.jpg / bar-reply.jpg)
	islandSheetBarHeight      = osBarHeight      // 42px exact Opensky v0.9.9 Bar height
	islandSheetPadV           = 0                // Pixel-flush Night-Blue single object
	islandSheetPermStripH     = 112
	islandSheetNoAICardH      = 144
	islandSheetRecoveryCardH  = 152
	islandSheetReplyMinH      = 92
	islandSheetReplyMaxH      = osBarHeight + osReplyMaxHeight + 24 // 42px Bar + <=262px scrollable body + padding
	islandSheetOuterGap       = 0
	islandSheetReplyChromeH   = osBarHeight + 20
	islandSheetReplyMaxDrawH  = osReplyMaxHeight
)

// IslandSheetMode selects the active drawer panel inside the single-object Night-Blue Bar & Sheet.
type IslandSheetMode int

const (
	IslandModePrompt IslandSheetMode = iota
	IslandModeReply
	IslandModeSettings
)

type replyParagraphItem struct {
	Index int
	Text  string
}

type islandSizePair struct {
	w, h int
}

var iconIslandArrowUp = osSVGArrowUp

// QuickInputState holds reactive state for the unified Night-Blue single-object Bar & Sheet.
type QuickInputState struct {
	Lang                *ui.Signal[Language]
	Theme               *ui.Signal[ThemeMode]
	Draft               *ui.Signal[string]
	ErrorText           *ui.Signal[string]
	Mode                *ui.Signal[IslandSheetMode]
	Busy                *ui.Signal[bool]
	Listening           *ui.Signal[bool]
	VoiceConnecting     *ui.Signal[bool]
	VoiceTranscribing   *ui.Signal[bool]
	MicRMS              *ui.Signal[float32]
	StatusHint          *ui.Signal[string]
	ActionHintLabel     *ui.Signal[string]
	OnActionHint        func()
	AINotConnected      *ui.Signal[bool]
	OnConnectAI         func()
	OnOpenPractice      func()
	PlaceholderOverride *ui.Signal[string]
	ReplyParagraphs     *ui.Signal[[]string]
	LastSubmittedText   *ui.Signal[string]
	ExecMode            *ui.Signal[bool]
	ApprovalTier        *ui.Signal[string]
	LauncherConnected   *ui.Signal[bool]
	ExecPermNeeded      *ui.Signal[string]
	// Opensky v0.9.9 11-state Bar + recovery card signals.
	WorkingStageText       *ui.Signal[string]
	RecordingActive        *ui.Signal[bool]
	RecordingElapsedSec    *ui.Signal[int]
	RecordingTotalSec      *ui.Signal[int]
	PausedTakeover         *ui.Signal[bool]
	WaitingForUser         *ui.Signal[bool]
	MissedUtterance        *ui.Signal[bool]
	NumbersActive          *ui.Signal[bool]
	LearningSteps          *ui.Signal[int]
	DoneNotice             *ui.Signal[string]
	RecoveryCard           *ui.Signal[*OSRecoveryCard]
	Hovered                *ui.Signal[bool]
	ScrollMem              *control.ScrollMemory
	QuickSettings          *QuickSettingsState
	EscCtrl                *TwoStageEscController
	OnSubmit               func(text string)
	OnOpenskyCommand       func(cmd control.ParsedOpenskyCommand) (handled bool, feedback string)
	OnCarryOn              func()
	OnDraftNonEmpty        func()
	OnStop                 func()
	OnToggleMic            func()
	OnCancelMic            func()
	OnQuickToggleExec      func()
	OnOpenExecPermSettings func(target string)
	OnRetryEnableExec      func()
	OnDismissExecPerm      func()
	OnLocalCommand         func(LocalCommandAction) bool
	OnDesiredSize          func(w, h int)
	OnClose                func()
	OnHideBar              func()
	OnContext              func(ctx *ui.Context)
	focusInputFn           func()
	lastNonSettings        IslandSheetMode
}

// FocusInput explicitly restores keyboard element focus to the QuickInput text field on its UI thread.
func (st *QuickInputState) FocusInput() {
	if st != nil && st.focusInputFn != nil {
		st.focusInputFn()
	}
}

// NewQuickInputState initializes QuickInputState with its own language signal.
func NewQuickInputState(lang Language) *QuickInputState {
	return NewQuickInputStateWithLang(ui.NewSignal(lang))
}

// NewQuickInputStateWithLang creates QuickInputState sharing the application language Signal.
func NewQuickInputStateWithLang(langSig *ui.Signal[Language]) *QuickInputState {
	if langSig == nil {
		langSig = ui.NewSignal(LangZH)
	}
	return &QuickInputState{
		Lang:                langSig,
		Theme:               ui.NewSignal(ThemeLight),
		Draft:               ui.NewSignal(""),
		ErrorText:           ui.NewSignal(""),
		Mode:                ui.NewSignal(IslandModePrompt),
		Busy:                ui.NewSignal(false),
		Listening:           ui.NewSignal(false),
		VoiceConnecting:     ui.NewSignal(false),
		VoiceTranscribing:   ui.NewSignal(false),
		MicRMS:              ui.NewSignal(float32(0)),
		StatusHint:          ui.NewSignal(""),
		ActionHintLabel:     ui.NewSignal(""),
		AINotConnected:      ui.NewSignal(false),
		PlaceholderOverride: ui.NewSignal(""),
		ReplyParagraphs:     ui.NewSignalFunc[[]string](nil, slices.Equal),
		LastSubmittedText:   ui.NewSignal(""),
		ExecMode:            ui.NewSignal(false),
		ApprovalTier:        ui.NewSignal("relaxed_safe"),
		LauncherConnected:   ui.NewSignal(false),
		ExecPermNeeded:      ui.NewSignal(""),
		WorkingStageText:    ui.NewSignal(""),
		RecordingActive:     ui.NewSignal(false),
		RecordingElapsedSec: ui.NewSignal(0),
		RecordingTotalSec:   ui.NewSignal(10),
		PausedTakeover:      ui.NewSignal(false),
		WaitingForUser:      ui.NewSignal(false),
		MissedUtterance:     ui.NewSignal(false),
		NumbersActive:       ui.NewSignal(false),
		LearningSteps:       ui.NewSignal(0),
		DoneNotice:          ui.NewSignal(""),
		RecoveryCard:        ui.NewSignal[*OSRecoveryCard](nil),
		Hovered:             ui.NewSignal(false),
		QuickSettings:       NewQuickSettingsStateWithLang(langSig),
		EscCtrl:             NewTwoStageEscController(nil),
		lastNonSettings:     IslandModePrompt,
	}
}

func splitReplyParagraphs(fullText string) []string {
	norm := strings.ReplaceAll(fullText, "\r\n", "\n")
	norm = strings.TrimSpace(norm)
	if norm == "" {
		return nil
	}
	rawParts := strings.Split(norm, "\n\n")
	out := make([]string, 0, len(rawParts))
	for _, part := range rawParts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// UpdateStreamingReply updates ReplyParagraphs from a streaming full reply string, preserving
// unchanged leading paragraph strings verbatim so keyed ui.For rendering keeps earlier paragraphs
// stable during scroll and text selection. It never yanks the user out of IslandModeSettings.
func (st *QuickInputState) UpdateStreamingReply(fullText string) {
	if st == nil || st.ReplyParagraphs == nil {
		return
	}
	next := splitReplyParagraphs(fullText)
	existing := st.ReplyParagraphs.Peek()
	if !slices.Equal(existing, next) {
		var merged []string
		if len(next) > 0 {
			merged = make([]string, len(next))
			for i, p := range next {
				if i < len(existing) && existing[i] == p {
					merged[i] = existing[i]
				} else {
					merged[i] = p
				}
			}
		}
		st.ReplyParagraphs.Set(merged)
	}
	if len(next) > 0 && st.Mode != nil && st.Mode.Peek() == IslandModePrompt {
		st.lastNonSettings = IslandModeReply
		st.Mode.Set(IslandModeReply)
	} else if len(next) == 0 && st.Mode != nil && st.Mode.Peek() == IslandModeReply {
		st.lastNonSettings = IslandModePrompt
		st.Mode.Set(IslandModePrompt)
	}
}

func isWideCJKOrFullwidth(r rune) bool {
	return unicode.Is(unicode.Han, r) ||
		unicode.Is(unicode.Hangul, r) ||
		unicode.Is(unicode.Hiragana, r) ||
		unicode.Is(unicode.Katakana, r) ||
		(r >= 0x3000 && r <= 0x303F) ||
		(r >= 0xFF00 && r <= 0xFFEF)
}

func estimateIslandReplyDrawerHeight(paras []string) int {
	const (
		drawerPadH   = 24
		safetyPadH   = 6
		lineHeightPx = 21
		paraGapPx    = 10
		latinUnits   = 42.0
	)
	minDrawerH := 48
	maxDrawerH := osReplyMaxHeight
	if len(paras) == 0 {
		return minDrawerH
	}
	totalLines := 0
	for _, p := range paras {
		for _, seg := range strings.Split(p, "\n") {
			seg = strings.TrimSpace(seg)
			if seg == "" {
				totalLines++
				continue
			}
			units := 0.0
			for _, r := range seg {
				if isWideCJKOrFullwidth(r) {
					units += 2.0
				} else {
					units += 1.0
				}
			}
			lines := int(math.Ceil(units / latinUnits))
			if lines < 1 {
				lines = 1
			}
			totalLines += lines
		}
	}
	gapH := (len(paras) - 1) * paraGapPx
	drawerH := drawerPadH + safetyPadH + totalLines*lineHeightPx + gapH
	if drawerH < minDrawerH {
		return minDrawerH
	}
	if drawerH > maxDrawerH {
		return maxDrawerH
	}
	return drawerH
}

// DesiredSize computes the exact tight Night-Blue Bar & Sheet size (320x42 Typing, 352px Sheet).
func (st *QuickInputState) DesiredSize() (int, int) {
	return st.desiredSize(true)
}

// DesiredSizePeek computes the same size using Peek() so non-reactive callers stay warning-free.
func (st *QuickInputState) DesiredSizePeek() (int, int) {
	return st.desiredSize(false)
}

func (st *QuickInputState) showExecModeBadge(reactive bool) bool {
	return false // Opensky v0.9.9: zero resting execution-mode badge clutter on Bar chrome
}

func (st *QuickInputState) hasExecPermNeeded(reactive bool) bool {
	if buildflags.DisableControlledExecution || st == nil || st.ExecPermNeeded == nil {
		return false
	}
	if reactive {
		return strings.TrimSpace(st.ExecPermNeeded.Get()) != ""
	}
	return strings.TrimSpace(st.ExecPermNeeded.Peek()) != ""
}

func (st *QuickInputState) desiredSize(reactive bool) (int, int) {
	if st == nil {
		return osBarTypingWidth, osBarHeight
	}
	getBool := func(sig *ui.Signal[bool]) bool {
		if sig == nil {
			return false
		}
		if reactive {
			return sig.Get()
		}
		return sig.Peek()
	}
	getStr := func(sig *ui.Signal[string]) string {
		if sig == nil {
			return ""
		}
		if reactive {
			return strings.TrimSpace(sig.Get())
		}
		return strings.TrimSpace(sig.Peek())
	}

	mode := IslandModePrompt
	if st.Mode != nil {
		if reactive {
			mode = st.Mode.Get()
		} else {
			mode = st.Mode.Peek()
		}
	}
	var paras []string
	if st.ReplyParagraphs != nil {
		if reactive {
			paras = st.ReplyParagraphs.Get()
		} else {
			paras = st.ReplyParagraphs.Peek()
		}
	}
	hasHint := getStr(st.StatusHint) != ""
	hasActionHint := getStr(st.ActionHintLabel) != ""
	hasErr := getStr(st.ErrorText) != ""
	noAI := getBool(st.AINotConnected)
	hasPermNeeded := st.hasExecPermNeeded(reactive)
	showTopPermStrip := hasPermNeeded && mode != IslandModeSettings
	showNoAICard := noAI && mode != IslandModeSettings
	var rec *OSRecoveryCard
	if st.RecoveryCard != nil {
		if reactive {
			rec = st.RecoveryCard.Get()
		} else {
			rec = st.RecoveryCard.Peek()
		}
	}
	showRecovery := rec != nil && mode != IslandModeSettings

	hasSheet := mode == IslandModeSettings || mode == IslandModeReply || showTopPermStrip || showNoAICard || showRecovery || hasHint || hasActionHint || hasErr
	w := osBarTypingWidth
	if hasSheet {
		w = osSheetWidth
	}
	h := osBarHeight

	switch mode {
	case IslandModeSettings:
		qsPage := QSRoot
		showExecPermRows := runtime.GOOS == "darwin"
		qsHasPermNeeded := false
		qsConfirmingFullAuto := false
		if st.QuickSettings != nil {
			showExecPermRows = st.QuickSettings.ShowExecPermRows
			if st.QuickSettings.Page != nil {
				if reactive {
					qsPage = st.QuickSettings.Page.Get()
				} else {
					qsPage = st.QuickSettings.Page.Peek()
				}
			}
			if !buildflags.DisableControlledExecution && st.QuickSettings.ExecPermNeeded != nil {
				qsHasPermNeeded = getStr(st.QuickSettings.ExecPermNeeded) != ""
			}
			if !buildflags.DisableControlledExecution && st.QuickSettings.ConfirmingFullAuto != nil {
				qsConfirmingFullAuto = getBool(st.QuickSettings.ConfirmingFullAuto)
			}
		}
		h = QuickSettingsDesiredHeightWithConfirm(qsPage, buildflags.DisableControlledExecution, showExecPermRows, qsHasPermNeeded, qsConfirmingFullAuto)
		if qsPage == QSRoot {
			h += osBarHeight // Root settings retains the top Bar row seamlessly inside the single sheet
		}
	case IslandModeReply:
		h += estimateIslandReplyDrawerHeight(paras)
	}
	if showRecovery {
		h += islandSheetRecoveryCardH
	} else if showNoAICard {
		h += islandSheetNoAICardH
	}
	if showTopPermStrip {
		h += islandSheetPermStripH
	}
	if hasHint || hasActionHint {
		h += 42
		if hasHint && hasActionHint {
			h += 32
		}
	}
	if hasErr {
		h += 36
	}
	return w, h
}

// QuickInputWindowOptions configures the frameless focusable Night-Blue Bar / Sheet window.
// Panel is false and DisableFocus is false so macOS/Windows delivers keyboard typing, CJK IME
// composition, Cmd/Ctrl+V, and Return reliably.
func QuickInputWindowOptions(state *QuickInputState) mygo.WindowOptions {
	lang := LangZH
	if state != nil && state.Lang != nil {
		lang = state.Lang.Get()
	}
	w, h := osBarTypingWidth, osBarHeight
	if state != nil {
		w, h = state.DesiredSizePeek()
	}
	return mygo.WindowOptions{
		Title:          copyFor(lang).InputTitle,
		Width:          w,
		Height:         h,
		UseContentSize: true,
		Frameless:      true,
		Transparent:    true,
		DisableShadow:  false,
		AlwaysOnTop:    true,
		Panel:          false,
		SkipTaskbar:    true,
		Hidden:         true,
		DisableResize:  true,
		Vibrancy:       mygo.VibrancyNone,
		CornerRadius:   0,
		Content:        ui.View(func() { RenderQuickInput(state) }),
	}
}

// IslandSheetWindowOptions configures the compact, pixel-flush focusable Night-Blue Bar & Sheet window.
func IslandSheetWindowOptions(state *QuickInputState) mygo.WindowOptions {
	return QuickInputWindowOptions(state)
}

var (
	quickInputDrawerShell = s.Of(
		s.Width(s.Fill),
		s.Background(osSurfaceTop),
		s.BorderWidth(1),
		s.BorderColor(osLine),
	)
	quickInputFieldStyle = s.Of(
		s.Grow(1),
		s.MinWidth(0),
		s.Padding(s.Pad(2, 0)),
		s.Background(s.Transparent),
		s.BorderWidth(0),
		s.FontSize(osFontLabel),
		s.TextColor(osText),
		s.PlaceholderColor(osText3),
	)
	quickInputErrPill = s.Of(
		s.Padding(s.Pad(6, 12)),
		s.Radius(8),
		s.Background(s.RGBA(0xff, 0x8d, 0x85, 0.14)),
		s.BorderWidth(1),
		s.BorderColor(s.RGBA(0xff, 0x8d, 0x85, 0.35)),
		s.FontSize(osFontCaption),
		s.FontWeight(s.Medium),
		s.TextColor(osStop),
	)
)

// parseBoldSegments splits inline **bold** answer segments (bar-reply.jpg) safely.
type osTextSegment struct {
	text string
	bold bool
}

func parseBoldSegments(line string) []osTextSegment {
	var out []osTextSegment
	rest := line
	for len(rest) > 0 {
		start := strings.Index(rest, "**")
		if start < 0 {
			out = append(out, osTextSegment{text: rest})
			break
		}
		if start > 0 {
			out = append(out, osTextSegment{text: rest[:start]})
		}
		after := rest[start+2:]
		end := strings.Index(after, "**")
		if end < 0 {
			out = append(out, osTextSegment{text: rest[start:]})
			break
		}
		if end > 0 {
			out = append(out, osTextSegment{text: after[:end], bold: true})
		}
		rest = after[end+2:]
	}
	return out
}

func renderOSFormattedParagraph(text string) {
	segs := parseBoldSegments(text)
	if len(segs) <= 1 && (len(segs) == 0 || !segs[0].bold) {
		ui.Text(text).Style(
			s.Width(s.Fill),
			s.FontSize(osFontLabel),
			s.TextColor(osText),
		)
		return
	}
	ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(0)).Children(func() {
		for _, seg := range segs {
			fw := s.Regular
			if seg.bold {
				fw = s.Bold
			}
			ui.Text(seg.text).Style(
				s.FontSize(osFontLabel),
				s.FontWeight(fw),
				s.TextColor(osText),
			)
		}
	})
}

func renderOSRecoveryCardView(rec *OSRecoveryCard, rad osRadiusSet) {
	if rec == nil {
		return
	}
	ui.Column().Style(
		s.Width(s.Fill),
		s.Padding(s.Pad(8, 16, 16, 16)),
		s.Gap(10),
	).Children(func() {
		if strings.TrimSpace(rec.Title) != "" {
			ui.Text(rec.Title).Style(
				s.FontSize(osFontHeading),
				s.FontWeight(s.Semibold),
				s.TextColor(osText),
			)
		}
		if strings.TrimSpace(rec.Body) != "" {
			ui.Text(rec.Body).Style(
				s.FontSize(osFontLabel),
				s.TextColor(osText2),
			)
		}
		ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Padding(s.Pad(4, 0, 0, 0))).Children(func() {
			if strings.TrimSpace(rec.SecondaryLabel) != "" {
				ui.Row().Style(
					s.Grow(1),
					s.Height(36),
					s.Radius(rad.Pill),
					s.Align(s.Center),
					s.Justify(s.Center),
					s.Background(osFill),
					s.Cursor(s.CursorPointer),
					s.Hover(s.Background(osFillHover)),
				).Label(rec.SecondaryLabel).OnClick(func() {
					if rec.OnSecondary != nil {
						rec.OnSecondary()
					}
				}).Children(func() {
					ui.Text(rec.SecondaryLabel).Style(s.FontSize(osFontLabel), s.FontWeight(s.Semibold), s.TextColor(osText), s.NoWrap(true))
				})
			}
			if strings.TrimSpace(rec.PrimaryLabel) != "" {
				ui.Row().Style(
					s.Grow(1),
					s.Height(36),
					s.Radius(rad.Pill),
					s.Align(s.Center),
					s.Justify(s.Center),
					s.Background(osPrimary),
					s.Shadow(osShadowPrimary),
					s.Cursor(s.CursorPointer),
					s.Pressed(s.Scale(0.97)),
				).Label(rec.PrimaryLabel).OnClick(func() {
					if rec.OnPrimary != nil {
						rec.OnPrimary()
					}
				}).Children(func() {
					ui.Text(rec.PrimaryLabel).Style(s.FontSize(osFontLabel), s.FontWeight(s.Semibold), s.TextColor(osOnLight), s.NoWrap(true))
				})
			}
		})
	})
}

// RenderQuickInput builds the unified Opensky v0.9.9 Night-Blue single-object Bar & Sheet
// (320x42 Typing, <=400x42 States, 352px Reply / 8-row Settings / Recovery cards).
func RenderQuickInput(state *QuickInputState) {
	ctx := ui.Current()
	mode := ThemeDark
	if state.Theme != nil {
		mode = state.Theme.Peek()
	}
	applyGlacierTheme(ctx, mode, true)
	if state.OnContext != nil {
		state.OnContext(ctx)
	}

	ui.Watch(func() islandSizePair {
		w, h := state.DesiredSize()
		return islandSizePair{w: w, h: h}
	}, func(next, _ islandSizePair) {
		if state.OnDesiredSize != nil {
			state.OnDesiredSize(next.w, next.h)
		}
	})

	// Type-to-Takeover: typing any character during Listening immediately stops mic and keeps the first char.
	ui.Watch(func() string {
		if state.Draft == nil {
			return ""
		}
		return state.Draft.Get()
	}, func(next, prev string) {
		if strings.TrimSpace(next) != "" && next != prev {
			if state.OnDraftNonEmpty != nil {
				state.OnDraftNonEmpty()
			}
			if state.MissedUtterance != nil && state.MissedUtterance.Peek() {
				state.MissedUtterance.Set(false)
			}
			listeningNow := state.Listening != nil && state.Listening.Peek()
			connectingNow := state.VoiceConnecting != nil && state.VoiceConnecting.Peek()
			if listeningNow || connectingNow {
				if state.Listening != nil {
					state.Listening.Set(false)
				}
				if state.VoiceConnecting != nil {
					state.VoiceConnecting.Set(false)
				}
				if state.OnCancelMic != nil {
					state.OnCancelMic()
				}
			}
		}
	})

	rad := osActiveRadii()
	barRad := osBarCornerRadius()

	submit := func() {
		raw := strings.TrimSpace(state.Draft.Get())
		if raw == "" {
			return
		}
		if state.ErrorText != nil {
			state.ErrorText.Set("")
		}
		if state.AINotConnected != nil {
			state.AINotConnected.Set(false)
		}
		if state.RecoveryCard != nil {
			state.RecoveryCard.Set(nil)
		}
		if state.MissedUtterance != nil {
			state.MissedUtterance.Set(false)
		}
		if state.DoneNotice != nil {
			state.DoneNotice.Set("")
		}

		// 1. Zero-LLM Opensky v0.9.9 built-in command parser (incl. local Numbers NUM-3/NUM-4 & Workflows).
		now := time.Now()
		if parsed, ok := control.ParseOpenskyCommandForOS(raw, "typing", runtime.GOOS, now, state.ScrollMem); ok {
			if state.OnOpenskyCommand != nil {
				handled, feedback := state.OnOpenskyCommand(parsed)
				if handled {
					state.Draft.Set("")
					if state.LastSubmittedText != nil {
						state.LastSubmittedText.Set("")
					}
					if strings.TrimSpace(feedback) != "" && state.StatusHint != nil {
						state.StatusHint.Set(feedback)
					}
					return
				}
				// Always consume invalid number commands locally — NEVER leak to cloud LLM (NUM-4)!
				if parsed.Op == "number_click" && parsed.InvalidNumber {
					state.Draft.Set("")
					if state.LastSubmittedText != nil {
						state.LastSubmittedText.Set("")
					}
					if state.StatusHint != nil {
						if strings.TrimSpace(feedback) != "" {
							state.StatusHint.Set(feedback)
						} else {
							state.StatusHint.Set(v078For(state.Lang.Get()).NumberBadgesExpiredOrEmptyHint)
						}
					}
					return
				}
			}
		}

		// 2. Existing M1-safe read-only local command check (LocalCmdOpenSandbox phrases removed per 2A).
		if cmd, ok := MatchLocalCommand(raw); ok && state.OnLocalCommand != nil {
			if state.OnLocalCommand(cmd) {
				state.Draft.Set("")
				if state.LastSubmittedText != nil {
					state.LastSubmittedText.Set("")
				}
				if state.StatusHint != nil && cmd != LocalCmdShowNumbers {
					state.StatusHint.Set(LocalCommandConfirmation(cmd, state.Lang.Get()))
				}
				return
			}
			hasErr := state.ErrorText != nil && strings.TrimSpace(state.ErrorText.Peek()) != ""
			hasHint := state.StatusHint != nil && strings.TrimSpace(state.StatusHint.Peek()) != ""
			if hasErr && state.StatusHint != nil {
				state.StatusHint.Set("")
			} else if !hasErr && !hasHint && state.StatusHint != nil {
				state.StatusHint.Set(v078For(state.Lang.Get()).LocalCommandUnavailableHint)
			}
			if state.LastSubmittedText != nil {
				state.LastSubmittedText.Set("")
			}
			state.Draft.Set("")
			return
		}

		if state.StatusHint != nil {
			state.StatusHint.Set("")
		}
		if state.ActionHintLabel != nil {
			state.ActionHintLabel.Set("")
		}
		if state.PlaceholderOverride != nil {
			state.PlaceholderOverride.Set("")
		}
		if state.LastSubmittedText != nil {
			state.LastSubmittedText.Set(raw)
		}
		state.Draft.Set("")
		if state.OnSubmit != nil {
			state.OnSubmit(raw)
		}
	}

	closeWin := func() {
		if state.StatusHint != nil {
			state.StatusHint.Set("")
		}
		if state.ActionHintLabel != nil {
			state.ActionHintLabel.Set("")
		}
		if state.ErrorText != nil {
			state.ErrorText.Set("")
		}
		if state.AINotConnected != nil {
			state.AINotConnected.Set(false)
		}
		if state.RecoveryCard != nil {
			state.RecoveryCard.Set(nil)
		}
		if state.OnClose != nil {
			state.OnClose()
		}
	}

	// 2-stage Esc: 1st Esc stops everything (mic/task/drawer); 2nd Esc within 1s hides Bar.
	handleEscape := func() {
		busy := state.Busy != nil && state.Busy.Get()
		listening := (state.Listening != nil && state.Listening.Peek()) || (state.VoiceConnecting != nil && state.VoiceConnecting.Peek())
		if listening && !busy {
			if state.Listening != nil {
				state.Listening.Set(false)
			}
			if state.VoiceConnecting != nil {
				state.VoiceConnecting.Set(false)
			}
			if state.OnCancelMic != nil {
				state.OnCancelMic()
			}
			if state.MicRMS != nil {
				state.MicRMS.Set(0)
			}
			// Arm Esc controller so a 2nd Esc within 1s hides the Bar.
			if state.EscCtrl != nil {
				state.EscCtrl.Arm()
			}
			return
		}
		drawerOpen := state.Mode != nil && state.Mode.Get() != IslandModePrompt
		if state.EscCtrl == nil {
			closeWin()
			return
		}
		switch state.EscCtrl.HandleEsc(busy, drawerOpen) {
		case EscActionEmergencyStop:
			if state.LastSubmittedText != nil {
				state.LastSubmittedText.Set("")
			}
			if state.OnStop != nil {
				state.OnStop()
			}
			if state.StatusHint != nil {
				state.StatusHint.Set(v070For(state.Lang.Get()).IslandEscStoppedHint)
			}
		case EscActionCloseDrawer:
			if state.QuickSettings != nil && state.QuickSettings.ConfirmingFullAuto != nil && state.QuickSettings.ConfirmingFullAuto.Peek() {
				state.QuickSettings.ConfirmingFullAuto.Set(false)
				state.QuickSettings.fullAutoGesture.reset()
				return
			}
			if state.Mode != nil {
				state.Mode.Set(IslandModePrompt)
			}
		case EscActionHideBar:
			if state.StatusHint != nil {
				state.StatusHint.Set("")
			}
			if state.OnHideBar != nil {
				if state.ErrorText != nil {
					state.ErrorText.Set("")
				}
				state.OnHideBar()
				return
			}
			closeWin()
		}
	}

	toggleSettings := func() {
		if state.Mode == nil {
			return
		}
		cur := state.Mode.Get()
		if cur == IslandModeSettings {
			next := state.lastNonSettings
			if next == IslandModeSettings {
				next = IslandModePrompt
			}
			if next == IslandModePrompt && state.ReplyParagraphs != nil && len(state.ReplyParagraphs.Peek()) > 0 {
				next = IslandModeReply
			}
			state.Mode.Set(next)
			return
		}
		state.lastNonSettings = cur
		if state.AINotConnected != nil {
			state.AINotConnected.Set(false)
		}
		if state.RecoveryCard != nil {
			state.RecoveryCard.Set(nil)
		}
		if state.QuickSettings != nil && state.QuickSettings.Page != nil {
			state.QuickSettings.Page.Set(QSRoot)
		}
		state.Mode.Set(IslandModeSettings)
	}

	isBusyFn := func() bool {
		return state.Busy != nil && state.Busy.Get()
	}
	isVoiceConnectingFn := func() bool {
		return state.VoiceConnecting != nil && state.VoiceConnecting.Get()
	}
	isVoiceTranscribingFn := func() bool {
		return state.VoiceTranscribing != nil && state.VoiceTranscribing.Get()
	}
	isListeningFn := func() bool {
		return (state.Listening != nil && state.Listening.Get()) || isVoiceConnectingFn()
	}
	isRecFn := func() bool {
		return state.RecordingActive != nil && state.RecordingActive.Get()
	}
	isPausedFn := func() bool {
		return state.PausedTakeover != nil && state.PausedTakeover.Get()
	}
	isWaitingFn := func() bool {
		return state.WaitingForUser != nil && state.WaitingForUser.Get()
	}
	isLearningFn := func() bool {
		return state.LearningSteps != nil && state.LearningSteps.Get() > 0
	}
	hasDraftFn := func() bool {
		return strings.TrimSpace(state.Draft.Get()) != ""
	}
	showStopCircleFn := func() bool {
		return isBusyFn() || isListeningFn() || isRecFn() || isWaitingFn() || isLearningFn()
	}
	actionSlotLabelFn := func() string {
		c := copyFor(state.Lang.Get())
		switch {
		case hasDraftFn() && !isBusyFn():
			return c.Submit
		case showStopCircleFn():
			return c.Stop
		case state.OnToggleMic != nil:
			return c.PTTIdle
		default:
			return c.Submit
		}
	}
	actionSlotClick := func() {
		switch {
		case hasDraftFn() && !isBusyFn():
			submit()
		case isBusyFn() || isRecFn() || isWaitingFn() || isLearningFn():
			if state.LastSubmittedText != nil {
				state.LastSubmittedText.Set("")
			}
			if state.OnStop != nil {
				state.OnStop()
			}
		case isVoiceConnectingFn() && state.OnCancelMic != nil:
			state.OnCancelMic()
			if state.VoiceConnecting != nil {
				state.VoiceConnecting.Set(false)
			}
		case isListeningFn() && state.OnToggleMic != nil:
			state.OnToggleMic()
		case state.OnToggleMic != nil:
			state.OnToggleMic()
		default:
			submit()
		}
	}
	placeholderFn := func() string {
		if state.PlaceholderOverride != nil {
			if override := strings.TrimSpace(state.PlaceholderOverride.Get()); override != "" {
				return override
			}
		}
		lang := state.Lang.Get()
		oc := osCopyFor(lang)
		if isVoiceConnectingFn() {
			return v0711Label(lang, "voice_preparing")
		}
		if isVoiceTranscribingFn() {
			return v0711Label(lang, "voice_transcribing")
		}
		if state.NumbersActive != nil && state.NumbersActive.Get() {
			return oc.NumbersPrompt
		}
		if state.MissedUtterance != nil && state.MissedUtterance.Get() {
			return oc.MissedTryAgain
		}
		if state.ReplyParagraphs != nil && len(state.ReplyParagraphs.Get()) > 0 {
			return oc.FollowUpPlaceholder
		}
		return oc.AskPlaceholder
	}
	gearLabelFn := func() string {
		if state.Mode != nil {
			m := state.Mode.Get()
			if m == IslandModeSettings || m == IslandModeReply {
				return osCopyFor(state.Lang.Get()).Close
			}
		}
		return v070For(state.Lang.Get()).IslandGearLabel
	}
	replyItemsFn := func() []replyParagraphItem {
		if state.ReplyParagraphs == nil {
			return nil
		}
		paras := state.ReplyParagraphs.Get()
		if len(paras) == 0 {
			return nil
		}
		out := make([]replyParagraphItem, len(paras))
		for i, p := range paras {
			out[i] = replyParagraphItem{Index: i, Text: p}
		}
		return out
	}

	promptEnterSubmit := func() {
		if state.Mode == nil || state.Mode.Peek() == IslandModePrompt || state.Mode.Peek() == IslandModeReply {
			submit()
		}
	}
	ui.Shortcut(0, ui.KeyEscape, handleEscape)
	ui.Shortcut(0, ui.KeyEnter, promptEnterSubmit)
	ui.Shortcut(ui.Cmd, ui.KeyEnter, promptEnterSubmit)
	ui.Shortcut(ui.Ctrl, ui.KeyEnter, promptEnterSubmit)

	gearFocused := ui.NewSignal(false)

	// Single-object seamless Night-Blue shell enclosing top Bar + optional attached Sheet.
	ui.Column().Style(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Radius(barRad),
		s.Overflow(s.Clip),
	).Draw(func(p *ui.Painter, r ui.Rect) {
		osPaintNightBlueSurface(p, r, barRad, false)
	}).OnHover(func(in bool) {
		if state.Hovered != nil {
			state.Hovered.Set(in)
		}
	}).Children(func() {
		// Hide top Bar row on nested Settings subpages (which draw their own "< Title ×" header).
		ui.Show(func() bool {
			if state.Mode != nil && state.Mode.Get() == IslandModeSettings && state.QuickSettings != nil && state.QuickSettings.Page != nil {
				return state.QuickSettings.Page.Get() == QSRoot
			}
			return true
		}, func() {
			ui.Row().Style(
				s.Width(s.Fill),
				s.Height(osBarHeight),
				s.Padding(s.Pad(0, 6, 0, 7)),
				s.Gap(9),
				s.Align(s.Center),
			).Children(func() {
				// 28x28 rounded blue mountain-arrow badge.
				ui.Box().Style(
					s.Width(osLogoBadgeSize),
					s.Height(osLogoBadgeSize),
					s.NoShrink(true),
				).Draw(func(p *ui.Painter, r ui.Rect) {
					osPaintMountainLogoBadge(p, r, rad.Control)
				})

				// Flexible middle slot: TextInput stays mounted for CJK IME continuity;
				// Listening shows 3-ridge real-RMS mountain waveform; Working shows sanitized stage ONLY (BAR-2).
				ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Height(30), s.Gap(6), s.Align(s.Center)).Children(func() {
					ui.Show(func() bool {
						return isRecFn()
					}, func() {
						oc := osCopyFor(state.Lang.Get())
						el := 0
						tot := 10
						if state.RecordingElapsedSec != nil {
							el = state.RecordingElapsedSec.Get()
						}
						if state.RecordingTotalSec != nil && state.RecordingTotalSec.Get() > 0 {
							tot = state.RecordingTotalSec.Get()
						}
						ui.Box().Style(s.Width(10), s.Height(10), s.Radius(5), s.Background(osStop), s.NoShrink(true))
						ui.Text(func() string {
							return formatRecordingClock(el, tot) + " / " + formatRecordingClock(tot, tot)
						}).Style(s.FontSize(osFontLabel), s.FontWeight(s.Medium), s.TextColor(osText), s.NoWrap(true))
						_ = oc
					})
					ui.Show(func() bool {
						return !isRecFn() && isPausedFn()
					}, func() {
						ui.Text(func() string { return osCopyFor(state.Lang.Get()).PausedTookOver }).Style(
							s.FontSize(osFontLabel), s.FontWeight(s.Medium), s.TextColor(osText), s.NoWrap(true),
						)
					})
					ui.Show(func() bool {
						return !isRecFn() && !isPausedFn() && isWaitingFn()
					}, func() {
						ui.Text(func() string { return osCopyFor(state.Lang.Get()).WaitingForYou }).Style(
							s.FontSize(osFontLabel), s.FontWeight(s.Medium), s.TextColor(osText), s.NoWrap(true),
						)
					})
					ui.Show(func() bool {
						return !isRecFn() && !isPausedFn() && !isWaitingFn() && isLearningFn()
					}, func() {
						ui.Text(func() string {
							n := 0
							if state.LearningSteps != nil {
								n = state.LearningSteps.Get()
							}
							return fmt.Sprintf(osCopyFor(state.Lang.Get()).LearningFmt, n)
						}).Style(
							s.FontSize(osFontLabel), s.FontWeight(s.Medium), s.TextColor(osText), s.NoWrap(true),
						)
					})
					ui.Show(func() bool {
						return !isRecFn() && !isPausedFn() && !isWaitingFn() && !isLearningFn() && isListeningFn() && !isVoiceConnectingFn() && !hasDraftFn()
					}, func() {
						RenderMountainWave(
							osWaveListenW,
							osWaveListenH,
							func() bool { return isListeningFn() && !isVoiceConnectingFn() },
							func() float32 {
								if state.MicRMS == nil {
									return 0
								}
								return state.MicRMS.Get()
							},
							nil,
						)
					})
					ui.Show(func() bool {
						return !isRecFn() && !isPausedFn() && !isWaitingFn() && !isLearningFn() && !isListeningFn() && isBusyFn()
					}, func() {
						// BAR-2: sanitized stage text ONLY (never echoing user's typed text/secrets).
						stageFn := func() string {
							if state.WorkingStageText != nil {
								if st := strings.TrimSpace(state.WorkingStageText.Get()); st != "" {
									return st
								}
							}
							return v078For(state.Lang.Get()).ThinkingLiveBarStage
						}
						ui.Text(stageFn).Style(s.FontSize(osFontLabel), s.FontWeight(s.Medium), s.TextColor(osText), s.Grow(1), s.MinWidth(0), s.NoWrap(true), s.MaxLines(1))
						ui.Box().Style(s.Width(18), s.Height(18), s.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
							osPaintSpinner(p, r, false)
						})
					})

					// Persistent TextInput (zero unmount on mode switches -> CJK IME & Draft stay alive).
					promptIn := ui.TextInput(state.Draft).Placeholder(placeholderFn).OnSubmit(submit).Style(quickInputFieldStyle).AutoFocus()
					state.focusInputFn = func() {
						promptIn.Focus()
					}

					// Settings gear (or × Close when Settings/Reply sheet is open) strictly INSIDE the Grow(1) slot (BAR-1 zero Mic shift).
					ui.Box().Style(
						s.Width(26),
						s.Height(26),
						s.Radius(13),
						s.NoShrink(true),
						s.Align(s.Center),
						s.Justify(s.Center),
						s.Cursor(s.CursorPointer),
						s.Hover(s.Background(osFillHover)),
					).Label(gearLabelFn).OnFocus(func(focused bool) {
						gearFocused.Set(focused)
					}).OnClick(func() {
						if state.Mode != nil && state.Mode.Get() == IslandModeReply {
							if state.ReplyParagraphs != nil {
								state.ReplyParagraphs.Set(nil)
							}
							state.Mode.Set(IslandModePrompt)
							closeWin()
							return
						}
						toggleSettings()
					}).Children(func() {
						ui.Dynamic(func() {
							modeNow := IslandModePrompt
							if state.Mode != nil {
								modeNow = state.Mode.Get()
							}
							if modeNow == IslandModeSettings || modeNow == IslandModeReply {
								ui.Icon(osSVGClose).Style(s.Width(14), s.Height(14), s.TextColor(osText2))
								return
							}
							op := float32(0.75)
							if (state.Hovered != nil && state.Hovered.Get()) || gearFocused.Get() {
								op = 1
							}
							ui.Icon(osSVGSlidersGear).Style(s.Width(14), s.Height(14), s.TextColor(osText2), s.Opacity(op))
						})
					})
				})

				// Fixed right-hand 30x30 circular action slot (Mic / Send ↑ / White Stop ■ / Carry on pill).
				ui.Dynamic(func() {
					if isPausedFn() {
						carryLbl := osCopyFor(state.Lang.Get()).CarryOn
						ui.Row().Style(
							s.Height(osActionBtnSize),
							s.Padding(s.Pad(0, 12)),
							s.Radius(rad.Pill),
							s.NoShrink(true),
							s.Align(s.Center),
							s.Justify(s.Center),
							s.Background(osPrimary),
							s.Shadow(osShadowPrimary),
							s.Cursor(s.CursorPointer),
						).Label(carryLbl).OnClick(func() {
							if state.OnCarryOn != nil {
								state.OnCarryOn()
							}
						}).Children(func() {
							ui.Text(carryLbl).Style(s.FontSize(osFontLabel), s.FontWeight(s.Semibold), s.TextColor(osOnLight), s.NoWrap(true))
						})
						return
					}
					var actionEl ui.Element
					actionEl = ui.Box().Style(
						s.Width(osActionBtnSize),
						s.Height(osActionBtnSize),
						s.Radius(15),
						s.NoShrink(true),
						s.Align(s.Center),
						s.Justify(s.Center),
						s.Shadow(osShadowPrimary),
						s.Cursor(s.CursorPointer),
						s.Pressed(s.Scale(0.96)),
					).Draw(func(p *ui.Painter, r ui.Rect) {
						if p == nil || r.Empty() {
							return
						}
						radC := r.H * 0.5
						if showStopCircleFn() || hasDraftFn() {
							p.Fill(r, osPrimary, radC)
							return
						}
						p.Fill(r, osSky, radC)
					}).Label(actionSlotLabelFn).OnClick(actionSlotClick).Children(func() {
						ui.Dynamic(func() {
							switch {
							case hasDraftFn() && !isBusyFn():
								ui.Icon(osSVGArrowUp).Style(s.Width(15), s.Height(15), s.TextColor(osOnLight))
							case showStopCircleFn():
								ui.Icon(osSVGStopSquare).Style(s.Width(12), s.Height(12), s.TextColor(osOnLight))
							case state.OnToggleMic != nil:
								ui.Icon(osSVGMic).Style(s.Width(14), s.Height(14), s.TextColor(osText))
							default:
								ui.Icon(osSVGArrowUp).Style(s.Width(15), s.Height(15), s.TextColor(osText))
							}
						})
					})
					ui.Watch(func() uint8 {
						switch {
						case isBusyFn():
							return 3
						case hasDraftFn():
							return 2
						case showStopCircleFn():
							return 1
						default:
							return 0
						}
					}, func(_, _ uint8) {
						actionEl.Repaint()
					})
				})
			})
		})

		// Plain-language Recovery card (off-key.jpg / off-offline.jpg) preserving LastSubmittedText.
		ui.Dynamic(func() {
			if state.Mode != nil && state.Mode.Get() == IslandModeSettings {
				return
			}
			if state.RecoveryCard != nil {
				if rec := state.RecoveryCard.Get(); rec != nil {
					renderOSRecoveryCardView(rec, rad)
					return
				}
			}
			if state.AINotConnected != nil && state.AINotConnected.Get() {
				lang := state.Lang.Get()
				oc := osCopyFor(lang)
				v := v070For(lang)
				renderOSRecoveryCardView(&OSRecoveryCard{
					Kind:           OSRecoveryNone,
					Title:          v.QSAINotSetUp,
					Body:           v.QSAISwitchNote,
					SecondaryLabel: oc.NotNow,
					PrimaryLabel:   v.QSAIConfigureKeyBtn,
					OnSecondary: func() {
						state.AINotConnected.Set(false)
					},
					OnPrimary: func() {
						state.AINotConnected.Set(false)
						if state.OnConnectAI != nil {
							state.OnConnectAI()
							return
						}
						toggleSettings()
					},
				}, rad)
			}
		})

		// Execution permission strip (direct builds only, suppressed inside Settings).
		ui.Dynamic(func() {
			if !state.hasExecPermNeeded(true) {
				return
			}
			if state.Mode != nil && state.Mode.Get() == IslandModeSettings {
				return
			}
			target := normalizeExecPermTarget(state.ExecPermNeeded.Get())
			lang := state.Lang.Get()
			ui.Column().Style(s.Width(s.Fill), s.Padding(s.Pad(8, 16, 12, 16)), s.Gap(8)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Start)).Children(func() {
					ui.Text(execPermNeededDesc(lang, target)).Style(s.FontSize(osFontCaption), s.TextColor(osWarn), s.Grow(1), s.MinWidth(0))
					if state.OnDismissExecPerm != nil {
						dismissLbl := v076For(lang).PermNeededBannerTitle + " · " + copyFor(lang).Cancel
						ui.Box().Style(
							s.Width(22), s.Height(22), s.Radius(11), s.NoShrink(true),
							s.Align(s.Center), s.Justify(s.Center),
							s.Cursor(s.CursorPointer), s.Hover(s.Background(osFillHover)),
						).Label(dismissLbl).OnClick(func() {
							state.OnDismissExecPerm()
						}).Children(func() {
							ui.Icon(osSVGClose).Style(s.Width(12), s.Height(12), s.TextColor(osText2))
						})
					}
				})
				ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Wrap(true)).Children(func() {
					renderExecPermButtons(lang, target, ActiveRadiusSpec(), true, state.OnOpenExecPermSettings, state.OnRetryEnableExec)
				})
			})
		})

		// Status hint banner (e.g., local command confirmation, 2-stage Esc, or 1-click local voice setup).
		ui.Dynamic(func() {
			var hint, actLbl string
			if state.StatusHint != nil {
				hint = strings.TrimSpace(state.StatusHint.Get())
			}
			if state.ActionHintLabel != nil {
				actLbl = strings.TrimSpace(state.ActionHintLabel.Get())
			}
			if hint == "" && actLbl == "" {
				return
			}
			ui.Row().Style(s.Width(s.Fill), s.Padding(s.Pad(6, 16, 12, 16)), s.Gap(8), s.Align(s.Center), s.Wrap(true)).Children(func() {
				if hint != "" {
					ui.Text(hint).Style(s.FontSize(osFontCaption), s.TextColor(osText2), s.Grow(1), s.MinWidth(0))
				}
				if actLbl != "" {
					ui.Row().Style(
						s.Height(30),
						s.Padding(s.Pad(0, 12)),
						s.Radius(rad.Pill),
						s.Background(osPrimary),
						s.Align(s.Center),
						s.Justify(s.Center),
						s.Cursor(s.CursorPointer),
					).Label(actLbl).OnClick(func() {
						if state.OnActionHint != nil {
							state.OnActionHint()
						}
					}).Children(func() {
						ui.Text(actLbl).Style(s.FontSize(osFontCaption), s.FontWeight(s.Semibold), s.TextColor(osOnLight), s.NoWrap(true))
					})
				}
			})
		})

		// Inline error feedback pill.
		ui.Dynamic(func() {
			if state.ErrorText == nil {
				return
			}
			if msg := strings.TrimSpace(state.ErrorText.Get()); msg != "" {
				ui.Row().Style(s.Width(s.Fill), s.Padding(s.Pad(4, 16, 12, 16))).Children(func() {
					ui.Text(msg).Style(quickInputErrPill)
				})
			}
		})

		// Expandable Sheet Body: Reply (<=262px scrollable, bolded key answer) OR 8-row Night-Blue Settings.
		ui.Dynamic(func() {
			if state.Mode == nil {
				return
			}
			switch state.Mode.Get() {
			case IslandModeReply:
				ui.Column().Style(
					s.Width(s.Fill),
					s.Padding(s.Pad(4, 16, 16, 16)),
					s.MaxHeight(osReplyMaxHeight),
				).Children(func() {
					ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(osReplyMaxHeight-20)).Children(func() {
						ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
							ui.For(replyItemsFn, func(it replyParagraphItem) int {
								return it.Index
							}, func(it replyParagraphItem) {
								renderOSFormattedParagraph(it.Text)
							})
						})
					})
				})
			case IslandModeSettings:
				if state.QuickSettings == nil {
					return
				}
				ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
					RenderQuickSettings(state.QuickSettings)
				})
			}
		})
	})
}
