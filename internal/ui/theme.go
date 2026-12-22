package ui

import (
	"runtime"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/glass"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Baseline typography constants for readable UI text across platforms.
const (
	// MinBodyFontSize is the minimum acceptable body font size for readability.
	MinBodyFontSize float32 = 13
	// CaptionFontSize is the baseline font size for muted captions and status pills
	// across theme.go and all Opensky Night-Blue surfaces (strictly >= 13px everywhere).
	CaptionFontSize float32 = 13
)

// RadiusSpec defines platform-adaptive corner radii (in DIPs) matching Opensky tokens.json.
type RadiusSpec struct {
	Window  float32
	Bar     float32
	Card    float32
	Tile    float32
	Control float32
	Small   float32
	Pill    float32
	Button  float32
	Segment float32
	Input   float32
}

// RadiusSpecForOS returns platform-appropriate corner radii:
// macOS uses rounded glass geometry; both Windows and Linux share Opensky's .win radii.
func RadiusSpecForOS(goos string) RadiusSpec {
	switch goos {
	case "darwin":
		return RadiusSpec{
			Window:  24,
			Bar:     22,
			Card:    20,
			Tile:    14,
			Control: 10,
			Small:   6,
			Pill:    999,
			Button:  999,
			Segment: 6,
			Input:   14,
		}
	default: // "windows", "linux", and other desktop targets share Opensky .win radii
		return RadiusSpec{
			Window:  8,
			Bar:     12,
			Card:    8,
			Tile:    8,
			Control: 6,
			Small:   4,
			Pill:    8,
			Button:  8,
			Segment: 4,
			Input:   8,
		}
	}
}

// ActiveRadiusSpec returns the RadiusSpec matching the running OS.
func ActiveRadiusSpec() RadiusSpec {
	return RadiusSpecForOS(runtime.GOOS)
}

// PlatformBarRadius returns the active platform's floating bar corner radius.
func PlatformBarRadius() float32 { return ActiveRadiusSpec().Bar }

// PlatformCardRadius returns the active platform's card container corner radius.
func PlatformCardRadius() float32 { return ActiveRadiusSpec().Card }

// PlatformButtonRadius returns the active platform's button corner radius.
func PlatformButtonRadius() float32 { return ActiveRadiusSpec().Button }

// PlatformWindowRadius returns the active platform's window corner radius.
func PlatformWindowRadius() float32 { return ActiveRadiusSpec().Window }

// PlatformVibrancyForOS returns the honest native MyGo Vibrancy backdrop supported on goos.
// On Windows, frameless transparent popover/capsule windows use VibrancyNone because MyGo's
// VibrancyAcrylic path disables plainTransparentFrame() and causes flat gray DWM slabs and
// ghosting on DisableFocus windows. On Linux (no OS compositor vibrancy backdrop), it returns
// mygo.VibrancyNone so callers fall back cleanly to Glacier Ceramic surfaces / plugins/glass shaders.
func PlatformVibrancyForOS(goos string, popover bool) mygo.Vibrancy {
	switch goos {
	case "darwin":
		if popover {
			return mygo.VibrancyPopover
		}
		return mygo.VibrancyGlass
	case "windows":
		if popover {
			return mygo.VibrancyNone
		}
		return mygo.VibrancyMica
	default:
		return mygo.VibrancyNone
	}
}

// PlatformFloatingCornerRadius returns the native window corner radius for frameless
// transparent floating capsule/sheet windows. Windows and Linux return 0 so Windows stays
// on the pure-alpha WS_POPUP path instead of WS_CAPTION + DWMWCP_ROUND.
func PlatformFloatingCornerRadius(goos string) int {
	if goos == "darwin" {
		return int(RadiusSpecForOS(goos).Bar)
	}
	return 0
}

// ThemeMode selects the Glacier Ceramic surface polarity.
type ThemeMode string

const (
	ThemeLight  ThemeMode = "light"
	ThemeDark   ThemeMode = "dark"
	ThemeSystem ThemeMode = "system"
)

// NormalizeThemeMode maps persisted or CLI strings cleanly to light (default), dark, or system.
func NormalizeThemeMode(raw string) ThemeMode {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "dark":
		return ThemeDark
	case "system":
		return ThemeSystem
	default:
		return ThemeLight
	}
}

// GlacierLightTheme returns the constant Opensky Night-Blue theme (light OS mode keeps Night-Blue).
func GlacierLightTheme() *ui.Theme {
	return nightBlueTheme()
}

