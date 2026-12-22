package ui

import (
	"fmt"
	"math"
	"runtime"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Opensky v0.9.9 Night-Blue Bar, Inline Sheet, Settings & Recovery design tokens.
// Defined locally in this file so theme.go remains completely untouched by Worker B.
const (
	osBarIdleWidth     = 240
	osBarTypingWidth   = 320
	osBarStateMaxWidth = 400
	osBarHeight        = 42
	osBarTopOffsetPx   = 7
	osSheetWidth       = 352
	osReplyMaxHeight   = 262
	osWaveListenW      = 104
	osWaveListenH      = 26
	osWaveWaitW        = 56
	osWaveWaitH        = 20
	osLogoBadgeSize    = 28
	osActionBtnSize    = 30
	osNumberBadgeSize  = 27
	osOverlayMaxLblW   = 280
	osMarkTTL          = 7 * time.Second
	osDoneAutoClearTTL = 2 * time.Second

	osFontHeading float32 = 17
	osFontBody    float32 = 15
	osFontLabel   float32 = 14
	osFontCaption float32 = 13

	osNumberBadgeHex = "#1763e6"
	osSkyRingHex     = "#268bff"
)

// Opensky v0.9.9 color tokens (exact hex/RGBA parity across Light & Dark OS modes).
var (
	osText          = s.Hex("#ffffff")
	osText2         = s.RGBA(0xd3, 0xe3, 0xfa, 0.85) // #d3e3fad9
	osText3         = s.RGBA(0xc9, 0xdc, 0xf8, 0.72) // #c9dcf8b8
	osOnLight       = s.Hex("#0a2350")
	osSurfaceTop    = s.RGBA(0x22, 0x36, 0x5f, 0.97) // #22365ff7
	osSurfaceBottom = s.RGBA(0x10, 0x1c, 0x3a, 0.98) // #101c3afa
	osSurfaceSolid  = s.Hex("#1a2a4d")
	osWell          = s.RGBA(0x04, 0x10, 0x2c, 0.60) // #04102c99
	osLine          = s.RGBA(0xff, 0xff, 0xff, 0.12) // #ffffff1f
	osFill          = s.RGBA(0xff, 0xff, 0xff, 0.11) // #ffffff1c
	osFillHover     = s.RGBA(0xff, 0xff, 0xff, 0.19) // #ffffff30
	osPrimary       = s.Hex("#ffffff")
	osAccent        = s.Hex("#1763e6")
	osSky           = s.Hex("#268bff")
	osIce           = s.Hex("#66d7ff")
	osIndigo        = s.Hex("#3844df")
	osOK            = s.Hex("#4fe0b0")
	osWarn          = s.Hex("#ffc861")
	osStop          = s.Hex("#ff8d85")               // Reserved STRICTLY for Recording & destructive options.
	osOutline       = s.RGBA(0xff, 0xff, 0xff, 0.50) // #ffffff80
	osOff           = s.Hex("#59637a")
	osKeyFace       = s.Hex("#d7e7fa")
	osKeySide       = s.Hex("#7f9fc6")
	osShadowCol     = s.RGBA(0x02, 0x07, 0x15, 0.65) // #020715a6
	osGlowCol       = s.RGBA(0x7c, 0xc4, 0xff, 0.50) // #7cc4ff80

	osShadowSurface = s.BoxShadow{
		X:      0,
		Y:      12,
		Blur:   28,
		Spread: -4,
		Color:  osShadowCol,
	}
	osShadowPrimary = s.BoxShadow{
		X:     0,
		Y:     2,
		Blur:  8,
		Color: s.RGBA(0x02, 0x07, 0x15, 0.42),
	}
	osNightBlueGrad = ui.LinearGradient{
		From:  osSurfaceTop,
		To:    osSurfaceBottom,
		Angle: 180,
		Oklab: true,
	}
	osLogoBadgeGrad = ui.LinearGradient{
		From:  osSky,
		To:    osIndigo,
		Angle: 145,
		Oklab: true,
	}
)

type osRadiusSet struct {
	Sheet   float32
	Tile    float32
	Control float32
	Small   float32
	Pill    float32
}

func osRadiiForOS(goos string) osRadiusSet {
	if strings.EqualFold(strings.TrimSpace(goos), "darwin") {
		return osRadiusSet{
			Sheet:   22,
			Tile:    14,
			Control: 10,
			Small:   6,
			Pill:    999,
		}
	}
	return osRadiusSet{
		Sheet:   12,
		Tile:    8,
		Control: 6,
		Small:   4,
		Pill:    8,
	}
}

func osActiveRadii() osRadiusSet {
	return osRadiiForOS(runtime.GOOS)
}

func osBarCornerRadius() float32 {
	return osActiveRadii().Sheet
}

// Clean-room 24x24 icons (1.8px rounded stroke, no fill except Stop/Check helpers).
var (
	osSVGChevronRight = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><polyline points="9 6 15 12 9 18"/></svg>`))
	osSVGChevronLeft  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><polyline points="15 6 9 12 15 18"/></svg>`))
	osSVGClose        = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><line x1="6" y1="6" x2="18" y2="18"/><line x1="18" y1="6" x2="6" y2="18"/></svg>`))
	osSVGCheck        = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"><polyline points="5 12.5 10 17.5 19 7.5"/></svg>`))
	osSVGMic          = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><rect x="9" y="3" width="6" height="10.5" rx="3"/><path d="M5.5 10.5a6.5 6.5 0 0 0 13 0"/><line x1="12" y1="17" x2="12" y2="21"/><line x1="8.5" y1="21" x2="15.5" y2="21"/></svg>`))
	osSVGStopSquare   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="currentColor"><rect x="6" y="6" width="12" height="12" rx="2.5"/></svg>`))
	osSVGArrowUp      = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><line x1="12" y1="19" x2="12" y2="5"/><polyline points="6 11 12 5 18 11"/></svg>`))
	osSVGSlidersGear  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><line x1="4" y1="8" x2="20" y2="8"/><circle cx="9" cy="8" r="2"/><line x1="4" y1="16" x2="20" y2="16"/><circle cx="15" cy="16" r="2"/></svg>`))
	osSVGCopy         = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><rect x="9" y="9" width="11" height="11" rx="2"/><path d="M5 15V6a2 2 0 0 1 2-2h9"/></svg>`))
)

// osPaintNightBlueSurface draws the unified Opensky Night-Blue gradient surface and 1px edge border.
func osPaintNightBlueSurface(p *ui.Painter, r ui.Rect, radius float32, solid bool) {
	if p == nil || r.Empty() {
		return
	}
	if solid {
		p.Fill(r, osSurfaceSolid, radius)
	} else {
		p.FillGradient(r, osNightBlueGrad, radius)
	}
	p.Border(r, osLine, 1, radius)
}

// osPaintMountainLogoBadge draws the 28x28 sky-blue -> indigo rounded badge with Dive Makeup's
// clean-room geometric mountain-arrow chevron inside (matching bar.jpg).
func osPaintMountainLogoBadge(p *ui.Painter, r ui.Rect, radius float32) {
	if p == nil || r.Empty() {
		return
	}
	if radius <= 0 {
		radius = 8
	}
	p.FillGradient(r, osLogoBadgeGrad, radius)
	p.Border(r, s.RGBA(255, 255, 255, 0.24), 1, radius)

	cx := r.X + r.W*0.5
	topY := r.Y + r.H*0.24
	baseY := r.Y + r.H*0.76
	halfW := r.W * 0.30
	notchY := r.Y + r.H*0.59

	tri := (&ui.Path{}).
		MoveTo(cx, topY).
		LineTo(cx+halfW, baseY).
		LineTo(cx, notchY).
		LineTo(cx-halfW, baseY).
		Close()
	p.FillPath(tri, osText)
}

// osPaintSpinner draws a crisp minimal rotating arc on the Night-Blue Bar during Working.
func osPaintSpinner(p *ui.Painter, r ui.Rect, reduceMotion bool) {
	if p == nil || r.Empty() {
		return
	}
	cx := r.X + r.W*0.5
	cy := r.Y + r.H*0.5
	rad := min(r.W, r.H)*0.5 - 2
	if rad < 3 {
		rad = 3
	}
	bg := (&ui.Path{}).Circle(cx, cy, rad)
	p.StrokePath(bg, 2.0, s.RGBA(255, 255, 255, 0.22))

	startDeg := -90.0
	if !reduceMotion {
		sec := float64(p.Now().UnixNano()) / 1e9
		startDeg = math.Mod(sec*320.0, 360.0)
		p.AnimationFrame()
	}
	arc := (&ui.Path{}).Cap(ui.RoundCap)
	const steps = 16
	for i := 0; i <= steps; i++ {
		ang := (startDeg + float64(i)*100.0/float64(steps)) * math.Pi / 180.0
		px := cx + rad*float32(math.Cos(ang))
		py := cy + rad*float32(math.Sin(ang))
		if i == 0 {
			arc.MoveTo(px, py)
		} else {
			arc.LineTo(px, py)
		}
	}
	p.StrokePath(arc, 2.2, osText)
}

// osPaintStatusDotCircle draws the 20px/24px status circle (ok check, warn dash, or hollow ring).
func osPaintStatusCircle(size float32, state string) ui.Element {
	return ui.Box().Style(s.Width(size), s.Height(size), s.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
		if p == nil || r.Empty() {
			return
		}
		cx := r.X + r.W*0.5
		cy := r.Y + r.H*0.5
		rad := min(r.W, r.H) * 0.5
		switch state {
		case "ok":
			p.Fill(r, osOK, rad)
			ck := (&ui.Path{}).Cap(ui.RoundCap).Join(ui.RoundJoin).
				MoveTo(cx-rad*0.36, cy+rad*0.02).
				LineTo(cx-rad*0.08, cy+rad*0.30).
				LineTo(cx+rad*0.38, cy-rad*0.26)
			p.StrokePath(ck, max(2.0, rad*0.22), osOnLight)
		case "warn":
			p.Fill(r, osWarn, rad)
			p.Line(cx-rad*0.35, cy, cx+rad*0.35, cy, max(2.0, rad*0.22), osOnLight)
		case "radio_on":
			p.Fill(r, osText, rad)
			innerR := rad * 0.38
			p.Fill(ui.Rect{X: cx - innerR, Y: cy - innerR, W: innerR * 2, H: innerR * 2}, osOnLight, innerR)
		case "radio_off":
			p.Border(r, osOutline, 1.6, rad)
		default:
			p.Border(r, osOutline, 1.6, rad)
		}
	})
}

// osRenderSwitch renders the exact 36x21 #1763e6 Night-Blue toggle switch with accessible label.
func osRenderSwitch(sig *ui.Signal[bool], label string, onToggle func(bool)) {
	if sig == nil {
		return
	}
	ui.Box().Style(
		s.Width(36),
		s.Height(21),
		s.Radius(11),
		s.NoShrink(true),
		s.Cursor(s.CursorPointer),
	).Label(label).Draw(func(p *ui.Painter, r ui.Rect) {
		if p == nil || r.Empty() {
			return
		}
		on := sig.Get()
		track := osOff
		knobX := r.X + 2.5
		if on {
			track = osAccent
			knobX = r.X + r.W - 18.5
		}
		p.Fill(r, track, r.H*0.5)
		knob := ui.Rect{X: knobX, Y: r.Y + 2.5, W: 16, H: 16}
		p.Fill(knob, osPrimary, 8)
	}).OnClick(func() {
		next := !sig.Peek()
		sig.Set(next)
		if onToggle != nil {
			onToggle(next)
		}
	})
}

// OSRecoveryKind identifies one of Opensky's plain-language recovery cards ("When something is off").
type OSRecoveryKind int

const (
	OSRecoveryNone OSRecoveryKind = iota
	OSRecoveryOffline
	OSRecoveryKeyRejected
	OSRecoveryPlanLimit
	OSRecoverySignedOut
	OSRecoveryServerDown
	OSRecoveryUnsureClick
	OSRecoveryProtectedWin
	OSRecoveryMicOff
	OSRecoveryTaskNeedsPerm
)

// OSRecoveryCard carries plain-language recovery card copy and callbacks (zero raw error codes).
type OSRecoveryCard struct {
	Kind           OSRecoveryKind
	ProviderName   string
	Title          string
	Body           string
	SecondaryLabel string
	PrimaryLabel   string
	OnSecondary    func()
	OnPrimary      func()
}

func formatRecordingClock(elapsedSec, totalSec int) string {
	if elapsedSec < 0 {
		elapsedSec = 0
	}
	if totalSec <= 0 {
		totalSec = 10
	}
	if elapsedSec > totalSec {
		elapsedSec = totalSec
	}
	return fmt.Sprintf("%d:%02d", elapsedSec/60, elapsedSec%60)
}

func osPlatformComputerTerm(lang Language, goos string) string {
	oc := osCopyFor(lang)
	switch strings.ToLower(strings.TrimSpace(goos)) {
	case "darwin":
		return oc.ThisMac
	case "windows":
		return oc.ThisPC
	default:
		return oc.ThisComputer
	}
}

func osShowInLabels(lang Language, goos string) (first, second, both string) {
	oc := osCopyFor(lang)
	if strings.EqualFold(strings.TrimSpace(goos), "darwin") {
		return oc.MenuBar, oc.Dock, oc.Both
	}
	return oc.Tray, oc.Taskbar, oc.Both
}

// osBarCopy holds all Opensky v0.9.9 Night-Blue Bar / Settings / More / Tray / Recovery strings
// localized cleanly across all 8 supported concrete languages (zero binary Chinese branches).
type osBarCopy struct {
	AskPlaceholder      string
	FollowUpPlaceholder string
	WaitingForYou       string
	RecordingFmt        string
	PausedTookOver      string
	CarryOn             string
	MissedTryAgain      string
	NumbersPrompt       string
	LearningFmt         string
	Close               string
	Back                string
	Save                string
	Change              string
	Cancel              string
	OK                  string
	NotNow              string
	TryAgain            string
	PasteNewKey         string
	UseAnotherAI        string
	SignIn              string
	CheckMyComputer     string
	CheckAgain          string
	CheckNow            string
	Checking            string
	Copy                string
	Copied              string
	Settings            string
	Suggested           string
	On                  string
	Off                 string
	Ready               string
	VersionPrefix       string
	MenuBar             string
	Dock                string
	Tray                string
	Taskbar             string
	Both                string
	ThisMac             string
	ThisPC              string
	ThisComputer        string
	// Main 8 Settings rows
	RowYourAI         string
	RowVoice          string
	RowAskBefore      string
	RowAccess         string
	RowShortcut       string
	RowShowIn         string
	RowOpenAtLogin    string
	RowMore           string
	AINotConnected    string
	VoiceLocalFmt     string
	VoiceTextOnly     string
	AskSummaryMatters string
	AskSummaryEvery   string
	AskSummaryNever   string
	AccessAllOn       string
	AccessMissingFmt  string
	// Your AI subpage
	SwitchAI             string
	Speed                string
	SpeedNormal          string
	SpeedFast            string
	SpeedFastHint        string
	LiveConversation     string
	LiveConversationHint string
	SwitchChatGPT        string
	SwitchChatGPTSub     string
	SwitchLocal          string
	SwitchLocalSub       string
	SwitchAPIKey         string
	SwitchAPIKeySub      string
	SwitchServer         string
	SwitchServerSub      string
	KeyPlaceholder       string
	KeyRecognizedFmt     string
	KeyAmbiguous         string
	KeyUnknown           string
	ServerPlaceholder    string
	ServerHTTPWarn       string
	ServerHTTPPublicErr  string
	Connect              string
	// Voice subpage
	VoiceSwitchSub      string
	Language            string
	LanguageAuto        string
	LanguageSearchPH    string
	ListenWhenOpened    string
	LocalSTTFmt         string
	LocalSTTSub         string
	WhoHearsLocalFmt    string
	WhoHearsProviderFmt string
	// Ask before subpage
	AskMattersTitle   string
	AskMattersSub     string
	AskEveryTitle     string
	AskEverySub       string
	AskNeverTitle     string
	AskNeverSub       string
	AskNeverWarn      string
	AskAlwaysStopHint string
	// Access & Computer Check subpage
	PermMic           string
	PermMicSub        string
	PermClickType     string
	PermClickTypeSub  string
	PermSeeScreen     string
	PermSeeScreenSub  string
	TestStaysLocalFmt string
	CheckTitle        string
	CheckFooterFmt    string
	// Shortcut subpage
	ShortcutHint        string
	ShortcutRecordHint  string
	ShortcutTakenFmt    string
	ShortcutUseFallback string
	// More 9 items
	MoreWhatYouCanSay       string
	MoreWhatYouCanSaySub    string
	MoreInstructions        string
	MoreInstructionsSub     string
	MoreInstructionsWarnFmt string
	MoreScreenShare         string
	MoreScreenUsing         string
	MoreOneWindow           string
	MoreOneWindowSub        string
	MoreOneWindowOnSub      string
	MoreSlowerMouse         string
	MoreSlowerMouseSub      string
	MoreShareBtnNames       string
	MoreShareBtnNamesSub    string
	MorePauseMouse          string
	MorePauseEasily         string
	MorePauseNormal         string
	MorePauseLess           string
	MoreUpdates             string
	MoreUpdatesUpToDate     string
	MoreUpdatesDaily        string
	MoreUpdatesGitHubNote   string
	MoreSetUpAgain          string
	// Dynamic Tray menu
	TrayAsk            string
	TrayStartListening string
	TrayTurnOnMic      string
	TrayStop           string
	TraySettings       string
	TrayCheckUpdates   string
	TrayRestartUpdate  string
	TrayQuit           string
	TrayMicIsOff       string
	// Recovery cards
	OffOfflineTitle   string
	OffOfflineBodyFmt string
	OffKeyTitleFmt    string
	OffKeyBody        string
	OffLimitTitle     string
	OffLimitBody      string
	OffSignedOutTitle string
	OffSignedOutBody  string
	OffServerTitle    string
	OffServerBody     string
	OffUnsureTitle    string
	OffUnsureBody     string
	OffProtectedTitle string
	OffProtectedBody  string
	LookAgain         string
}

func osCopyFor(lang Language) osBarCopy {
	if c, ok := osBarCatalog[NormalizeLanguage(string(lang))]; ok {
		return c
	}
	return osBarCatalog[LangEN]
}

var osBarCatalog = map[Language]osBarCopy{
	LangEN: {
		AskPlaceholder:          "Ask Dive Makeup…",
		FollowUpPlaceholder:     "Ask a follow-up…",
		WaitingForYou:           "Waiting for you",
		RecordingFmt:            "Recording, %s of %s",
		PausedTookOver:          "Paused. You took over.",
		CarryOn:                 "Carry on",
		MissedTryAgain:          "Didn’t catch that. Try again?",
		NumbersPrompt:           "Say “Click 7”",
		LearningFmt:             "Learning, %d of 8",
		Close:                   "Close",
		Back:                    "Back",
		Save:                    "Save",
		Change:                  "Change",
		Cancel:                  "Cancel",
		OK:                      "OK",
		NotNow:                  "Not now",
		TryAgain:                "Try again",
		PasteNewKey:             "Paste a new key",
		UseAnotherAI:            "Use another AI",
		SignIn:                  "Sign in",
		CheckMyComputer:         "Check my computer",
		CheckAgain:              "Check again",
		CheckNow:                "Check now",
		Checking:                "Checking…",
		Copy:                    "Copy",
		Copied:                  "Copied",
		Settings:                "Settings",
		Suggested:               "Suggested",
		On:                      "On",
		Off:                     "Off",
		Ready:                   "Ready",
		VersionPrefix:           "Version",
		MenuBar:                 "Menu bar",
		Dock:                    "Dock",
		Tray:                    "Tray",
		Taskbar:                 "Taskbar",
		Both:                    "Both",
		ThisMac:                 "this Mac",
		ThisPC:                  "this PC",
		ThisComputer:            "this computer",
		RowYourAI:               "Your AI",
		RowVoice:                "Voice",
		RowAskBefore:            "Ask before",
		RowAccess:               "Access",
		RowShortcut:             "Shortcut",
		RowShowIn:               "Show Dive Makeup in",
		RowOpenAtLogin:          "Open at login",
		RowMore:                 "More",
		AINotConnected:          "Not connected",
		VoiceLocalFmt:           "Turned into text on %s",
		VoiceTextOnly:           "Text only",
		AskSummaryMatters:       "Moving, sending, buying, deleting",
		AskSummaryEvery:         "Every click and keystroke",
		AskSummaryNever:         "Never",
		AccessAllOn:             "Everything is on",
		AccessMissingFmt:        "Off: %s",
		SwitchAI:                "Switch",
		Speed:                   "Speed",
		SpeedNormal:             "Normal",
		SpeedFast:               "Fast",
		SpeedFastHint:           "Fast uses more of your plan",
		LiveConversation:        "Live conversation",
		LiveConversationHint:    "Talk directly with your AI model",
		SwitchChatGPT:           "Use ChatGPT",
		SwitchChatGPTSub:        "Sign in with your existing account",
		SwitchLocal:             "Keep it on this computer",
		SwitchLocalSub:          "Private and offline",
		SwitchAPIKey:            "Use an API key",
		SwitchAPIKeySub:         "OpenAI, Google, OpenRouter and more",
		SwitchServer:            "Connect your own server",
		SwitchServerSub:         "OpenAI-compatible address",
		KeyPlaceholder:          "Paste API key",
		KeyRecognizedFmt:        "Recognized %s",
		KeyAmbiguous:            "Choose which service issued this key",
		KeyUnknown:              "Key format not recognized",
		ServerPlaceholder:       "http://localhost:11434/v1",
		ServerHTTPWarn:          "Unencrypted local network connection.",
		ServerHTTPPublicErr:     "Public addresses must use https://",
		Connect:                 "Connect",
		VoiceSwitchSub:          "Say it instead of typing",
		Language:                "Language",
		LanguageAuto:            "Automatic",
		LanguageSearchPH:        "Search languages…",
		ListenWhenOpened:        "Start listening when Dive Makeup opens",
		LocalSTTFmt:             "Turn speech into text on %s",
		LocalSTTSub:             "The sound is never saved or sent",
		WhoHearsLocalFmt:        "Who hears you: only %s",
		WhoHearsProviderFmt:     "Who hears you: %s",
		AskMattersTitle:         "Only when it matters",
		AskMattersSub:           "Moving, sending, buying, deleting or recording.",
		AskEveryTitle:           "Every click and keystroke",
		AskEverySub:             "Slower. You approve each step.",
		AskNeverTitle:           "Never",
		AskNeverSub:             "Dive Makeup acts without checking with you.",
		AskNeverWarn:            "A wrong click could send, buy or delete something. Stop still works at any time.",
		AskAlwaysStopHint:       "You can always say or press Stop.",
		PermMic:                 "Microphone",
		PermMicSub:              "To hear you",
		PermClickType:           "Click and type",
		PermClickTypeSub:        "Only when you ask for something",
		PermSeeScreen:           "See your screen",
		PermSeeScreenSub:        "To find the right button",
		TestStaysLocalFmt:       "The test stays on %s.",
		CheckTitle:              "Computer check",
		CheckFooterFmt:          "No typing, clicks or recording. Results stay on %s.",
		ShortcutHint:            "Opens and hides Dive Makeup from any app.",
		ShortcutRecordHint:      "Press the new shortcut now.",
		ShortcutTakenFmt:        "%s is already used.",
		ShortcutUseFallback:     "Use fallback",
		MoreWhatYouCanSay:       "What you can say",
		MoreWhatYouCanSaySub:    "Quick commands that skip your AI",
		MoreInstructions:        "Instructions",
		MoreInstructionsSub:     "How Dive Makeup should work with you",
		MoreInstructionsWarnFmt: "Sent to %s with your requests. Don’t put passwords here.",
		MoreScreenShare:         "Screen to share until you quit",
		MoreScreenUsing:         "The screen I’m using",
		MoreOneWindow:           "One window only",
		MoreOneWindowSub:        "Keep other windows out of view.",
		MoreOneWindowOnSub:      "Focus the window, open the bar with your shortcut and type “use this window”.",
		MoreSlowerMouse:         "Slower mouse",
		MoreSlowerMouseSub:      "So you can follow along",
		MoreShareBtnNames:       "Share button names",
		MoreShareBtnNamesSub:    "Helps your AI find things. Names can include private text.",
		MorePauseMouse:          "Pause when I move the mouse",
		MorePauseEasily:         "Easily",
		MorePauseNormal:         "Normal",
		MorePauseLess:           "Less",
		MoreUpdates:             "Updates",
		MoreUpdatesUpToDate:     "Up to date",
		MoreUpdatesDaily:        "Check daily for updates",
		MoreUpdatesGitHubNote:   "Checks connect to GitHub. No personal data is sent.",
		MoreSetUpAgain:          "Set up again",
		TrayAsk:                 "Ask Dive Makeup",
		TrayStartListening:      "Start listening",
		TrayTurnOnMic:           "Turn on microphone",
		TrayStop:                "Stop",
		TraySettings:            "Settings…",
		TrayCheckUpdates:        "Check for updates",
		TrayRestartUpdate:       "Restart to update",
		TrayQuit:                "Quit Dive Makeup",
		TrayMicIsOff:            "Microphone is off",
		OffOfflineTitle:         "You’re offline",
		OffOfflineBodyFmt:       "Quick commands like “Scroll down” still work. Anything else needs %s.",
		OffKeyTitleFmt:          "%s didn’t accept your key",
		OffKeyBody:              "It may have been deleted or replaced. Paste a new one to carry on.",
		OffLimitTitle:           "Plan limit reached",
		OffLimitBody:            "Try again later or switch to another AI.",
		OffSignedOutTitle:       "You’re signed out",
		OffSignedOutBody:        "Nothing was lost. Sign in again to carry on.",
		OffServerTitle:          "Server isn’t answering",
		OffServerBody:           "Check that the server is running and the address is right.",
		OffUnsureTitle:          "Couldn’t confirm a click",
		OffUnsureBody:           "Dive Makeup stopped instead of clicking twice.",
		OffProtectedTitle:       "Protected window",
		OffProtectedBody:        "Do this step yourself, then choose Carry on.",
		LookAgain:               "Look again",
	},
	LangZH: {
		AskPlaceholder:          "问 Dive Makeup…",
		FollowUpPlaceholder:     "继续追问…",
		WaitingForYou:           "等待你操作",
		RecordingFmt:            "正在录制，%s / %s",
		PausedTookOver:          "已暂停，由你接管。",
		CarryOn:                 "继续",
		MissedTryAgain:          "没听清，再试一次？",
		NumbersPrompt:           "说“点击编号 7”",
		LearningFmt:             "学习中，%d / 8",
		Close:                   "关闭",
		Back:                    "返回",
		Save:                    "保存",
		Change:                  "更改",
		Cancel:                  "取消",
		OK:                      "好的",
		NotNow:                  "暂不",
		TryAgain:                "重试",
		PasteNewKey:             "粘贴新密钥",
		UseAnotherAI:            "换一个 AI",
		SignIn:                  "登录",
		CheckMyComputer:         "检查我的电脑",
		CheckAgain:              "再检查一次",
		CheckNow:                "立即检查",
		Checking:                "正在检查…",
		Copy:                    "复制",
		Copied:                  "已复制",
		Settings:                "设置",
		Suggested:               "推荐",
		On:                      "开启",
		Off:                     "关闭",
		Ready:                   "已就绪",
		VersionPrefix:           "版本",
		MenuBar:                 "菜单栏",
		Dock:                    "程序坞",
		Tray:                    "托盘",
		Taskbar:                 "任务栏",
		Both:                    "两者",
		ThisMac:                 "这台 Mac",
		ThisPC:                  "这台电脑",
		ThisComputer:            "这台电脑",
		RowYourAI:               "你的 AI",
		RowVoice:                "语音",
		RowAskBefore:            "执行前询问",
		RowAccess:               "权限",
		RowShortcut:             "快捷键",
		RowShowIn:               "显示位置",
		RowOpenAtLogin:          "开机自启",
		RowMore:                 "更多",
		AINotConnected:          "未连接",
		VoiceLocalFmt:           "在%s上本地转写",
		VoiceTextOnly:           "仅文字",
		AskSummaryMatters:       "移动、发送、购买、删除",
		AskSummaryEvery:         "每次点击和按键",
		AskSummaryNever:         "从不",
		AccessAllOn:             "已全部开启",
		AccessMissingFmt:        "未开启：%s",
		SwitchAI:                "切换",
		Speed:                   "速度",
		SpeedNormal:             "标准",
		SpeedFast:               "快速",
		SpeedFastHint:           "快速模式会消耗更多额度",
		LiveConversation:        "实时对话",
		LiveConversationHint:    "与你的 AI 模型直接语音对话",
		SwitchChatGPT:           "使用 ChatGPT",
		SwitchChatGPTSub:        "使用现有账号登录",
		SwitchLocal:             "保持在本机",
		SwitchLocalSub:          "私密且离线可用",
		SwitchAPIKey:            "使用 API 密钥",
		SwitchAPIKeySub:         "OpenAI、Google、OpenRouter 等",
		SwitchServer:            "连接自建服务器",
		SwitchServerSub:         "兼容 OpenAI 接口地址",
		KeyPlaceholder:          "粘贴 API 密钥",
		KeyRecognizedFmt:        "已识别 %s",
		KeyAmbiguous:            "请选择签发该密钥的服务",
		KeyUnknown:              "未能识别密钥格式",
		ServerPlaceholder:       "http://localhost:11434/v1",
		ServerHTTPWarn:          "未加密的局域网明文连接。",
		ServerHTTPPublicErr:     "公网地址必须使用 https://",
		Connect:                 "连接",
		VoiceSwitchSub:          "用说的代替打字",
		Language:                "语言",
		LanguageAuto:            "自动",
		LanguageSearchPH:        "搜索语言…",
		ListenWhenOpened:        "打开 Dive Makeup 时自动聆听",
		LocalSTTFmt:             "在%s上将语音转为文字",
		LocalSTTSub:             "录音绝不会保存或上传",
		WhoHearsLocalFmt:        "谁听到你：仅%s",
		WhoHearsProviderFmt:     "谁听到你：%s",
		AskMattersTitle:         "仅在关键时询问",
		AskMattersSub:           "移动、发送、购买、删除或录屏时。",
		AskEveryTitle:           "每次点击和按键",
		AskEverySub:             "更慢，每一步都需你同意。",
		AskNeverTitle:           "从不",
		AskNeverSub:             "Dive Makeup 直接执行，不提前询问。",
		AskNeverWarn:            "误点可能会发送、购买或删除内容。随时可点击或说出“停止”。",
		AskAlwaysStopHint:       "你随时可以说出或按下“停止”。",
		PermMic:                 "麦克风",
		PermMicSub:              "用于听见你说话",
		PermClickType:           "点击和输入",
		PermClickTypeSub:        "仅在你需要时执行",
		PermSeeScreen:           "查看屏幕",
		PermSeeScreenSub:        "用于找到正确按钮",
		TestStaysLocalFmt:       "检测仅在%s上运行。",
		CheckTitle:              "电脑自检",
		CheckFooterFmt:          "不会输入、点击或录音。结果仅留在%s。",
		ShortcutHint:            "在任意应用中唤出或隐藏 Dive Makeup。",
		ShortcutRecordHint:      "请按下新的组合键。",
		ShortcutTakenFmt:        "%s 已被占用。",
		ShortcutUseFallback:     "使用备选键",
		MoreWhatYouCanSay:       "你可以说",
		MoreWhatYouCanSaySub:    "无需 AI 的本地快捷命令",
		MoreInstructions:        "自定义指令",
		MoreInstructionsSub:     "告诉 Dive Makeup 如何配合你",
		MoreInstructionsWarnFmt: "随请求发送给 %s，请勿填写密码。",
		MoreScreenShare:         "退出前固定共享的屏幕",
		MoreScreenUsing:         "当前使用的屏幕",
		MoreOneWindow:           "仅共享一个窗口",
		MoreOneWindowSub:        "不查看其他窗口。",
		MoreOneWindowOnSub:      "聚焦目标窗口后按快捷键打开指令栏并输入“只看这个窗口”。",
		MoreSlowerMouse:         "慢速鼠标",
		MoreSlowerMouseSub:      "方便你看清移动轨迹",
		MoreShareBtnNames:       "共享按钮名称",
		MoreShareBtnNamesSub:    "帮助 AI 定位元素，名称可能含隐私文字。",
		MorePauseMouse:          "移动鼠标时暂停",
		MorePauseEasily:         "灵敏",
		MorePauseNormal:         "标准",
		MorePauseLess:           "宽松",
		MoreUpdates:             "更新",
		MoreUpdatesUpToDate:     "已是最新",
		MoreUpdatesDaily:        "每日自动检查更新",
		MoreUpdatesGitHubNote:   "检查会连接 GitHub，不发送任何个人数据。",
		MoreSetUpAgain:          "重新引导",
		TrayAsk:                 "询问 Dive Makeup",
		TrayStartListening:      "开始聆听",
		TrayTurnOnMic:           "开启麦克风",
		TrayStop:                "停止",
		TraySettings:            "设置…",
		TrayCheckUpdates:        "检查更新",
		TrayRestartUpdate:       "重启以更新",
		TrayQuit:                "退出 Dive Makeup",
		TrayMicIsOff:            "麦克风已关闭",
		OffOfflineTitle:         "当前已离线",
		OffOfflineBodyFmt:       "“向下滚动”等本地命令仍可用，其他操作需要 %s。",
		OffKeyTitleFmt:          "%s 未接受你的密钥",
		OffKeyBody:              "密钥可能已删除或失效，粘贴新密钥即可继续。",
		OffLimitTitle:           "已达到额度上限",
		OffLimitBody:            "请稍后再试，或切换其他 AI。",
		OffSignedOutTitle:       "已退出登录",
		OffSignedOutBody:        "数据未丢失，重新登录即可继续。",
		OffServerTitle:          "服务器无响应",
		OffServerBody:           "请确认服务器已启动且地址正确。",
		OffUnsureTitle:          "无法确认点击结果",
		OffUnsureBody:           "Dive Makeup 已停止，避免重复点击。",
		OffProtectedTitle:       "受保护的窗口",
		OffProtectedBody:        "请手动完成这一步，然后点击继续。",
		LookAgain:               "重新查看",
	},
	LangZHTW: {
		AskPlaceholder:          "問 Dive Makeup…",
		FollowUpPlaceholder:     "繼續追問…",
		WaitingForYou:           "等待你操作",
		RecordingFmt:            "正在錄製，%s / %s",
		PausedTookOver:          "已暫停，由你接管。",
		CarryOn:                 "繼續",
		MissedTryAgain:          "沒聽清，再試一次？",
		NumbersPrompt:           "說「點擊編號 7」",
		LearningFmt:             "學習中，%d / 8",
		Close:                   "關閉",
		Back:                    "返回",
		Save:                    "儲存",
		Change:                  "變更",
		Cancel:                  "取消",
		OK:                      "好的",
		NotNow:                  "暫不",
		TryAgain:                "重試",
		PasteNewKey:             "貼上新金鑰",
		UseAnotherAI:            "換一個 AI",
		SignIn:                  "登入",
		CheckMyComputer:         "檢查我的電腦",
		CheckAgain:              "再檢查一次",
		CheckNow:                "立即檢查",
		Checking:                "正在檢查…",
		Copy:                    "複製",
		Copied:                  "已複製",
		Settings:                "設定",
		Suggested:               "推薦",
		On:                      "開啟",
		Off:                     "關閉",
		Ready:                   "已就緒",
		VersionPrefix:           "版本",
		MenuBar:                 "選單列",
		Dock:                    "Dock",
		Tray:                    "系統匣",
		Taskbar:                 "工作列",
		Both:                    "兩者",
		ThisMac:                 "這台 Mac",
		ThisPC:                  "這台電腦",
		ThisComputer:            "這台電腦",
		RowYourAI:               "你的 AI",
		RowVoice:                "語音",
		RowAskBefore:            "執行前詢問",
		RowAccess:               "權限",
		RowShortcut:             "快捷鍵",
		RowShowIn:               "顯示位置",
		RowOpenAtLogin:          "登入時開啟",
		RowMore:                 "更多",
		AINotConnected:          "未連線",
		VoiceLocalFmt:           "在%s上本機轉寫",
		VoiceTextOnly:           "僅文字",
		AskSummaryMatters:       "移動、傳送、購買、刪除",
		AskSummaryEvery:         "每次點擊與按鍵",
		AskSummaryNever:         "從不",
		AccessAllOn:             "已全部開啟",
		AccessMissingFmt:        "未開啟：%s",
		SwitchAI:                "切換",
		Speed:                   "速度",
		SpeedNormal:             "標準",
		SpeedFast:               "快速",
		SpeedFastHint:           "快速模式會消耗更多額度",
		LiveConversation:        "即時對話",
		LiveConversationHint:    "與你的 AI 模型直接語音對話",
		SwitchChatGPT:           "使用 ChatGPT",
		SwitchChatGPTSub:        "使用現有帳號登入",
		SwitchLocal:             "保持在本機",
		SwitchLocalSub:          "私密且離線可用",
		SwitchAPIKey:            "使用 API 金鑰",
		SwitchAPIKeySub:         "OpenAI、Google、OpenRouter 等",
		SwitchServer:            "連線自建伺服器",
		SwitchServerSub:         "相容 OpenAI 位址",
		KeyPlaceholder:          "貼上 API 金鑰",
		KeyRecognizedFmt:        "已識別 %s",
		KeyAmbiguous:            "請選擇簽發該金鑰的服務",
		KeyUnknown:              "未能識別金鑰格式",
		ServerPlaceholder:       "http://localhost:11434/v1",
		ServerHTTPWarn:          "未加密的區網明文連線。",
		ServerHTTPPublicErr:     "公網位址必須使用 https://",
		Connect:                 "連線",
		VoiceSwitchSub:          "用說的代替打字",
		Language:                "語言",
		LanguageAuto:            "自動",
		LanguageSearchPH:        "搜尋語言…",
		ListenWhenOpened:        "開啟 Dive Makeup 時自動聆聽",
		LocalSTTFmt:             "在%s上將語音轉為文字",
		LocalSTTSub:             "錄音絕不會儲存或上傳",
		WhoHearsLocalFmt:        "誰聽到你：僅%s",
		WhoHearsProviderFmt:     "誰聽到你：%s",
		AskMattersTitle:         "僅在關鍵時詢問",
		AskMattersSub:           "移動、傳送、購買、刪除或錄影時。",
		AskEveryTitle:           "每次點擊與按鍵",
		AskEverySub:             "較慢，每一步都需你同意。",
		AskNeverTitle:           "從不",
		AskNeverSub:             "Dive Makeup 直接執行，不提前詢問。",
		AskNeverWarn:            "誤點可能會傳送、購買或刪除內容。隨時可點擊或說出「停止」。",
		AskAlwaysStopHint:       "你隨時可以說出或按下「停止」。",
		PermMic:                 "麥克風",
		PermMicSub:              "用於聽見你說話",
		PermClickType:           "點擊與輸入",
		PermClickTypeSub:        "僅在你需要時執行",
		PermSeeScreen:           "查看螢幕",
		PermSeeScreenSub:        "用於找到正確按鈕",
		TestStaysLocalFmt:       "檢測僅在%s上執行。",
		CheckTitle:              "電腦自檢",
		CheckFooterFmt:          "不會輸入、點擊或錄音。結果僅留在%s。",
		ShortcutHint:            "在任意應用中叫出或隱藏 Dive Makeup。",
		ShortcutRecordHint:      "請按下新的組合鍵。",
		ShortcutTakenFmt:        "%s 已被佔用。",
		ShortcutUseFallback:     "使用備選鍵",
		MoreWhatYouCanSay:       "你可以說",
		MoreWhatYouCanSaySub:    "無需 AI 的本機快捷指令",
		MoreInstructions:        "自訂指令",
		MoreInstructionsSub:     "告訴 Dive Makeup 如何配合你",
		MoreInstructionsWarnFmt: "隨請求傳送給 %s，請勿填寫密碼。",
		MoreScreenShare:         "退出前固定共享的螢幕",
		MoreScreenUsing:         "目前使用的螢幕",
		MoreOneWindow:           "僅共享一個視窗",
		MoreOneWindowSub:        "不查看其他視窗。",
		MoreOneWindowOnSub:      "聚焦目標視窗後按快捷鍵開啟指令列並輸入「只看這個視窗」。",
		MoreSlowerMouse:         "慢速滑鼠",
		MoreSlowerMouseSub:      "方便你看清移動軌跡",
		MoreShareBtnNames:       "共享按鈕名稱",
		MoreShareBtnNamesSub:    "協助 AI 定位元素，名稱可能含隱私文字。",
		MorePauseMouse:          "移動滑鼠時暫停",
		MorePauseEasily:         "靈敏",
		MorePauseNormal:         "標準",
		MorePauseLess:           "寬鬆",
		MoreUpdates:             "更新",
		MoreUpdatesUpToDate:     "已是最新",
		MoreUpdatesDaily:        "每日自動檢查更新",
		MoreUpdatesGitHubNote:   "檢查會連線 GitHub，不傳送任何個人資料。",
		MoreSetUpAgain:          "重新引導",
		TrayAsk:                 "詢問 Dive Makeup",
		TrayStartListening:      "開始聆聽",
		TrayTurnOnMic:           "開啟麥克風",
		TrayStop:                "停止",
		TraySettings:            "設定…",
		TrayCheckUpdates:        "檢查更新",
		TrayRestartUpdate:       "重新啟動以更新",
		TrayQuit:                "結束 Dive Makeup",
		TrayMicIsOff:            "麥克風已關閉",
		OffOfflineTitle:         "目前已離線",
		OffOfflineBodyFmt:       "「向下捲動」等本機指令仍可用，其他操作需要 %s。",
		OffKeyTitleFmt:          "%s 未接受你的金鑰",
		OffKeyBody:              "金鑰可能已刪除或失效，貼上新金鑰即可繼續。",
		OffLimitTitle:           "已達到額度上限",
		OffLimitBody:            "請稍後再試，或切換其他 AI。",
		OffSignedOutTitle:       "已登出",
		OffSignedOutBody:        "資料未遺失，重新登入即可繼續。",
		OffServerTitle:          "伺服器無回應",
		OffServerBody:           "請確認伺服器已啟動且位址正確。",
		OffUnsureTitle:          "無法確認點擊結果",
		OffUnsureBody:           "Dive Makeup 已停止，避免重複點擊。",
		OffProtectedTitle:       "受保護的視窗",
		OffProtectedBody:        "請手動完成這一步，然後點擊繼續。",
		LookAgain:               "重新查看",
	},
	LangJA: {
		AskPlaceholder:          "Dive Makeup に聞く…",
		FollowUpPlaceholder:     "続けて質問する…",
		WaitingForYou:           "操作を待っています",
		RecordingFmt:            "録画中 %s / %s",
		PausedTookOver:          "一時停止しました。",
		CarryOn:                 "続行",
		MissedTryAgain:          "聞き取れませんでした。",
		NumbersPrompt:           "「Click 7」と話す",
		LearningFmt:             "学習中 %d / 8",
		Close:                   "閉じる",
		Back:                    "戻る",
		Save:                    "保存",
		Change:                  "変更",
		Cancel:                  "キャンセル",
		OK:                      "OK",
		NotNow:                  "今はしない",
		TryAgain:                "再試行",
		PasteNewKey:             "新しいキーを貼り付け",
		UseAnotherAI:            "別の AI を使う",
		SignIn:                  "サインイン",
		CheckMyComputer:         "PC をチェック",
		CheckAgain:              "もう一度チェック",
		CheckNow:                "今すぐ確認",
		Checking:                "確認中…",
		Copy:                    "コピー",
		Copied:                  "コピーしました",
		Settings:                "設定",
		Suggested:               "推奨",
		On:                      "オン",
		Off:                     "オフ",
		Ready:                   "準備完了",
		VersionPrefix:           "バージョン",
		MenuBar:                 "メニューバー",
		Dock:                    "Dock",
		Tray:                    "トレイ",
		Taskbar:                 "タスクバー",
		Both:                    "両方",
		ThisMac:                 "この Mac",
		ThisPC:                  "この PC",
		ThisComputer:            "このコンピューター",
		RowYourAI:               "AI",
		RowVoice:                "音声",
		RowAskBefore:            "実行前の確認",
		RowAccess:               "アクセス権限",
		RowShortcut:             "ショートカット",
		RowShowIn:               "表示場所",
		RowOpenAtLogin:          "ログイン時に開く",
		RowMore:                 "詳細",
		AINotConnected:          "未接続",
		VoiceLocalFmt:           "%s でローカル文字起こし",
		VoiceTextOnly:           "テキストのみ",
		AskSummaryMatters:       "移動・送信・購入・削除",
		AskSummaryEvery:         "すべてのクリックと入力",
		AskSummaryNever:         "確認しない",
		AccessAllOn:             "すべてオン",
		AccessMissingFmt:        "オフ：%s",
		SwitchAI:                "切替",
		Speed:                   "速度",
		SpeedNormal:             "標準",
		SpeedFast:               "高速",
		SpeedFastHint:           "高速モードは使用量が増えます",
		LiveConversation:        "ライブ会話",
		LiveConversationHint:    "AI と直接音声で会話します",
		SwitchChatGPT:           "ChatGPT を使う",
		SwitchChatGPTSub:        "既存のアカウントでサインイン",
		SwitchLocal:             "このコンピューターに保存",
		SwitchLocalSub:          "非公開かつオフライン",
		SwitchAPIKey:            "API キーを使う",
		SwitchAPIKeySub:         "OpenAI・Google・OpenRouter など",
		SwitchServer:            "自分のサーバーに接続",
		SwitchServerSub:         "OpenAI 互換のアドレス",
		KeyPlaceholder:          "API キーを貼り付け",
		KeyRecognizedFmt:        "%s を認識しました",
		KeyAmbiguous:            "サービスを選択してください",
		KeyUnknown:              "キー形式を認識できません",
		ServerPlaceholder:       "http://localhost:11434/v1",
		ServerHTTPWarn:          "暗号化されていないローカル接続です。",
		ServerHTTPPublicErr:     "公開アドレスには https:// を使用してください",
		Connect:                 "接続",
		VoiceSwitchSub:          "入力の代わりに話す",
		Language:                "言語",
		LanguageAuto:            "自動",
		LanguageSearchPH:        "言語を検索…",
		ListenWhenOpened:        "開いたときに聞き取りを開始",
		LocalSTTFmt:             "%s で音声をテキストに変換",
		LocalSTTSub:             "音声は保存・送信されません",
		WhoHearsLocalFmt:        "聞き手：%s のみ",
		WhoHearsProviderFmt:     "聞き手：%s",
		AskMattersTitle:         "重要な操作のみ",
		AskMattersSub:           "移動・送信・購入・削除・録画。",
		AskEveryTitle:           "すべてのクリックと入力",
		AskEverySub:             "各ステップを承認します。",
		AskNeverTitle:           "確認しない",
		AskNeverSub:             "確認なしで実行します。",
		AskNeverWarn:            "誤操作の可能性があります。停止はいつでも可能です。",
		AskAlwaysStopHint:       "いつでも停止と言うか押せます。",
		PermMic:                 "マイク",
		PermMicSub:              "音声を聞き取るため",
		PermClickType:           "クリックと入力",
		PermClickTypeSub:        "依頼された時のみ使用",
		PermSeeScreen:           "画面を見る",
		PermSeeScreenSub:        "ボタンを見つけるため",
		TestStaysLocalFmt:       "チェックは %s 内で行われます。",
		CheckTitle:              "PC チェック",
		CheckFooterFmt:          "入力や録音は行いません。結果は %s に留まります。",
		ShortcutHint:            "どのアプリからでも開閉できます。",
		ShortcutRecordHint:      "新しいショートカットを押してください。",
		ShortcutTakenFmt:        "%s は既に使用されています。",
		ShortcutUseFallback:     "代替キーを使う",
		MoreWhatYouCanSay:       "使えるコマンド",
		MoreWhatYouCanSaySub:    "AI を使わない高速コマンド",
		MoreInstructions:        "カスタム指示",
		MoreInstructionsSub:     "動作方針を指定",
		MoreInstructionsWarnFmt: "%s に送信されます。パスワードは書かないでください。",
		MoreScreenShare:         "終了まで共有する画面",
		MoreScreenUsing:         "使用中の画面",
		MoreOneWindow:           "1 つのウィンドウのみ",
		MoreOneWindowSub:        "他のウィンドウを隠します。",
		MoreOneWindowOnSub:      "対象ウィンドウを開いて「use this window」と入力します。",
		MoreSlowerMouse:         "マウスをゆっくり動かす",
		MoreSlowerMouseSub:      "動きを追いやすくします",
		MoreShareBtnNames:       "ボタン名を共有",
		MoreShareBtnNamesSub:    "位置特定を助けます。個人情報が含まれる場合があります。",
		MorePauseMouse:          "マウス移動で一時停止",
		MorePauseEasily:         "敏感",
		MorePauseNormal:         "標準",
		MorePauseLess:           "鈍感",
		MoreUpdates:             "アップデート",
		MoreUpdatesUpToDate:     "最新です",
		MoreUpdatesDaily:        "毎日自動で更新を確認",
		MoreUpdatesGitHubNote:   "GitHub に接続します。個人データは送信されません。",
		MoreSetUpAgain:          "セットアップをやり直す",
		TrayAsk:                 "Dive Makeup に聞く",
		TrayStartListening:      "聞き取り開始",
		TrayTurnOnMic:           "マイクをオンにする",
		TrayStop:                "停止",
		TraySettings:            "設定…",
		TrayCheckUpdates:        "アップデート確認",
		TrayRestartUpdate:       "再起動して更新",
		TrayQuit:                "Dive Makeup を終了",
		TrayMicIsOff:            "マイクがオフです",
		OffOfflineTitle:         "オフラインです",
		OffOfflineBodyFmt:       "ローカルコマンドは使えます。その他には %s が必要です。",
		OffKeyTitleFmt:          "%s がキーを受け付けませんでした",
		OffKeyBody:              "新しいキーを貼り付けて続行してください。",
		OffLimitTitle:           "上限に達しました",
		OffLimitBody:            "しばらく待つ か、別の AI に切り替えてください。",
		OffSignedOutTitle:       "サインアウトされました",
		OffSignedOutBody:        "データは失われていません。再度サインインしてください。",
		OffServerTitle:          "サーバーが応答しません",
		OffServerBody:           "サーバーの状態とアドレスを確認してください。",
		OffUnsureTitle:          "クリックを確認できませんでした",
		OffUnsureBody:           "二重クリックを避けるため停止しました。",
		OffProtectedTitle:       "保護されたウィンドウ",
		OffProtectedBody:        "この操作を手動で行い、続行してください。",
		LookAgain:               "もう一度見る",
	},
	LangKO: {
		AskPlaceholder:          "Dive Makeup에게 묻기…",
		FollowUpPlaceholder:     "추가 질문하기…",
		WaitingForYou:           "입력을 기다리는 중",
		RecordingFmt:            "녹화 중, %s / %s",
		PausedTookOver:          "일시 중지됨. 직접 제어 중입니다.",
		CarryOn:                 "계속",
		MissedTryAgain:          "잘 못 들었습니다. 다시 시도할까요?",
		NumbersPrompt:           "“Click 7”이라고 말해 보세요",
		LearningFmt:             "학습 중, %d / 8",
		Close:                   "닫기",
		Back:                    "뒤로",
		Save:                    "저장",
		Change:                  "변경",
		Cancel:                  "취소",
		OK:                      "확인",
		NotNow:                  "나중에",
		TryAgain:                "다시 시도",
		PasteNewKey:             "새 키 붙여넣기",
		UseAnotherAI:            "다른 AI 사용",
		SignIn:                  "로그인",
		CheckMyComputer:         "컴퓨터 확인",
		CheckAgain:              "다시 확인",
		CheckNow:                "지금 확인",
		Checking:                "확인 중…",
		Copy:                    "복사",
		Copied:                  "복사됨",
		Settings:                "설정",
		Suggested:               "추천",
		On:                      "켜짐",
		Off:                     "꺼짐",
		Ready:                   "준비됨",
		VersionPrefix:           "버전",
		MenuBar:                 "메뉴 막대",
		Dock:                    "Dock",
		Tray:                    "트레이",
		Taskbar:                 "작업 표시줄",
		Both:                    "모두",
		ThisMac:                 "이 Mac",
		ThisPC:                  "이 PC",
		ThisComputer:            "이 컴퓨터",
		RowYourAI:               "내 AI",
		RowVoice:                "음성",
		RowAskBefore:            "실행 전 확인",
		RowAccess:               "권한",
		RowShortcut:             "단축키",
		RowShowIn:               "표시 위치",
		RowOpenAtLogin:          "로그인 시 열기",
		RowMore:                 "더 보기",
		AINotConnected:          "연결되지 않음",
		VoiceLocalFmt:           "%s에서 로컬 변환",
		VoiceTextOnly:           "텍스트만",
		AskSummaryMatters:       "이동, 전송, 결제, 삭제",
		AskSummaryEvery:         "모든 클릭과 입력",
		AskSummaryNever:         "안 함",
		AccessAllOn:             "모두 켜짐",
		AccessMissingFmt:        "꺼짐: %s",
		SwitchAI:                "전환",
		Speed:                   "속도",
		SpeedNormal:             "보통",
		SpeedFast:               "빠름",
		SpeedFastHint:           "빠름 모드는 사용량이 더 많습니다",
		LiveConversation:        "실시간 대화",
		LiveConversationHint:    "AI 모델과 직접 음성으로 대화합니다",
		SwitchChatGPT:           "ChatGPT 사용",
		SwitchChatGPTSub:        "기존 계정으로 로그인",
		SwitchLocal:             "이 컴퓨터에 유지",
		SwitchLocalSub:          "비공개 및 오프라인",
		SwitchAPIKey:            "API 키 사용",
		SwitchAPIKeySub:         "OpenAI, Google, OpenRouter 등",
		SwitchServer:            "내 서버 연결",
		SwitchServerSub:         "OpenAI 호환 주소",
		KeyPlaceholder:          "API 키 붙여넣기",
		KeyRecognizedFmt:        "%s 인식됨",
		KeyAmbiguous:            "서비스를 선택하세요",
		KeyUnknown:              "알 수 없는 키 형식",
		ServerPlaceholder:       "http://localhost:11434/v1",
		ServerHTTPWarn:          "암호화되지 않은 로컬 연결입니다.",
		ServerHTTPPublicErr:     "공개 주소는 https://여야 합니다",
		Connect:                 "연결",
		VoiceSwitchSub:          "입력 대신 말하기",
		Language:                "언어",
		LanguageAuto:            "자동",
		LanguageSearchPH:        "언어 검색…",
		ListenWhenOpened:        "열 때 자동으로 듣기",
		LocalSTTFmt:             "%s에서 음성을 텍스트로 변환",
		LocalSTTSub:             "음성은 저장하거나 전송하지 않습니다",
		WhoHearsLocalFmt:        "듣는 대상: %s만",
		WhoHearsProviderFmt:     "듣는 대상: %s",
		AskMattersTitle:         "중요한 작업만",
		AskMattersSub:           "이동, 전송, 결제, 삭제 또는 녹화.",
		AskEveryTitle:           "모든 클릭과 입력",
		AskEverySub:             "각 단계를 직접 승인합니다.",
		AskNeverTitle:           "안 함",
		AskNeverSub:             "확인 없이 바로 실행합니다.",
		AskNeverWarn:            "잘못된 클릭으로 전송·결제·삭제될 수 있습니다. 언제든 중지할 수 있습니다.",
		AskAlwaysStopHint:       "언제든 중지라고 말하거나 누르세요.",
		PermMic:                 "마이크",
		PermMicSub:              "목소리를 듣기 위해",
		PermClickType:           "클릭 및 입력",
		PermClickTypeSub:        "요청한 경우에만 사용",
		PermSeeScreen:           "화면 보기",
		PermSeeScreenSub:        "올바른 버튼을 찾기 위해",
		TestStaysLocalFmt:       "검사는 %s에서만 진행됩니다.",
		CheckTitle:              "컴퓨터 확인",
		CheckFooterFmt:          "입력·클릭·녹음을 하지 않습니다. 결과는 %s에 남습니다.",
		ShortcutHint:            "어디서나 Dive Makeup을 열거나 숨깁니다.",
		ShortcutRecordHint:      "새 단축키를 누르세요.",
		ShortcutTakenFmt:        "%s은(는) 이미 사용 중입니다.",
		ShortcutUseFallback:     "대체 키 사용",
		MoreWhatYouCanSay:       "사용할 수 있는 명령",
		MoreWhatYouCanSaySub:    "AI 없이 바로 실행되는 명령",
		MoreInstructions:        "지침",
		MoreInstructionsSub:     "작업 방식 지정",
		MoreInstructionsWarnFmt: "요청과 함께 %s로 전송됩니다. 비밀번호를 적지 마세요.",
		MoreScreenShare:         "종료할 때까지 공유할 화면",
		MoreScreenUsing:         "사용 중인 화면",
		MoreOneWindow:           "하나의 창만",
		MoreOneWindowSub:        "다른 창은 보지 않습니다.",
		MoreOneWindowOnSub:      "대상 창에 초점을 맞추고 단축키를 열어 “use this window”라고 입력하세요.",
		MoreSlowerMouse:         "느린 마우스",
		MoreSlowerMouseSub:      "움직임을 쉽게 따라갈 수 있습니다",
		MoreShareBtnNames:       "버튼 이름 공유",
		MoreShareBtnNamesSub:    "위치를 찾기 쉽게 합니다. 개인 정보가 포함될 수 있습니다.",
		MorePauseMouse:          "마우스 이동 시 일시 중지",
		MorePauseEasily:         "민감하게",
		MorePauseNormal:         "보통",
		MorePauseLess:           "덜 민감하게",
		MoreUpdates:             "업데이트",
		MoreUpdatesUpToDate:     "최신 상태",
		MoreUpdatesDaily:        "매일 업데이트 확인",
		MoreUpdatesGitHubNote:   "GitHub에 연결하며 개인 데이터는 전송하지 않습니다.",
		MoreSetUpAgain:          "다시 설정",
		TrayAsk:                 "Dive Makeup에게 묻기",
		TrayStartListening:      "듣기 시작",
		TrayTurnOnMic:           "마이크 켜기",
		TrayStop:                "중지",
		TraySettings:            "설정…",
		TrayCheckUpdates:        "업데이트 확인",
		TrayRestartUpdate:       "재시작하여 업데이트",
		TrayQuit:                "Dive Makeup 종료",
		TrayMicIsOff:            "마이크가 꺼져 있음",
		OffOfflineTitle:         "오프라인 상태입니다",
		OffOfflineBodyFmt:       "로컬 명령은 계속 작동합니다. 그 외에는 %s이(가) 필요합니다.",
		OffKeyTitleFmt:          "%s이(가) 키를 거부했습니다",
		OffKeyBody:              "새 키를 붙여넣어 계속하세요.",
		OffLimitTitle:           "요금제 한도 도달",
		OffLimitBody:            "나중에 다시 시도하거나 다른 AI를 사용하세요.",
		OffSignedOutTitle:       "로그아웃됨",
		OffSignedOutBody:        "손실된 데이터는 없습니다. 다시 로그인하세요.",
		OffServerTitle:          "서버 응답 없음",
		OffServerBody:           "서버 실행 여부와 주소를 확인하세요.",
		OffUnsureTitle:          "클릭을 확인하지 못했습니다",
		OffUnsureBody:           "중복 클릭을 막기 위해 중지했습니다.",
		OffProtectedTitle:       "보호된 창",
		OffProtectedBody:        "직접 완료한 뒤 계속을 선택하세요.",
		LookAgain:               "다시 보기",
	},
	LangDE: {
		AskPlaceholder:          "Dive Makeup fragen…",
		FollowUpPlaceholder:     "Nachfragen…",
		WaitingForYou:           "Wartet auf dich",
		RecordingFmt:            "Aufnahme, %s von %s",
		PausedTookOver:          "Pausiert. Du hast übernommen.",
		CarryOn:                 "Weiter",
		MissedTryAgain:          "Nicht verstanden. Nochmal?",
		NumbersPrompt:           "Sag „Click 7“",
		LearningFmt:             "Lernt, %d von 8",
		Close:                   "Schließen",
		Back:                    "Zurück",
		Save:                    "Speichern",
		Change:                  "Ändern",
		Cancel:                  "Abbrechen",
		OK:                      "OK",
		NotNow:                  "Später",
		TryAgain:                "Nochmal",
		PasteNewKey:             "Neuen Schlüssel einfügen",
		UseAnotherAI:            "Andere KI nutzen",
		SignIn:                  "Anmelden",
		CheckMyComputer:         "Computer prüfen",
		CheckAgain:              "Erneut prüfen",
		CheckNow:                "Jetzt prüfen",
		Checking:                "Prüfe…",
		Copy:                    "Kopieren",
		Copied:                  "Kopiert",
		Settings:                "Einstellungen",
		Suggested:               "Empfohlen",
		On:                      "Ein",
		Off:                     "Aus",
		Ready:                   "Bereit",
		VersionPrefix:           "Version",
		MenuBar:                 "Menüleiste",
		Dock:                    "Dock",
		Tray:                    "Tray",
		Taskbar:                 "Taskleiste",
		Both:                    "Beides",
		ThisMac:                 "diesem Mac",
		ThisPC:                  "diesem PC",
		ThisComputer:            "diesem Computer",
		RowYourAI:               "Deine KI",
		RowVoice:                "Sprache",
		RowAskBefore:            "Vorher fragen",
		RowAccess:               "Zugriff",
		RowShortcut:             "Kurzbefehl",
		RowShowIn:               "Anzeigen in",
		RowOpenAtLogin:          "Bei Anmeldung öffnen",
		RowMore:                 "Mehr",
		AINotConnected:          "Nicht verbunden",
		VoiceLocalFmt:           "Auf %s in Text umgewandelt",
		VoiceTextOnly:           "Nur Text",
		AskSummaryMatters:       "Verschieben, Senden, Kaufen, Löschen",
		AskSummaryEvery:         "Jeder Klick und Tastendruck",
		AskSummaryNever:         "Nie",
		AccessAllOn:             "Alles ist ein",
		AccessMissingFmt:        "Aus: %s",
		SwitchAI:                "Wechseln",
		Speed:                   "Tempo",
		SpeedNormal:             "Normal",
		SpeedFast:               "Schnell",
		SpeedFastHint:           "Schnell verbraucht mehr Kontingent",
		LiveConversation:        "Live-Gespräch",
		LiveConversationHint:    "Direkt mit dem KI-Modell sprechen",
		SwitchChatGPT:           "ChatGPT nutzen",
		SwitchChatGPTSub:        "Mit deinem Konto anmelden",
		SwitchLocal:             "Lokal behalten",
		SwitchLocalSub:          "Privat und offline",
		SwitchAPIKey:            "API-Schlüssel nutzen",
		SwitchAPIKeySub:         "OpenAI, Google, OpenRouter und mehr",
		SwitchServer:            "Eigenen Server verbinden",
		SwitchServerSub:         "OpenAI-kompatible Adresse",
		KeyPlaceholder:          "API-Schlüssel einfügen",
		KeyRecognizedFmt:        "%s erkannt",
		KeyAmbiguous:            "Dienst für diesen Schlüssel wählen",
		KeyUnknown:              "Schlüsselformat unbekannt",
		ServerPlaceholder:       "http://localhost:11434/v1",
		ServerHTTPWarn:          "Unverschlüsselte lokale Verbindung.",
		ServerHTTPPublicErr:     "Öffentliche Adressen erfordern https://",
		Connect:                 "Verbinden",
		VoiceSwitchSub:          "Sprechen statt tippen",
		Language:                "Sprache",
		LanguageAuto:            "Automatisch",
		LanguageSearchPH:        "Sprache suchen…",
		ListenWhenOpened:        "Beim Öffnen zuhören",
		LocalSTTFmt:             "Sprache auf %s umwandeln",
		LocalSTTSub:             "Ton wird nie gespeichert oder gesendet",
		WhoHearsLocalFmt:        "Wer zuhört: nur %s",
		WhoHearsProviderFmt:     "Wer zuhört: %s",
		AskMattersTitle:         "Nur wenn es wichtig ist",
		AskMattersSub:           "Verschieben, Senden, Kaufen, Löschen oder Aufnahme.",
		AskEveryTitle:           "Jeder Klick und Tastendruck",
		AskEverySub:             "Langsamer. Du bestätigst jeden Schritt.",
		AskNeverTitle:           "Nie",
		AskNeverSub:             "Dive Makeup handelt ohne Nachfrage.",
		AskNeverWarn:            "Ein falscher Klick kann etwas senden, kaufen oder löschen. Stopp wirkt immer.",
		AskAlwaysStopHint:       "Du kannst jederzeit Stopp sagen oder drücken.",
		PermMic:                 "Mikrofon",
		PermMicSub:              "Um dich zu hören",
		PermClickType:           "Klicken und Tippen",
		PermClickTypeSub:        "Nur wenn du darum bittest",
		PermSeeScreen:           "Bildschirm sehen",
		PermSeeScreenSub:        "Um den richtigen Knopf zu finden",
		TestStaysLocalFmt:       "Der Test bleibt auf %s.",
		CheckTitle:              "Computer-Check",
		CheckFooterFmt:          "Kein Tippen, Klicken oder Aufnehmen. Ergebnisse bleiben auf %s.",
		ShortcutHint:            "Öffnet und verbirgt Dive Makeup aus jeder App.",
		ShortcutRecordHint:      "Neuen Kurzbefehl drücken.",
		ShortcutTakenFmt:        "%s ist bereits belegt.",
		ShortcutUseFallback:     "Alternative nutzen",
		MoreWhatYouCanSay:       "Was du sagen kannst",
		MoreWhatYouCanSaySub:    "Schnelle Befehle ohne KI",
		MoreInstructions:        "Anweisungen",
		MoreInstructionsSub:     "Wie Dive Makeup mit dir arbeiten soll",
		MoreInstructionsWarnFmt: "Wird an %s gesendet. Keine Passwörter eingeben.",
		MoreScreenShare:         "Bildschirm bis zum Beenden",
		MoreScreenUsing:         "Aktueller Bildschirm",
		MoreOneWindow:           "Nur ein Fenster",
		MoreOneWindowSub:        "Andere Fenster ausblenden.",
		MoreOneWindowOnSub:      "Fenster fokussieren, Leiste öffnen und „use this window“ eingeben.",
		MoreSlowerMouse:         "Langsamere Maus",
		MoreSlowerMouseSub:      "Damit du folgen kannst",
		MoreShareBtnNames:       "Schaltflächennamen teilen",
		MoreShareBtnNamesSub:    "Hilft beim Finden. Namen können private Texte enthalten.",
		MorePauseMouse:          "Bei Mausbewegung pausieren",
		MorePauseEasily:         "Schnell",
		MorePauseNormal:         "Normal",
		MorePauseLess:           "Selten",
		MoreUpdates:             "Updates",
		MoreUpdatesUpToDate:     "Aktuell",
		MoreUpdatesDaily:        "Täglich nach Updates suchen",
		MoreUpdatesGitHubNote:   "Verbindung mit GitHub. Keine persönlichen Daten.",
		MoreSetUpAgain:          "Erneut einrichten",
		TrayAsk:                 "Dive Makeup fragen",
		TrayStartListening:      "Zuhören starten",
		TrayTurnOnMic:           "Mikrofon einschalten",
		TrayStop:                "Stopp",
		TraySettings:            "Einstellungen…",
		TrayCheckUpdates:        "Nach Updates suchen",
		TrayRestartUpdate:       "Neu starten für Update",
		TrayQuit:                "Dive Makeup beenden",
		TrayMicIsOff:            "Mikrofon ist aus",
		OffOfflineTitle:         "Du bist offline",
		OffOfflineBodyFmt:       "Schnellbefehle funktionieren weiter. Sonst wird %s benötigt.",
		OffKeyTitleFmt:          "%s hat den Schlüssel abgelehnt",
		OffKeyBody:              "Füge einen neuen Schlüssel ein, um fortzufahren.",
		OffLimitTitle:           "Limit erreicht",
		OffLimitBody:            "Später erneut versuchen oder KI wechseln.",
		OffSignedOutTitle:       "Abgemeldet",
		OffSignedOutBody:        "Nichts ging verloren. Melde dich erneut an.",
		OffServerTitle:          "Server antwortet nicht",
		OffServerBody:           "Prüfe, ob der Server läuft und die Adresse stimmt.",
		OffUnsureTitle:          "Klick nicht bestätigt",
		OffUnsureBody:           "Dive Makeup hat gestoppt, statt zweimal zu klicken.",
		OffProtectedTitle:       "Geschütztes Fenster",
		OffProtectedBody:        "Erledige diesen Schritt selbst und wähle Weiter.",
		LookAgain:               "Erneut ansehen",
	},
	LangES: {
		AskPlaceholder:          "Pregunta a Dive Makeup…",
		FollowUpPlaceholder:     "Haz otra pregunta…",
		WaitingForYou:           "Esperándote",
		RecordingFmt:            "Grabando, %s de %s",
		PausedTookOver:          "En pausa. Tomaste el control.",
		CarryOn:                 "Continuar",
		MissedTryAgain:          "No te entendí. ¿Otra vez?",
		NumbersPrompt:           "Di «Click 7»",
		LearningFmt:             "Aprendiendo, %d de 8",
		Close:                   "Cerrar",
		Back:                    "Atrás",
		Save:                    "Guardar",
		Change:                  "Cambiar",
		Cancel:                  "Cancelar",
		OK:                      "OK",
		NotNow:                  "Ahora no",
		TryAgain:                "Reintentar",
		PasteNewKey:             "Pegar clave nueva",
		UseAnotherAI:            "Usar otra IA",
		SignIn:                  "Iniciar sesión",
		CheckMyComputer:         "Revisar mi equipo",
		CheckAgain:              "Revisar de nuevo",
		CheckNow:                "Buscar ahora",
		Checking:                "Buscando…",
		Copy:                    "Copiar",
		Copied:                  "Copiado",
		Settings:                "Ajustes",
		Suggested:               "Sugerido",
		On:                      "Activado",
		Off:                     "Desactivado",
		Ready:                   "Listo",
		VersionPrefix:           "Versión",
		MenuBar:                 "Barra de menús",
		Dock:                    "Dock",
		Tray:                    "Bandeja",
		Taskbar:                 "Barra de tareas",
		Both:                    "Ambos",
		ThisMac:                 "este Mac",
		ThisPC:                  "este PC",
		ThisComputer:            "este equipo",
		RowYourAI:               "Tu IA",
		RowVoice:                "Voz",
		RowAskBefore:            "Preguntar antes",
		RowAccess:               "Acceso",
		RowShortcut:             "Atajo",
		RowShowIn:               "Mostrar en",
		RowOpenAtLogin:          "Abrir al iniciar",
		RowMore:                 "Más",
		AINotConnected:          "Sin conectar",
		VoiceLocalFmt:           "Convertida a texto en %s",
		VoiceTextOnly:           "Solo texto",
		AskSummaryMatters:       "Mover, enviar, comprar, borrar",
		AskSummaryEvery:         "Cada clic y tecla",
		AskSummaryNever:         "Nunca",
		AccessAllOn:             "Todo activado",
		AccessMissingFmt:        "Desactivado: %s",
		SwitchAI:                "Cambiar",
		Speed:                   "Velocidad",
		SpeedNormal:             "Normal",
		SpeedFast:               "Rápido",
		SpeedFastHint:           "Rápido consume más tu plan",
		LiveConversation:        "Conversación en vivo",
		LiveConversationHint:    "Habla directo con tu modelo de IA",
		SwitchChatGPT:           "Usar ChatGPT",
		SwitchChatGPTSub:        "Inicia sesión con tu cuenta",
		SwitchLocal:             "Mantener en este equipo",
		SwitchLocalSub:          "Privado y sin conexión",
		SwitchAPIKey:            "Usar clave API",
		SwitchAPIKeySub:         "OpenAI, Google, OpenRouter y más",
		SwitchServer:            "Conectar servidor propio",
		SwitchServerSub:         "Dirección compatible con OpenAI",
		KeyPlaceholder:          "Pega la clave API",
		KeyRecognizedFmt:        "%s reconocido",
		KeyAmbiguous:            "Elige qué servicio emitió la clave",
		KeyUnknown:              "Formato de clave no reconocido",
		ServerPlaceholder:       "http://localhost:11434/v1",
		ServerHTTPWarn:          "Conexión local sin cifrar.",
		ServerHTTPPublicErr:     "Las direcciones públicas requieren https://",
		Connect:                 "Conectar",
		VoiceSwitchSub:          "Habla en lugar de escribir",
		Language:                "Idioma",
		LanguageAuto:            "Automático",
		LanguageSearchPH:        "Buscar idioma…",
		ListenWhenOpened:        "Escuchar al abrir Dive Makeup",
		LocalSTTFmt:             "Convertir voz a texto en %s",
		LocalSTTSub:             "El audio nunca se guarda ni envía",
		WhoHearsLocalFmt:        "Quién te oye: solo %s",
		WhoHearsProviderFmt:     "Quién te oye: %s",
		AskMattersTitle:         "Solo cuando importa",
		AskMattersSub:           "Mover, enviar, comprar, borrar o grabar.",
		AskEveryTitle:           "Cada clic y tecla",
		AskEverySub:             "Más lento. Apruebas cada paso.",
		AskNeverTitle:           "Nunca",
		AskNeverSub:             "Actúa sin preguntarte.",
		AskNeverWarn:            "Un clic erróneo podría enviar, comprar o borrar. Detener funciona siempre.",
		AskAlwaysStopHint:       "Siempre puedes decir o pulsar Detener.",
		PermMic:                 "Micrófono",
		PermMicSub:              "Para escucharte",
		PermClickType:           "Clic y escritura",
		PermClickTypeSub:        "Solo cuando lo pides",
		PermSeeScreen:           "Ver tu pantalla",
		PermSeeScreenSub:        "Para encontrar el botón",
		TestStaysLocalFmt:       "La prueba se queda en %s.",
		CheckTitle:              "Revisión del equipo",
		CheckFooterFmt:          "Sin escribir, clicar ni grabar. Los resultados quedan en %s.",
		ShortcutHint:            "Abre y oculta Dive Makeup desde cualquier app.",
		ShortcutRecordHint:      "Pulsa el nuevo atajo ahora.",
		ShortcutTakenFmt:        "%s ya está en uso.",
		ShortcutUseFallback:     "Usar alternativo",
		MoreWhatYouCanSay:       "Qué puedes decir",
		MoreWhatYouCanSaySub:    "Comandos rápidos sin IA",
		MoreInstructions:        "Instrucciones",
		MoreInstructionsSub:     "Cómo trabajar contigo",
		MoreInstructionsWarnFmt: "Se envía a %s. No pongas contraseñas.",
		MoreScreenShare:         "Pantalla hasta salir",
		MoreScreenUsing:         "Pantalla en uso",
		MoreOneWindow:           "Solo una ventana",
		MoreOneWindowSub:        "Oculta las demás ventanas.",
		MoreOneWindowOnSub:      "Enfoca la ventana, abre la barra y escribe «use this window».",
		MoreSlowerMouse:         "Ratón más lento",
		MoreSlowerMouseSub:      "Para seguirlo fácilmente",
		MoreShareBtnNames:       "Compartir nombres de botones",
		MoreShareBtnNamesSub:    "Ayuda a la IA. Los nombres pueden incluir texto privado.",
		MorePauseMouse:          "Pausar al mover el ratón",
		MorePauseEasily:         "Fácil",
		MorePauseNormal:         "Normal",
		MorePauseLess:           "Menos",
		MoreUpdates:             "Actualizaciones",
		MoreUpdatesUpToDate:     "Actualizado",
		MoreUpdatesDaily:        "Buscar cada día",
		MoreUpdatesGitHubNote:   "Conecta con GitHub sin datos personales.",
		MoreSetUpAgain:          "Configurar de nuevo",
		TrayAsk:                 "Pregunta a Dive Makeup",
		TrayStartListening:      "Empezar a escuchar",
		TrayTurnOnMic:           "Activar micrófono",
		TrayStop:                "Detener",
		TraySettings:            "Ajustes…",
		TrayCheckUpdates:        "Buscar actualizaciones",
		TrayRestartUpdate:       "Reiniciar para actualizar",
		TrayQuit:                "Salir de Dive Makeup",
		TrayMicIsOff:            "Micrófono desactivado",
		OffOfflineTitle:         "Sin conexión",
		OffOfflineBodyFmt:       "Los comandos rápidos siguen activos. Lo demás requiere %s.",
		OffKeyTitleFmt:          "%s no aceptó tu clave",
		OffKeyBody:              "Pega una nueva clave para continuar.",
		OffLimitTitle:           "Límite del plan alcanzado",
		OffLimitBody:            "Intenta más tarde o cambia de IA.",
		OffSignedOutTitle:       "Sesión cerrada",
		OffSignedOutBody:        "No se perdió nada. Inicia sesión de nuevo.",
		OffServerTitle:          "El servidor no responde",
		OffServerBody:           "Comprueba el servidor y la dirección.",
		OffUnsureTitle:          "No se pudo confirmar el clic",
		OffUnsureBody:           "Se detuvo para no hacer doble clic.",
		OffProtectedTitle:       "Ventana protegida",
		OffProtectedBody:        "Haz este paso manualmente y pulsa Continuar.",
		LookAgain:               "Mirar de nuevo",
	},
	LangFR: {
		AskPlaceholder:          "Demander à Dive Makeup…",
		FollowUpPlaceholder:     "Poser une question…",
		WaitingForYou:           "En attente",
		RecordingFmt:            "Enregistrement, %s / %s",
		PausedTookOver:          "En pause. Vous avez la main.",
		CarryOn:                 "Continuer",
		MissedTryAgain:          "Pas compris. Réessayer ?",
		NumbersPrompt:           "Dites « Click 7 »",
		LearningFmt:             "Apprentissage, %d / 8",
		Close:                   "Fermer",
		Back:                    "Retour",
		Save:                    "Enregistrer",
		Change:                  "Changer",
		Cancel:                  "Annuler",
		OK:                      "OK",
		NotNow:                  "Plus tard",
		TryAgain:                "Réessayer",
		PasteNewKey:             "Coller une nouvelle clé",
		UseAnotherAI:            "Utiliser une autre IA",
		SignIn:                  "Connexion",
		CheckMyComputer:         "Vérifier mon ordinateur",
		CheckAgain:              "Revérifier",
		CheckNow:                "Vérifier",
		Checking:                "Vérification…",
		Copy:                    "Copier",
		Copied:                  "Copié",
		Settings:                "Réglages",
		Suggested:               "Suggéré",
		On:                      "Activé",
		Off:                     "Désactivé",
		Ready:                   "Prêt",
		VersionPrefix:           "Version",
		MenuBar:                 "Barre des menus",
		Dock:                    "Dock",
		Tray:                    "Zone de notif.",
		Taskbar:                 "Barre des tâches",
		Both:                    "Les deux",
		ThisMac:                 "ce Mac",
		ThisPC:                  "ce PC",
		ThisComputer:            "cet ordinateur",
		RowYourAI:               "Votre IA",
		RowVoice:                "Voix",
		RowAskBefore:            "Demander avant",
		RowAccess:               "Accès",
		RowShortcut:             "Raccourci",
		RowShowIn:               "Afficher dans",
		RowOpenAtLogin:          "Ouvrir à la session",
		RowMore:                 "Plus",
		AINotConnected:          "Non connecté",
		VoiceLocalFmt:           "Transcrit sur %s",
		VoiceTextOnly:           "Texte seul",
		AskSummaryMatters:       "Déplacer, envoyer, acheter, supprimer",
		AskSummaryEvery:         "Chaque clic et touche",
		AskSummaryNever:         "Jamais",
		AccessAllOn:             "Tout est activé",
		AccessMissingFmt:        "Désactivé : %s",
		SwitchAI:                "Changer",
		Speed:                   "Vitesse",
		SpeedNormal:             "Normal",
		SpeedFast:               "Rapide",
		SpeedFastHint:           "Rapide consomme davantage",
		LiveConversation:        "Conversation en direct",
		LiveConversationHint:    "Parlez directement au modèle IA",
		SwitchChatGPT:           "Utiliser ChatGPT",
		SwitchChatGPTSub:        "Connexion avec votre compte",
		SwitchLocal:             "Garder sur cet appareil",
		SwitchLocalSub:          "Privé et hors ligne",
		SwitchAPIKey:            "Utiliser une clé API",
		SwitchAPIKeySub:         "OpenAI, Google, OpenRouter…",
		SwitchServer:            "Serveur personnel",
		SwitchServerSub:         "Adresse compatible OpenAI",
		KeyPlaceholder:          "Coller la clé API",
		KeyRecognizedFmt:        "%s reconnu",
		KeyAmbiguous:            "Choisissez le service émetteur",
		KeyUnknown:              "Format de clé non reconnu",
		ServerPlaceholder:       "http://localhost:11434/v1",
		ServerHTTPWarn:          "Connexion locale non chiffrée.",
		ServerHTTPPublicErr:     "Les adresses publiques exigent https://",
		Connect:                 "Connecter",
		VoiceSwitchSub:          "Parler au lieu de taper",
		Language:                "Langue",
		LanguageAuto:            "Automatique",
		LanguageSearchPH:        "Rechercher…",
		ListenWhenOpened:        "Écouter à l’ouverture",
		LocalSTTFmt:             "Transcrire la voix sur %s",
		LocalSTTSub:             "L’audio n’est ni enregistré ni envoyé",
		WhoHearsLocalFmt:        "Qui entend : %s uniquement",
		WhoHearsProviderFmt:     "Qui entend : %s",
		AskMattersTitle:         "Seulement si important",
		AskMattersSub:           "Déplacer, envoyer, acheter, supprimer ou enregistrer.",
		AskEveryTitle:           "Chaque clic et touche",
		AskEverySub:             "Plus lent. Vous approuvez chaque étape.",
		AskNeverTitle:           "Jamais",
		AskNeverSub:             "Agit sans demander.",
		AskNeverWarn:            "Un faux clic peut envoyer, acheter ou supprimer. Arrêter fonctionne toujours.",
		AskAlwaysStopHint:       "Vous pouvez toujours dire ou presser Arrêter.",
		PermMic:                 "Microphone",
		PermMicSub:              "Pour vous entendre",
		PermClickType:           "Cliquer et saisir",
		PermClickTypeSub:        "Seulement à votre demande",
		PermSeeScreen:           "Voir votre écran",
		PermSeeScreenSub:        "Pour trouver le bon bouton",
		TestStaysLocalFmt:       "Le test reste sur %s.",
		CheckTitle:              "Vérification",
		CheckFooterFmt:          "Sans saisie ni enregistrement. Résultats locaux sur %s.",
		ShortcutHint:            "Ouvre et masque Dive Makeup partout.",
		ShortcutRecordHint:      "Appuyez sur le nouveau raccourci.",
		ShortcutTakenFmt:        "%s est déjà utilisé.",
		ShortcutUseFallback:     "Utiliser la variante",
		MoreWhatYouCanSay:       "Ce que vous pouvez dire",
		MoreWhatYouCanSaySub:    "Commandes rapides sans IA",
		MoreInstructions:        "Instructions",
		MoreInstructionsSub:     "Comment travailler avec vous",
		MoreInstructionsWarnFmt: "Envoyé à %s. Aucun mot de passe.",
		MoreScreenShare:         "Écran partagé jusqu’à quitter",
		MoreScreenUsing:         "Écran actuel",
		MoreOneWindow:           "Une seule fenêtre",
		MoreOneWindowSub:        "Masque les autres fenêtres.",
		MoreOneWindowOnSub:      "Activez la fenêtre puis saisissez « use this window ».",
		MoreSlowerMouse:         "Souris plus lente",
		MoreSlowerMouseSub:      "Pour mieux suivre",
		MoreShareBtnNames:       "Partager le nom des boutons",
		MoreShareBtnNamesSub:    "Aide l’IA. Peut contenir du texte privé.",
		MorePauseMouse:          "Pause si la souris bouge",
		MorePauseEasily:         "Facilement",
		MorePauseNormal:         "Normal",
		MorePauseLess:           "Moins",
		MoreUpdates:             "Mises à jour",
		MoreUpdatesUpToDate:     "À jour",
		MoreUpdatesDaily:        "Vérifier chaque jour",
		MoreUpdatesGitHubNote:   "Connexion à GitHub sans données personnelles.",
		MoreSetUpAgain:          "Reconfigurer",
		TrayAsk:                 "Demander à Dive Makeup",
		TrayStartListening:      "Commencer l’écoute",
		TrayTurnOnMic:           "Activer le micro",
		TrayStop:                "Arrêter",
		TraySettings:            "Réglages…",
		TrayCheckUpdates:        "Vérifier les mises à jour",
		TrayRestartUpdate:       "Redémarrer pour mettre à jour",
		TrayQuit:                "Quitter Dive Makeup",
		TrayMicIsOff:            "Microphone désactivé",
		OffOfflineTitle:         "Vous êtes hors ligne",
		OffOfflineBodyFmt:       "Les commandes rapides restent actives. Le reste requiert %s.",
		OffKeyTitleFmt:          "%s a refusé votre clé",
		OffKeyBody:              "Collez une nouvelle clé pour continuer.",
		OffLimitTitle:           "Limite atteinte",
		OffLimitBody:            "Réessayez plus tard ou changez d’IA.",
		OffSignedOutTitle:       "Déconnecté",
		OffSignedOutBody:        "Rien n’est perdu. Reconnectez-vous.",
		OffServerTitle:          "Serveur injoignable",
		OffServerBody:           "Vérifiez le serveur et l’adresse.",
		OffUnsureTitle:          "Clic non confirmé",
		OffUnsureBody:           "Arrêté pour éviter un double clic.",
		OffProtectedTitle:       "Fenêtre protégée",
		OffProtectedBody:        "Faites cette étape puis choisissez Continuer.",
		LookAgain:               "Regarder encore",
	},
}
