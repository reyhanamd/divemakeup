package ui

import (
	"math"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// osRGBA constructs a straight-alpha sRGB Color from exact 8-bit hex channels (#RRGGBBAA).
// Uses s.RGBA so MyGo's unexported style.Color.set flag is true for backgrounds, borders, and text.
func osRGBA(r, g, b, a uint8) s.Color {
	return s.RGBA(r, g, b, float32(a)/255.0)
}

// Opensky v0.9.9 exact 27-token Night-Blue palette (design/tokens.json).
// Every Opensky surface stays Night-Blue with white ink across both light and dark OS modes.
var (
	osText          = osRGBA(0xff, 0xff, 0xff, 0xff) // #ffffff
	osText2         = osRGBA(0xd3, 0xe3, 0xfa, 0xd9) // #d3e3fad9
	osText3         = osRGBA(0xc9, 0xdc, 0xf8, 0xb8) // #c9dcf8b8
	osOnLight       = osRGBA(0x0a, 0x23, 0x50, 0xff) // #0a2350
	osSurfaceTop    = osRGBA(0x22, 0x36, 0x5f, 0xf7) // #22365ff7
	osSurfaceBottom = osRGBA(0x10, 0x1c, 0x3a, 0xfa) // #101c3afa
	osSurfaceSolid  = osRGBA(0x1a, 0x2a, 0x4d, 0xff) // #1a2a4d
	osWell          = osRGBA(0x04, 0x10, 0x2c, 0x99) // #04102c99
	osLine          = osRGBA(0xff, 0xff, 0xff, 0x1f) // #ffffff1f
	osFill          = osRGBA(0xff, 0xff, 0xff, 0x1c) // #ffffff1c
	osFillHover     = osRGBA(0xff, 0xff, 0xff, 0x30) // #ffffff30
	osPrimary       = osRGBA(0xff, 0xff, 0xff, 0xff) // #ffffff
	osAccent        = osRGBA(0x17, 0x63, 0xe6, 0xff) // #1763e6
	osSky           = osRGBA(0x26, 0x8b, 0xff, 0xff) // #268bff
	osIce           = osRGBA(0x66, 0xd7, 0xff, 0xff) // #66d7ff
	osIndigo        = osRGBA(0x38, 0x44, 0xdf, 0xff) // #3844df
	osOK            = osRGBA(0x4f, 0xe0, 0xb0, 0xff) // #4fe0b0
	osWarn          = osRGBA(0xff, 0xc8, 0x61, 0xff) // #ffc861
	osStop          = osRGBA(0xff, 0x8d, 0x85, 0xff) // #ff8d85
	osShadow        = osRGBA(0x02, 0x07, 0x15, 0xa6) // #020715a6
	osGlow          = osRGBA(0x7c, 0xc4, 0xff, 0x80) // #7cc4ff80
	osOutline       = osRGBA(0xff, 0xff, 0xff, 0x80) // #ffffff80
	osOff           = osRGBA(0x59, 0x63, 0x7a, 0xff) // #59637a
	osKeyFace       = osRGBA(0xd7, 0xe7, 0xfa, 0xff) // #d7e7fa
	osKeySide       = osRGBA(0x7f, 0x9f, 0xc6, 0xff) // #7f9fc6
	osDaylight      = osRGBA(0xee, 0xf6, 0xff, 0xff) // #eef6ff
	osOnLight2      = osRGBA(0x2b, 0x4a, 0x76, 0xff) // #2b4a76

	// Opaque Night-Blue structural bases derived from surface-top / surface-bottom for non-translucent layers.
	osSurfaceTopOpaque    = osRGBA(0x22, 0x36, 0x5f, 0xff)
	osSurfaceBottomOpaque = osRGBA(0x10, 0x1c, 0x3a, 0xff)
	osSurfaceSidebar      = osRGBA(0x13, 0x20, 0x40, 0xff)
	osSurfaceHoverOpaque  = osRGBA(0x2c, 0x43, 0x73, 0xff)
)

// Opensky typography scale (minimum real app text is strictly 13px).
const (
	osTypeDisplay float32 = 36
	osTypeTitle   float32 = 26
	osTypeHeading float32 = 17
	osTypeLead    float32 = 16
	osTypeBody    float32 = 15
	osTypeLabel   float32 = 14
	osTypeCaption float32 = 13
)

// Opensky spacing scale (4px grid) and Setup geometry constants.
const (
	osSpace1 float32 = 4
	osSpace2 float32 = 8
	osSpace3 float32 = 12
	osSpace4 float32 = 16
	osSpace5 float32 = 20
	osSpace6 float32 = 24
	osSpace8 float32 = 40

	osSetupWidth         = 720
	osSetupHeight        = 596
	osSetupContentIndent = 72
)

// Opensky motion durations (ease-out cubic-bezier(0.2, 0.8, 0.2, 1), zero bounce).
const (
	osMotionQuick  = 200 * time.Millisecond
	osMotionMove   = 400 * time.Millisecond
	osMotionArrive = 700 * time.Millisecond
	osMotionClimb  = 1400 * time.Millisecond
)

// osEaseOutCubicBezier evaluates CSS cubic-bezier(0.2, 0.8, 0.2, 1) deterministically.
func osEaseOutCubicBezier(t float64) float64 {
	if t <= 0 {
		return 0
	}
	if t >= 1 {
		return 1
	}
	const (
		x1, y1 = 0.2, 0.8
		x2, y2 = 0.2, 1.0
	)
	bx := func(u float64) float64 {
		m := 1 - u
		return 3*m*m*u*x1 + 3*m*u*u*x2 + u*u*u
	}
	dbx := func(u float64) float64 {
		m := 1 - u
		return 3*m*m*x1 + 6*m*u*(x2-x1) + 3*u*u*(1-x2)
	}
	by := func(u float64) float64 {
		m := 1 - u
		return 3*m*m*u*y1 + 3*m*u*u*y2 + u*u*u
	}
	u := t
	for i := 0; i < 6; i++ {
		err := bx(u) - t
		if math.Abs(err) < 1e-6 {
			return by(u)
		}
		d := dbx(u)
		if math.Abs(d) < 1e-6 {
			break
		}
		u -= err / d
		if u < 0 || u > 1 {
			break
		}
	}
	lo, hi := 0.0, 1.0
	for i := 0; i < 16; i++ {
		mid := 0.5 * (lo + hi)
		if bx(mid) < t {
			lo = mid
		} else {
			hi = mid
		}
	}
	return by(0.5 * (lo + hi))
}

// openskyContrastPair records one normative tokens.json contrast.pairs requirement.
type openskyContrastPair struct {
	Name   string
	Fg     s.Color
	Bg     s.Color
	MinRat float64
}

// openskyContrastPairs returns all 14 exact Opensky tokens.json contrast pairs.
func openskyContrastPairs() []openskyContrastPair {
	return []openskyContrastPair{
		{"text on surface-top", osText, osSurfaceTop, 7.0},
		{"text-2 on surface-top", osText2, osSurfaceTop, 4.5},
		{"text-3 on surface-top", osText3, osSurfaceTop, 4.5},
		{"text-2 on surface-bottom", osText2, osSurfaceBottom, 4.5},
		{"text on accent", osText, osAccent, 4.5},
		{"on-light on primary", osOnLight, osPrimary, 7.0},
		{"ok on surface-top", osOK, osSurfaceTop, 3.0},
		{"warn on surface-top", osWarn, osSurfaceTop, 4.5},
		{"stop on surface-top", osStop, osSurfaceTop, 4.5},
		{"ice on surface-top", osIce, osSurfaceTop, 3.0},
		{"on-light on key-face", osOnLight, osKeyFace, 4.5},
		{"on-light on daylight", osOnLight, osDaylight, 4.5},
		{"on-light-2 on daylight", osOnLight2, osDaylight, 4.5},
		{"primary on off", osPrimary, osOff, 3.0},
	}
}

// openskySurfaceColor returns solid #1a2a4d when reduceTransparency is active.
func openskySurfaceColor(reduceTransparency bool) s.Color {
	if reduceTransparency {
		return osSurfaceSolid
	}
	return osSurfaceTop
}

// Package-level Opensky gradients (declared once per MyGo Gradient identity guidance).
var (
	gradOpenskySurface = &ui.LinearGradient{
		From:  osSurfaceTop,
		To:    osSurfaceBottom,
		Angle: 180,
		Oklab: true,
	}
	gradOpenskyBrand = &ui.LinearGradient{
		From:  osSky,
		To:    osIndigo,
		Angle: 150,
		Oklab: true,
	}
	gradOpenskyBrandHover = &ui.LinearGradient{
		From:  osRGBA(0x3a, 0x99, 0xff, 0xff),
		To:    osRGBA(0x42, 0x4f, 0xe8, 0xff),
		Angle: 150,
		Oklab: true,
	}
	gradOpenskyHeroCard = &ui.LinearGradient{
		From:  osRGBA(0x30, 0x94, 0xff, 0xff),
		To:    osRGBA(0x34, 0x4a, 0xe0, 0xff),
		Angle: 155,
		Oklab: true,
	}
	gradOpenskyHeroCardHover = &ui.LinearGradient{
		From:  osRGBA(0x3d, 0x9d, 0xff, 0xff),
		To:    osRGBA(0x3e, 0x55, 0xea, 0xff),
		Angle: 155,
		Oklab: true,
	}
	gradOpenskyMic = &ui.LinearGradient{
		From:  osRGBA(0x5f, 0xb8, 0xff, 0xff),
		To:    osRGBA(0x35, 0x52, 0xe8, 0xff),
		Angle: 160,
		Oklab: true,
	}
	gradOpenskyMicHover = &ui.LinearGradient{
		From:  osRGBA(0x74, 0xc3, 0xff, 0xff),
		To:    osRGBA(0x3f, 0x5f, 0xf2, 0xff),
		Angle: 160,
		Oklab: true,
	}
	gradOpenskyAppIcon = &ui.LinearGradient{
		From:  osRGBA(0x1f, 0x98, 0xff, 0xff),
		To:    osRGBA(0x47, 0x49, 0xf0, 0xff),
		Angle: 145,
		Oklab: true,
	}
)

// Opensky elevation shadows (single soft outer shadow per surface; zero nested card shadows).
var (
	shadowOpenskySurface = s.BoxShadow{
		X: 0, Y: 14, Blur: 32, Spread: -6,
		Color: osShadow,
	}
	shadowOpenskyPrimary = s.BoxShadow{
		X: 0, Y: 6, Blur: 22, Spread: -4,
		Color: osGlow,
	}
	shadowOpenskyKeycap = s.BoxShadow{
		X: 0, Y: 14, Blur: 28, Spread: -6,
		Color: osShadow,
	}
)

// Shared Opensky surface & control styles (strictly >= 13px typography).
var (
	styleOpenskyPrimaryBtn = s.Of(
		s.Height(42),
		s.Padding(s.Pad(0, 22)),
		s.Gap(8),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Background(osPrimary),
		s.TextColor(osOnLight),
		s.FontSize(osTypeBody),
		s.FontWeight(s.Semibold),
		s.Shadow(shadowOpenskyPrimary),
		s.Cursor(s.CursorPointer),
		motionState,
		s.Hover(s.Background(osKeyFace)),
		s.Pressed(s.Scale(0.97)),
	)
	styleOpenskyAccentBtn = s.Of(
		s.Height(42),
		s.Padding(s.Pad(0, 24)),
		s.Gap(8),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Background(osAccent),
		s.TextColor(osText),
		s.FontSize(osTypeBody),
		s.FontWeight(s.Semibold),
		s.Shadow(shadowOpenskySurface),
		s.Cursor(s.CursorPointer),
		motionState,
		s.Hover(s.Background(osSky)),
		s.Pressed(s.Scale(0.97)),
	)
	styleOpenskyDisabledBtn = s.Of(
		s.Height(42),
		s.Padding(s.Pad(0, 22)),
		s.Gap(8),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Background(osFill),
		s.BorderWidth(1),
		s.BorderColor(osLine),
		s.TextColor(osText3),
		s.FontSize(osTypeBody),
		s.FontWeight(s.Semibold),
	)
	styleOpenskySecondaryBtn = s.Of(
		s.Height(34),
		s.Padding(s.Pad(0, 14)),
		s.Gap(6),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Background(osFill),
		s.BorderWidth(1),
		s.BorderColor(osLine),
		s.TextColor(osText),
		s.FontSize(osTypeLabel),
		s.FontWeight(s.Semibold),
		s.Cursor(s.CursorPointer),
		motionState,
		s.Hover(s.Background(osFillHover)),
		s.Pressed(s.Scale(0.97)),
	)
	styleOpenskyQuietLink = s.Of(
		s.Height(38),
		s.Padding(s.Pad(0, 10)),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Background(s.Transparent),
		s.TextColor(osText2),
		s.FontSize(osTypeBody),
		s.FontWeight(s.Medium),
		s.Cursor(s.CursorPointer),
		motionState,
		s.Hover(s.TextColor(osText)),
		s.Pressed(s.Scale(0.98)),
	)
	styleOpenskyBackCircle = s.Of(
		s.Width(38),
		s.Height(38),
		s.NoShrink(true),
		s.Radius(999),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Background(osFill),
		s.BorderWidth(1),
		s.BorderColor(osLine),
		s.TextColor(osText),
		s.Cursor(s.CursorPointer),
		motionState,
		s.Hover(s.Background(osFillHover)),
		s.Pressed(s.Scale(0.95)),
	)
	styleOpenskyCard = s.Of(
		s.Width(s.Fill),
		ui.GradientFill(gradOpenskySurface),
		s.BorderWidth(1),
		s.BorderColor(osLine),
		s.Shadow(shadowOpenskySurface),
	)
	styleOpenskyCardSolid = s.Of(
		s.Width(s.Fill),
		s.Background(osSurfaceSolid),
		s.BorderWidth(1),
		s.BorderColor(osLine),
		s.Shadow(shadowOpenskySurface),
	)
	styleOpenskyWellInput = s.Of(
		s.Height(52),
		s.Padding(s.Pad(0, 16)),
		s.Background(osWell),
		s.BorderWidth(1),
		s.BorderColor(osLine),
		s.TextColor(osText),
		s.Font("monospace"),
		s.FontSize(osTypeBody),
		s.Focused(s.BorderWidth(2), s.BorderColor(osIce)),
	)
	styleOpenskyKeycap3D = s.Of(
		s.Background(osKeyFace),
		s.BorderWidth(1, 1, 7, 1),
		s.BorderColor(osKeySide),
		s.TextColor(osOnLight),
		s.FontSize(osTypeCaption),
		s.FontWeight(s.Semibold),
		s.Shadow(shadowOpenskyKeycap),
	)
)

// openskyCardStyle returns the translucent Night-Blue gradient card or solid #1a2a4d fallback.
func openskyCardStyle(reduceTransparency bool) s.Attr {
	if reduceTransparency {
		return styleOpenskyCardSolid
	}
	return styleOpenskyCard
}

// Clean-room Opensky icons (24px grid, 1.8px rounded stroke, no fill).
var (
	iconOSBrandPeak = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none"><path d="M12 4.2 19.2 18.4c.25.5-.24 1.02-.75.78L12 15.8l-6.45 3.38c-.51.24-1-.28-.75-.78L12 4.2Z" fill="#FFFFFF"/><path d="M12 12.2 16.5 19.4c-1.35-.72-2.85-1.15-4.5-1.15s-3.15.43-4.5 1.15L12 12.2Z" fill="#66D7FF"/></svg>`))
	iconOSMic       = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><rect x="9" y="3.5" width="6" height="10.5" rx="3"/><path d="M5.5 11.5a6.5 6.5 0 0 0 13 0"/><line x1="12" y1="18" x2="12" y2="21"/><line x1="9" y1="21" x2="15" y2="21"/></svg>`))
	iconOSMicOff    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M9 9v2a3 3 0 0 0 5.12 2.12"/><path d="M15 9.34V6.5a3 3 0 0 0-5.94-.6"/><path d="M5.5 11.5a6.5 6.5 0 0 0 10.67 4.99"/><path d="M18.5 11.5c0 .9-.18 1.76-.5 2.54"/><line x1="12" y1="18" x2="12" y2="21"/><line x1="9" y1="21" x2="15" y2="21"/><line x1="3.5" y1="3.5" x2="20.5" y2="20.5"/></svg>`))
	iconOSChat      = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M5 5.5h14a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H9.5L5 20.5v-3H5a2 2 0 0 1-2-2v-8a2 2 0 0 1 2-2Z"/><line x1="8.5" y1="11.5" x2="15.5" y2="11.5"/></svg>`))
	iconOSLaptop    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><rect x="4" y="5" width="16" height="11" rx="2"/><line x1="2.5" y1="19" x2="21.5" y2="19"/><rect x="9.5" y="9.5" width="5" height="4" rx="1"/><path d="M10.5 9.5V8.3a1.5 1.5 0 0 1 3 0v1.2"/></svg>`))
	iconOSKey       = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><circle cx="8" cy="14" r="4"/><path d="M10.9 11.1 20 4"/><path d="M16.5 6.8l2.2 2.2"/><path d="M14 9.3l2 2"/></svg>`))
	iconOSServer    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><rect x="3.5" y="4.5" width="17" height="6" rx="2"/><rect x="3.5" y="13.5" width="17" height="6" rx="2"/><line x1="7.5" y1="7.5" x2="7.6" y2="7.5"/><line x1="11" y1="7.5" x2="16.5" y2="7.5"/><line x1="7.5" y1="16.5" x2="7.6" y2="16.5"/><line x1="11" y1="16.5" x2="16.5" y2="16.5"/></svg>`))
	iconOSLock      = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><rect x="5" y="10.5" width="14" height="10" rx="2.5"/><path d="M8.5 10.5V7.8a3.5 3.5 0 0 1 7 0v2.7"/></svg>`))
	iconOSCheck     = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><polyline points="5.5 12.5 10 17 18.5 7.5"/></svg>`))
	iconOSMinus     = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round"><line x1="6.5" y1="12" x2="17.5" y2="12"/></svg>`))
	iconOSBack      = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round"><polyline points="14.5 6.5 9 12 14.5 17.5"/></svg>`))
	iconOSCaretUp   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.3" stroke-linecap="round" stroke-linejoin="round"><polyline points="6 15 12 8.5 18 15"/></svg>`))
	iconOSAlert     = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="9"/><line x1="12" y1="8" x2="12" y2="12.5"/><circle cx="12" cy="16" r="0.6" fill="currentColor"/></svg>`))
)

// openskyPlatformTerms holds native terminology for macOS, Windows, and Linux.
type openskyPlatformTerms struct {
	OS            string
	Computer      string // "this Mac" / "this PC" / "this computer"
	SettingsApp   string // "System Settings" / "Windows Settings" / "System Settings"
	TrayAndDock   string // "menu bar and Dock" / "tray and taskbar" / "tray"
	ModKeySymbol  string // "⌃" / "Ctrl" / "Ctrl"
	ModKeyName    string // "control" / "Ctrl" / "Ctrl"
	ModKeySpoken  string // "Control" / "Ctrl" / "Ctrl"
	SpaceKeyName  string // "space" / "Space" / "Space"
	SpaceSpoken   string // "Space"
	ShortcutShort string // "⌃ Space" / "Ctrl + Space"
	ShortcutLong  string // "Control + Space" / "Ctrl + Space"
}

func openskyTermsForOS(goos string) openskyPlatformTerms {
	switch strings.ToLower(strings.TrimSpace(goos)) {
	case "windows":
		return openskyPlatformTerms{
			OS:            "windows",
			Computer:      "this PC",
			SettingsApp:   "Windows Settings",
			TrayAndDock:   "tray and taskbar",
			ModKeySymbol:  "Ctrl",
			ModKeyName:    "Ctrl",
			ModKeySpoken:  "Ctrl",
			SpaceKeyName:  "Space",
			SpaceSpoken:   "Space",
			ShortcutShort: "Ctrl + Space",
			ShortcutLong:  "Ctrl + Space",
		}
	case "linux":
		return openskyPlatformTerms{
			OS:            "linux",
			Computer:      "this computer",
			SettingsApp:   "System Settings",
			TrayAndDock:   "tray",
			ModKeySymbol:  "Ctrl",
			ModKeyName:    "Ctrl",
			ModKeySpoken:  "Ctrl",
			SpaceKeyName:  "Space",
			SpaceSpoken:   "Space",
			ShortcutShort: "Ctrl + Space",
			ShortcutLong:  "Ctrl + Space",
		}
	default:
		return openskyPlatformTerms{
			OS:            "darwin",
			Computer:      "this Mac",
			SettingsApp:   "System Settings",
			TrayAndDock:   "menu bar and Dock",
			ModKeySymbol:  "⌃",
			ModKeyName:    "control",
			ModKeySpoken:  "Control",
			SpaceKeyName:  "space",
			SpaceSpoken:   "Space",
			ShortcutShort: "⌃ Space",
			ShortcutLong:  "Control + Space",
		}
	}
}

// renderOpenskyAppIcon renders the sky-to-indigo rounded brand emblem (matching Setup & Bar icon).
func renderOpenskyAppIcon(size, radius float32) {
	ui.Box().Style(
		s.Width(size),
		s.Height(size),
		s.Radius(radius),
		s.NoShrink(true),
		s.Align(s.Center),
		s.Justify(s.Center),
		ui.GradientFill(gradOpenskyAppIcon),
		s.BorderWidth(1),
		s.BorderColor(osRGBA(0xff, 0xff, 0xff, 0x33)),
	).AccessHidden(true).Children(func() {
		iconSize := size * 0.62
		ui.Icon(iconOSBrandPeak).Style(s.Width(iconSize), s.Height(iconSize))
	})
}

// renderOpenskyStatusCircle renders the 24px Setup status circle (hollow, spinner, ok check, or warn minus).
func renderOpenskyStatusCircle(state string) {
	switch state {
	case "ok":
		ui.Box().Style(
			s.Width(24), s.Height(24), s.Radius(12), s.NoShrink(true),
			s.Align(s.Center), s.Justify(s.Center),
			s.Background(osOK),
		).AccessHidden(true).Children(func() {
			ui.Icon(iconOSCheck).Style(s.Width(14), s.Height(14), s.TextColor(osOnLight))
		})
	case "warn":
		ui.Box().Style(
			s.Width(24), s.Height(24), s.Radius(12), s.NoShrink(true),
			s.Align(s.Center), s.Justify(s.Center),
			s.Background(osWarn),
		).AccessHidden(true).Children(func() {
			ui.Icon(iconOSMinus).Style(s.Width(14), s.Height(14), s.TextColor(osOnLight))
		})
	case "busy":
		ui.Box().Style(
			s.Width(24), s.Height(24), s.Radius(12), s.NoShrink(true),
			s.Align(s.Center), s.Justify(s.Center),
			s.BorderWidth(2), s.BorderColor(osLine),
		).AccessHidden(true).Children(func() {
			ui.Icon(iconOnbSpinnerDot).Style(s.Width(16), s.Height(16), s.TextColor(osIce))
		})
	default:
		ui.Box().Style(
			s.Width(24), s.Height(24), s.Radius(12), s.NoShrink(true),
			s.BorderWidth(1.6), s.BorderColor(osOutline),
		).AccessHidden(true)
	}
}