// GlacierDarkTheme returns the constant Opensky Night-Blue theme (dark OS mode keeps Night-Blue).
func GlacierDarkTheme() *ui.Theme {
	return nightBlueTheme()
}

func nightBlueTheme() *ui.Theme {
	t := ui.DarkTheme()
	t.Dark = true
	t.Background = osSurfaceBottomOpaque
	t.Surface = osSurfaceSolid
	t.SurfaceHover = osSurfaceHoverOpaque
	t.SurfacePressed = osSurfaceTopOpaque
	t.Border = osLine
	t.BorderStrong = osOutline
	t.Text = osText
	t.TextMuted = osText2
	t.Accent = osAccent
	t.AccentHover = osSky
	t.AccentPressed = osRGBA(0x12, 0x52, 0xc2, 0xff)
	t.AccentText = osText
	t.InactiveAccent = osOff
	t.Danger = osStop
	t.Warning = osWarn
	t.Success = osOK
	t.Selection = osRGBA(0x26, 0x8b, 0xff, 0x48)
	t.Focus = osIce
	t.FocusRingWidth = 2
	t.FocusRingOffset = 3
	t.Scrollbar = osRGBA(0xd3, 0xe3, 0xfa, 0x4a)
	t.ScrollbarWidth = 6
	t.Radius = 10
	t.FontSize = 14
	return t
}

// applyGlacierTheme installs the selected Glacier theme onto ctx, preserving a fully transparent
// root background for floating Liquid Glass windows (LiveBar / QuickInput) when transparent==true.
func applyGlacierTheme(ctx *ui.Context, mode ThemeMode, transparent bool) {
	if ctx == nil {
		return
	}
	light := GlacierLightTheme()
	dark := GlacierDarkTheme()
	if transparent {
		light.Background = s.Transparent
		dark.Background = s.Transparent
	}
	switch mode {
	case ThemeDark:
		ctx.SetTheme(dark)
	case ThemeSystem:
		ctx.SetThemes(light, dark)
	default:
		ctx.SetTheme(light)
	}
}

// Semantic Night-Blue colors held constant across BOTH light and dark OS modes (Opensky tokens.json).
var (
	tokCanvas         = s.LightDark(osSurfaceBottomOpaque, osSurfaceBottomOpaque)
	tokSidebar        = s.LightDark(osSurfaceSidebar, osSurfaceSidebar)
	tokSurface        = s.LightDark(osSurfaceSolid, osSurfaceSolid)
	tokSurfaceSubtle  = s.LightDark(osSurfaceTopOpaque, osSurfaceTopOpaque)
	tokSurfaceHover   = s.LightDark(osSurfaceHoverOpaque, osSurfaceHoverOpaque)
	tokBorder         = s.LightDark(osLine, osLine)
	tokBorderDivider  = s.LightDark(osLine, osLine)
	tokInkPrimary     = s.LightDark(osText, osText)
	tokInkSecondary   = s.LightDark(osText2, osText2)
	tokInkMuted       = s.LightDark(osText3, osText3)
	tokAccent         = s.LightDark(osAccent, osAccent)
	tokAccentStrong   = s.LightDark(osSky, osSky)
	tokAccentSoft     = s.LightDark(osRGBA(0x17, 0x63, 0xe6, 0x38), osRGBA(0x17, 0x63, 0xe6, 0x38))
	tokAccentInk      = s.LightDark(osIce, osIce)
	tokStatusOKBg     = s.LightDark(osRGBA(0x4f, 0xe0, 0xb0, 0x24), osRGBA(0x4f, 0xe0, 0xb0, 0x24))
	tokStatusOKFg     = s.LightDark(osOK, osOK)
	tokStatusWarnBg   = s.LightDark(osRGBA(0xff, 0xc8, 0x61, 0x24), osRGBA(0xff, 0xc8, 0x61, 0x24))
	tokStatusWarnFg   = s.LightDark(osWarn, osWarn)
	tokStatusDangerBg = s.LightDark(osRGBA(0xff, 0x8d, 0x85, 0x24), osRGBA(0xff, 0x8d, 0x85, 0x24))
	tokStatusDangerFg = s.LightDark(osStop, osStop)
	tokGlassSurface   = s.LightDark(osSurfaceTop, osSurfaceTop)
	tokGlassTint      = s.LightDark(osSurfaceBottom, osSurfaceBottom)
	tokGlassRim       = s.LightDark(osLine, osLine)
	tokGlassOuterRim  = s.LightDark(osRGBA(0xff, 0xff, 0xff, 0x26), osRGBA(0xff, 0xff, 0xff, 0x26))
)

// Package-level gradients (created once per MyGo ui.Gradient identity recommendation).
var (
	gradPrimaryPill = &ui.LinearGradient{
		From:  osRGBA(0x1f, 0x72, 0xf2, 0xff),
		To:    osAccent,
		Angle: 180,
		Oklab: true,
	}
	gradPrimaryPillHover = &ui.LinearGradient{
		From:  osSky,
		To:    osAccent,
		Angle: 180,
		Oklab: true,
	}
	gradMonitorSelected = &ui.LinearGradient{
		From:  s.Hex("#E0F2FE"),
		To:    s.Hex("#BAE6FD"),
		Angle: 155,
		Oklab: true,
	}
	gradMonitorNeutral = &ui.LinearGradient{
		From:  s.Hex("#F1F5F9"),
		To:    s.Hex("#E2E8F0"),
		Angle: 155,
		Oklab: true,
	}
)

// Motion tokens: one calm 160ms ease-out for state feedback, and a gentle page entrance (fade + 6px rise)
// used when the Control Center switches tabs or Onboarding advances. Pose motion is dropped automatically
// by MyGo when the OS asks for reduced motion; opacity still cross-fades in place.
var (
	motionState = ui.Animate(&ui.Transition{
		Animation: ui.Animation{Duration: 160 * time.Millisecond, Ease: ui.EaseOut},
		Colors:    true,
		Shadow:    true,
		Pose:      true,
	})
	motionPageEnter = s.Of(
		ui.Animate(&ui.Transition{
			Animation: ui.Animation{Duration: 260 * time.Millisecond, Ease: ui.EaseOut},
			Opacity:   true,
			Pose:      true,
		}),
		s.Enter(s.Opacity(0), s.Y(6)),
	)
)

// Shared shadow elevation tokens. Resting cards declare elevation with a hairline border only;
// shadows are reserved for surfaces that genuinely float (popovers, LiveBar, selected tiles).
var (
	shadowCard = s.BoxShadow{
		X: 0, Y: 1, Blur: 3, Spread: 0,
		Color: s.LightDark(s.RGBA(14, 26, 51, 0.06), s.RGBA(0, 0, 0, 0.28)),
	}
	shadowFloating = s.BoxShadow{
		X: 0, Y: 12, Blur: 32, Spread: -6,
		Color: s.LightDark(s.RGBA(14, 26, 51, 0.16), s.RGBA(0, 0, 0, 0.50)),
	}
	shadowGlassRim = s.BoxShadow{
		X: 0, Y: 1, Blur: 0, Spread: 0,
		Color: tokGlassRim,
		Inset: true,
	}
	shadowPrimaryBtn = s.BoxShadow{
		X: 0, Y: 2, Blur: 6, Spread: -1,
		Color: s.RGBA(37, 99, 235, 0.30),
	}
	shadowSelected = s.BoxShadow{
		X: 0, Y: 6, Blur: 18, Spread: -6,
		Color: s.LightDark(s.RGBA(37, 99, 235, 0.22), s.RGBA(0, 0, 0, 0.45)),
	}
)

// Shared typography & structural styles. Four tiers only:
// Display 26 (page titles) · Title 16 (section & card titles) · Body 14 · Caption 13 (pills; keycaps 12).
var (
	stylePageTitle = s.Of(
		s.FontSize(26),
		s.FontWeight(s.Semibold),
		s.TextColor(tokInkPrimary),
		s.LetterSpacing(-0.6),
	)
	styleSectionTitle = s.Of(
		s.FontSize(16),
		s.FontWeight(s.Semibold),
		s.TextColor(tokInkPrimary),
		s.LetterSpacing(-0.2),
		s.Padding(s.Pad(10, 2, 0, 2)),
	)
	styleBodyLabel = s.Of(
		s.FontSize(14),
		s.FontWeight(s.Medium),
		s.TextColor(tokInkPrimary),
	)
	styleBodySub = s.Of(
		s.FontSize(14),
		s.TextColor(tokInkSecondary),
	)
	styleMutedCaption = s.Of(
		s.FontSize(CaptionFontSize),
		s.TextColor(tokInkMuted),
	)
	styleCard = s.Of(
		s.Width(s.Fill),
		s.Padding(s.Pad(20, 22)),
		s.Gap(16),
		s.Background(tokSurface),
		s.Radius(14),
		s.BorderWidth(1),
		s.BorderColor(tokBorder),
	)
	styleHairline = s.Of(
		s.Width(s.Fill),
		s.Height(1),
		s.Background(tokBorderDivider),
	)
	stylePrimaryPillBtn = s.Of(
		s.Padding(s.Pad(9, 20)),
		s.Gap(7),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Radius(999),
		ui.GradientFill(gradPrimaryPill),
		s.TextColor(s.Hex("#FFFFFF")),
		s.FontSize(14),
		s.FontWeight(s.Semibold),
		s.Shadow(shadowPrimaryBtn),
		s.Cursor(s.CursorPointer),
		motionState,
		s.Hover(ui.GradientFill(gradPrimaryPillHover)),
		s.Pressed(s.Scale(0.97)),
	)
	styleGhostPillBtn = s.Of(
		s.Padding(s.Pad(8, 16)),
		s.Gap(7),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Radius(999),
		s.Background(osFill),
		s.BorderWidth(1),
		s.BorderColor(osLine),
		s.TextColor(osText),
		s.FontSize(14),
		s.FontWeight(s.Medium),
		s.Cursor(s.CursorPointer),
		motionState,
		s.Hover(s.Background(osFillHover), s.BorderColor(osOutline)),
		s.Pressed(s.Scale(0.97)),
	)
	styleDangerPillBtn = s.Of(
		s.Padding(s.Pad(8, 16)),
		s.Gap(7),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Radius(999),
		s.Background(tokStatusDangerBg),
		s.BorderWidth(1),
		s.BorderColor(osRGBA(0xff, 0x8d, 0x85, 0x60)),
		s.TextColor(tokStatusDangerFg),
		s.FontSize(14),
		s.FontWeight(s.Semibold),
		s.Cursor(s.CursorPointer),
		motionState,
		s.Hover(s.BorderColor(tokStatusDangerFg)),
		s.Pressed(s.Scale(0.97)),
	)
	styleTextLinkBtn = s.Of(
		s.Padding(s.Pad(7, 10)),
		s.Radius(8),
		s.Background(s.Transparent),
		s.TextColor(tokInkSecondary),
		s.FontSize(14),
		s.FontWeight(s.Medium),
		s.Cursor(s.CursorPointer),
		motionState,
		s.Hover(s.TextColor(tokInkPrimary), s.Background(osFill)),
	)
	styleIconCircleBtn = s.Of(
		s.Width(36),
		s.Height(36),
		s.Radius(999),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Background(osFill),
		s.BorderWidth(1),
		s.BorderColor(osLine),
		s.TextColor(osText),
		s.Cursor(s.CursorPointer),
		motionState,
		s.Hover(s.Background(osFillHover), s.TextColor(osText)),
		s.Pressed(s.Scale(0.94)),
	)
	styleKeycap = s.Of(
		s.Padding(s.Pad(4, 10)),
		s.Radius(7),
		s.Background(osKeyFace),
		s.BorderWidth(1, 1, 3, 1),
		s.BorderColor(osKeySide),
		s.TextColor(osOnLight),
		s.FontSize(MinBodyFontSize),
		s.FontWeight(s.Semibold),
	)
)

// glacierGlassMaterial returns Dive Makeup's GPU Night-Blue Glass material.
func glacierGlassMaterial(interactive bool) glass.Glass {
	return glacierGlassMaterialRT(interactive, false)
}

// glacierGlassMaterialRT returns solid #1a2a4d surface-solid when reduceTransparency is enabled.
func glacierGlassMaterialRT(interactive, reduceTransparency bool) glass.Glass {
	tint := tokGlassTint
	if reduceTransparency {
		tint = osSurfaceSolid
	}
	return glass.Glass{
		Style:       glass.Regular,
		Tint:        tint,
		Interactive: interactive,
	}
}

// glacierIslandMaterial returns the Liquid Glass material for floating island shells (LiveBar / QuickInput).
// Prominent islands use the slightly denser ceramic surface tint with interactive hover/press rim lighting;
// secondary islands delegate to the standard calm glacierGlassMaterial.
func glacierIslandMaterial(prominent bool) glass.Glass {
	if !prominent {
		return glacierGlassMaterial(false)
	}
	return glass.Glass{
		Style:       glass.Regular,
		Tint:        tokGlassSurface,
		Interactive: true,
	}
}

// statusTone identifies semantic status pill coloring (always paired with text + dot, never color-only).
type statusTone int

const (
	toneNeutral statusTone = iota
	toneOK
	toneWarn
	toneDanger
	toneAccent
)

// renderStatusPill paints a crisp rounded pill with a 6px dot and localized text.
func renderStatusPill(textFn func() string, toneFn func() statusTone) {
	ui.Row().Style(
		s.Padding(s.Pad(3, 10)),
		s.Gap(6),
		s.Align(s.Center),
		s.Radius(999),
		s.Background(func() s.Color {
			switch toneFn() {
			case toneOK:
				return tokStatusOKBg
			case toneWarn:
				return tokStatusWarnBg
			case toneDanger:
				return tokStatusDangerBg
			case toneAccent:
				return tokAccentSoft
			default:
				return tokSurfaceSubtle
			}
		}),
	).Children(func() {
		ui.Box().Style(
			s.Width(6),
			s.Height(6),
			s.Radius(3),
			s.Background(func() s.Color {
				switch toneFn() {
				case toneOK:
					return tokStatusOKFg
				case toneWarn:
					return tokStatusWarnFg
				case toneDanger:
					return tokStatusDangerFg
				case toneAccent:
					return tokAccent
				default:
					return tokInkMuted
				}
			}),
		)
		ui.Text(textFn).Style(
			s.FontSize(CaptionFontSize),
			s.FontWeight(s.Medium),
			s.NoWrap(true),
			s.TextColor(func() s.Color {
				switch toneFn() {
				case toneOK:
					return tokStatusOKFg
				case toneWarn:
					return tokStatusWarnFg
				case toneDanger:
					return tokStatusDangerFg
				case toneAccent:
					return tokAccentInk
				default:
					return tokInkSecondary
				}
			}),
		)
	})
}

// renderIconTile draws a soft 36x36 tinted icon badge for Settings & Onboarding rows.
func renderIconTile(svg *ui.SVG, bg, fg s.Color) {
	ui.Box().Style(
		s.Width(40),
		s.Height(40),
		s.Radius(12),
		s.NoShrink(true),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Background(bg),
		s.TextColor(fg),
	).Children(func() {
		ui.Icon(svg).Style(s.Width(20), s.Height(20), s.TextColor(fg))
	})
}

// renderGlacierDivider inserts a crisp 1px subtle separator inside cards.
func renderGlacierDivider() {
	ui.Box().Style(styleHairline)
}

// renderCheckCircle draws a solid cobalt 20px circle with crisp white check mark on selected cards.
func renderCheckCircle(visible bool) {
	if !visible {
		return
	}
	ui.Box().Label("selected-check").AccessHidden(true).Style(
		s.Width(22),
		s.Height(22),
		s.Radius(11),
		s.NoShrink(true),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Background(tokAccent),
		s.TextColor(s.Hex("#FFFFFF")),
	).Children(func() {
		ui.Icon(iconCheck).Style(s.Width(12), s.Height(12), s.TextColor(s.Hex("#FFFFFF")))
	})
}

// renderFluentTile draws a Fluent color icon on a soft neutral tile, matching renderIconTile's footprint.
func renderFluentTile(name string) {
	ui.Box().Style(
		s.Width(40), s.Height(40), s.Radius(12), s.NoShrink(true),
		s.Align(s.Center), s.Justify(s.Center),
		s.Background(osFill),
	).Children(func() {
		renderNavIcon(name, 26)
	})
}

// renderFluentTileCompact draws a compact 32x32 Fluent color icon tile for dense 4-row permission cards.
func renderFluentTileCompact(name string) {
	ui.Box().Style(
		s.Width(32), s.Height(32), s.Radius(10), s.NoShrink(true),
		s.Align(s.Center), s.Justify(s.Center),
		s.Background(osFill),
	).Children(func() {
		renderNavIcon(name, 20)
	})
}

// bindReduceMotion applies the in-app Reduce Motion preference to the whole window (MyGo transitions,
// page entrances, scroll and list motion), on top of the desktop's own setting. Must run on the
// window's UI thread inside its View.
func bindReduceMotion(ctx *ui.Context, sig *ui.Signal[bool]) {
	if ctx == nil || sig == nil {
		return
	}
	apply := func(on bool) {
		if on {
			ctx.SetMotion(ui.MotionReduced)
		} else {
			ctx.SetMotion(ui.MotionSystem)
		}
	}
	apply(sig.Peek())
	ui.Watch(sig.Get, func(next, _ bool) { apply(next) })
}
