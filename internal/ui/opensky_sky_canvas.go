package ui

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/web-casa/divemakeup/internal/control"
)

const (
	osAltimeterTickCount = 17
	osSkyFrameInterval   = 33 * time.Millisecond // ~30fps during active climb, 0fps when settled
)

// skyAltimeterState owns the procedural sky altitude signal and monotonic climb animation.
type skyAltimeterState struct {
	altSig      *ui.Signal[float64]
	fromAlt     float64
	targetAlt   float64
	animStart   time.Time
	animElapsed time.Duration
	animating   bool
	cancelTimer func()
}

func newSkyAltimeterState(initialAlt float64) *skyAltimeterState {
	alt := clamp01Finite(initialAlt, 0)
	return &skyAltimeterState{
		altSig:    ui.NewSignal(alt),
		fromAlt:   alt,
		targetAlt: alt,
	}
}

func (sk *skyAltimeterState) stopTimer() {
	if sk == nil {
		return
	}
	if sk.cancelTimer != nil {
		sk.cancelTimer()
		sk.cancelTimer = nil
	}
	sk.animating = false
}

// syncAltitude begins a 1400ms cubic-bezier(0.2, 0.8, 0.2, 1) climb to targetAlt,
// or snaps instantly when reduceMotion is true or ctx is nil.
func (sk *skyAltimeterState) syncAltitude(ctx *ui.Context, targetAlt float64, reduceMotion bool) {
	if sk == nil {
		return
	}
	target := clamp01Finite(targetAlt, 0)
	if reduceMotion || ctx == nil {
		sk.stopTimer()
		sk.fromAlt = target
		sk.targetAlt = target
		if math.Abs(sk.altSig.Peek()-target) >= 1e-4 {
			sk.altSig.Set(target)
		}
		return
	}
	cur := sk.altSig.Peek()
	if math.Abs(target-sk.targetAlt) < 1e-4 && (sk.animating || math.Abs(target-cur) < 1e-4) {
		return
	}
	sk.stopTimer()
	if math.Abs(target-cur) < 1e-4 {
		sk.fromAlt = target
		sk.targetAlt = target
		return
	}
	sk.fromAlt = cur
	sk.targetAlt = target
	sk.animStart = time.Now()
	sk.animElapsed = 0
	sk.animating = true
	sk.scheduleTick(ctx)
}

func (sk *skyAltimeterState) scheduleTick(ctx *ui.Context) {
	if sk == nil || ctx == nil || !sk.animating {
		return
	}
	sk.cancelTimer = ctx.After(osSkyFrameInterval, func() {
		sk.cancelTimer = nil
		if !sk.animating {
			return
		}
		sk.animElapsed += osSkyFrameInterval
		elapsed := time.Since(sk.animStart)
		if sk.animElapsed > elapsed {
			elapsed = sk.animElapsed
		}
		if elapsed >= osMotionClimb {
			sk.animating = false
			sk.fromAlt = sk.targetAlt
			sk.altSig.Set(sk.targetAlt)
			return
		}
		progress := float64(elapsed) / float64(osMotionClimb)
		eased := osEaseOutCubicBezier(progress)
		sk.altSig.Set(sk.fromAlt + (sk.targetAlt-sk.fromAlt)*eased)
		sk.scheduleTick(ctx)
	})
}

func lerpU8(a, b uint8, t float64) uint8 {
	v := float64(a) + (float64(b)-float64(a))*t
	if v < 0 {
		v = 0
	}
	if v > 255 {
		v = 255
	}
	return uint8(math.Round(v))
}

func lerpColor(a, b s.Color, t float64) s.Color {
	t = clamp01Finite(t, 0)
	return osRGBA(
		lerpU8(a.R, b.R, t),
		lerpU8(a.G, b.G, t),
		lerpU8(a.B, b.B, t),
		lerpU8(a.A, b.A, t),
	)
}

type skyKeyframe struct {
	alt    float64
	top    s.Color
	mid    s.Color
	bottom s.Color
}

var osSkyKeyframes = []skyKeyframe{
	{
		alt:    0.00,
		top:    osRGBA(0x04, 0x0c, 0x22, 0xff),
		mid:    osRGBA(0x0c, 0x22, 0x4b, 0xff),
		bottom: osRGBA(0x08, 0x15, 0x33, 0xff),
	},
	{
		alt:    0.28,
		top:    osRGBA(0x06, 0x16, 0x38, 0xff),
		mid:    osRGBA(0x16, 0x3a, 0x76, 0xff),
		bottom: osRGBA(0x0d, 0x22, 0x4c, 0xff),
	},
	{
		alt:    0.48,
		top:    osRGBA(0x09, 0x1f, 0x4f, 0xff),
		mid:    osRGBA(0x23, 0x56, 0xa8, 0xff),
		bottom: osRGBA(0x12, 0x2c, 0x62, 0xff),
	},
	{
		alt:    0.78,
		top:    osRGBA(0x0b, 0x2e, 0x74, 0xff),
		mid:    osRGBA(0x30, 0x76, 0xd4, 0xff),
		bottom: osRGBA(0x1a, 0x48, 0x99, 0xff),
	},
	{
		alt:    0.90,
		top:    osRGBA(0x13, 0x53, 0xd4, 0xff),
		mid:    osRGBA(0x4f, 0xa0, 0xf7, 0xff),
		bottom: osRGBA(0xc7, 0xe3, 0xff, 0xff),
	},
	{
		alt:    1.00,
		top:    osRGBA(0x10, 0x53, 0xd0, 0xff),
		mid:    osRGBA(0x48, 0x99, 0xf6, 0xff),
		bottom: osRGBA(0xee, 0xf6, 0xff, 0xff),
	},
}

func sampleSkyGradient(alt float64) (top, mid, bottom s.Color) {
	a := clamp01Finite(alt, 0)
	for i := 0; i < len(osSkyKeyframes)-1; i++ {
		k0, k1 := osSkyKeyframes[i], osSkyKeyframes[i+1]
		if a <= k1.alt {
			t := (a - k0.alt) / (k1.alt - k0.alt)
			return lerpColor(k0.top, k1.top, t),
				lerpColor(k0.mid, k1.mid, t),
				lerpColor(k0.bottom, k1.bottom, t)
		}
	}
	last := osSkyKeyframes[len(osSkyKeyframes)-1]
	return last.top, last.mid, last.bottom
}

// Deterministic alpine star coordinates (normalized x in [0,1], y in [0,0.58], radius, brightness).
var osSkyStars = func() [][4]float32 {
	out := make([][4]float32, 0, 56)
	var seed uint32 = 0x51a7f3c9
	next := func() float32 {
		seed ^= seed << 13
		seed ^= seed >> 17
		seed ^= seed << 5
		return float32(seed&0xffff) / 65535.0
	}
	for i := 0; i < 56; i++ {
		x := 0.04 + next()*0.92
		y := 0.03 + next()*0.52
		r := 0.65 + next()*1.15
		a := 0.25 + next()*0.55
		out = append(out, [4]float32{x, y, r, a})
	}
	return out
}()

// Four layered alpine ridge height profiles (x=0..1, height offset relative to ridge baseline).
type skyRidgeLayer struct {
	baseYFrac      float32
	parallaxDrop   float32
	ampFrac        float32
	nightFill      s.Color
	dayFill        s.Color
	nightRim       s.Color
	dayRim         s.Color
	rimWidth       float32
	profileControl [][2]float32
}

var osSkyRidges = []skyRidgeLayer{
	{
		// Far distant alpine range (slowest parallax, brightest misty edge)
		baseYFrac:    0.58,
		parallaxDrop: 0.14,
		ampFrac:      0.24,
		nightFill:    osRGBA(0x1f, 0x3d, 0x6e, 0xff),
		dayFill:      osRGBA(0x7c, 0xb2, 0xe8, 0xc8),
		nightRim:     osRGBA(0x6d, 0xa2, 0xdf, 0x55),
		dayRim:       osRGBA(0xe6, 0xf3, 0xff, 0x70),
		rimWidth:     1.2,
		profileControl: [][2]float32{
			{0.00, 0.32}, {0.06, 0.44}, {0.11, 0.26}, {0.17, 0.72}, {0.22, 0.50},
			{0.27, 0.88}, {0.33, 0.62}, {0.39, 0.48}, {0.45, 0.78}, {0.50, 0.56},
			{0.56, 0.42}, {0.62, 0.68}, {0.68, 0.35}, {0.74, 0.64}, {0.80, 0.52},
			{0.87, 0.86}, {0.93, 0.58}, {1.00, 0.42},
		},
	},
	{
		// Upper mid ridge
		baseYFrac:    0.66,
		parallaxDrop: 0.22,
		ampFrac:      0.26,
		nightFill:    osRGBA(0x16, 0x2f, 0x58, 0xff),
		dayFill:      osRGBA(0x65, 0x9b, 0xd4, 0x99),
		nightRim:     osRGBA(0x52, 0x82, 0xbd, 0x44),
		dayRim:       osRGBA(0xd7, 0xeb, 0xff, 0x55),
		rimWidth:     1.0,
		profileControl: [][2]float32{
			{0.00, 0.48}, {0.05, 0.30}, {0.12, 0.66}, {0.18, 0.42}, {0.25, 0.90},
			{0.31, 0.58}, {0.38, 0.74}, {0.44, 0.38}, {0.51, 0.64}, {0.58, 0.92},
			{0.64, 0.52}, {0.71, 0.76}, {0.77, 0.44}, {0.83, 0.62}, {0.89, 0.94},
			{0.95, 0.50}, {1.00, 0.68},
		},
	},
	{
		// Lower mid ridge
		baseYFrac:    0.76,
		parallaxDrop: 0.30,
		ampFrac:      0.24,
		nightFill:    osRGBA(0x0c, 0x1d, 0x3b, 0xff),
		dayFill:      osRGBA(0x4b, 0x7e, 0xba, 0x60),
		nightRim:     osRGBA(0x3a, 0x64, 0x98, 0x33),
		dayRim:       osRGBA(0xc2, 0xde, 0xfb, 0x40),
		rimWidth:     0.9,
		profileControl: [][2]float32{
			{0.00, 0.60}, {0.07, 0.34}, {0.14, 0.78}, {0.20, 0.48}, {0.28, 0.66},
			{0.34, 0.32}, {0.42, 0.80}, {0.49, 0.52}, {0.55, 0.70}, {0.62, 0.30},
			{0.68, 0.86}, {0.74, 0.42}, {0.81, 0.72}, {0.88, 0.36}, {0.94, 0.68},
			{1.00, 0.54},
		},
	},
	{
		// Foreground dark silhouette ridge (fastest parallax)
		baseYFrac:    0.87,
		parallaxDrop: 0.36,
		ampFrac:      0.22,
		nightFill:    osRGBA(0x05, 0x0d, 0x1f, 0xff),
		dayFill:      osRGBA(0x3a, 0x6c, 0xa8, 0x22),
		nightRim:     osRGBA(0x28, 0x46, 0x74, 0x24),
		dayRim:       osRGBA(0xff, 0xff, 0xff, 0x1a),
		rimWidth:     0.8,
		profileControl: [][2]float32{
			{0.00, 0.72}, {0.06, 0.44}, {0.13, 0.86}, {0.19, 0.56}, {0.26, 0.40},
			{0.33, 0.90}, {0.40, 0.48}, {0.46, 0.70}, {0.53, 0.34}, {0.60, 0.82},
			{0.66, 0.50}, {0.73, 0.92}, {0.79, 0.38}, {0.86, 0.76}, {0.92, 0.46},
			{1.00, 0.64},
		},
	},
}

// buildRidgePath constructs a crisp jagged alpine silhouette path clamped inside [originX..originX+w, originY..originY+h].
func buildRidgePath(originX, originY, w, h float32, layer skyRidgeLayer, alt float64) (*ui.Path, *ui.Path) {
	drop := float32(alt) * layer.parallaxDrop * h
	baseY := layer.baseYFrac*h + drop
	amp := layer.ampFrac * h

	clampX := func(x float32) float32 {
		if x < 0 {
			return originX
		}
		if x > w {
			return originX + w
		}
		return originX + x
	}
	clampY := func(y float32) float32 {
		if y < 0 {
			return originY
		}
		if y > h {
			return originY + h
		}
		return originY + y
	}

	var fill, rim ui.Path
	pts := layer.profileControl
	firstY := baseY - pts[0][1]*amp
	fill.MoveTo(originX, originY+h)
	fill.LineTo(originX, clampY(firstY))
	rim.MoveTo(originX, clampY(firstY))

	for i := 0; i < len(pts); i++ {
		x := pts[i][0] * w
		y := baseY - pts[i][1]*amp
		if i > 0 {
			// Deterministic micro-crag midpoint for authentic alpine silhouettes.
			px := pts[i-1][0] * w
			py := baseY - pts[i-1][1]*amp
			mx := 0.5 * (px + x)
			jag := float32((i*17)%11-5) * 0.012 * amp
			my := 0.5*(py+y) + jag
			fill.LineTo(clampX(mx), clampY(my))
			rim.LineTo(clampX(mx), clampY(my))
		}
		fill.LineTo(clampX(x), clampY(y))
		rim.LineTo(clampX(x), clampY(y))
	}
	fill.LineTo(originX+w, clampY(baseY-pts[len(pts)-1][1]*amp))
	fill.LineTo(originX+w, originY+h)
	fill.Close()
	return &fill, &rim
}

// paintOpenskySkyScene renders the complete night-to-day procedural sky, stars,
// 4 parallax alpine ridges, valley mist, daylight cloud bank, scrim, and 17-tick altimeter rail
// directly onto p inside bounds (zero offscreen Canvas handle caching on Metal).
func paintOpenskySkyScene(p *ui.Painter, bounds ui.Rect, alt float64, reduceTransparency bool) {
	if p == nil || bounds.W <= 0 || bounds.H <= 0 {
		return
	}
	ox, oy, w, h := bounds.X, bounds.Y, bounds.W, bounds.H
	a := clamp01Finite(alt, 0)
	full := ui.Rect{X: ox, Y: oy, W: w, H: h}

	if reduceTransparency {
		bg := osSurfaceSolid
		if a >= 0.88 {
			bg = osDaylight
		}
		p.Fill(full, bg, 0)
		paintOpenskyAltimeterRail(p, bounds, a)
		return
	}

	// 1. Multi-stop procedural sky gradient.
	topCol, midCol, botCol := sampleSkyGradient(a)
	p.FillGradient(full, ui.LinearGradient{
		Stops: []ui.GradientStop{
			{Color: topCol, At: 0.00},
			{Color: midCol, At: 0.56},
			{Color: botCol, At: 1.00},
		},
		Angle: 180,
		Oklab: true,
	}, 0)

	// 2. Horizon atmospheric glow behind the distant ridge.
	glowAlpha := float32(0.18 + 0.16*math.Sin(a*math.Pi))
	if a > 0.72 {
		glowAlpha *= float32(1 - (a-0.72)/0.28*0.4)
	}
	p.FillRadialGradient(full, ui.RadialGradient{
		Center: ui.Point{X: 0.52, Y: float32(0.46 + a*0.10)},
		Radius: w * 0.65,
		Stops: []ui.GradientStop{
			{Color: osRGBA(0x56, 0xa8, 0xff, uint8(clamp01Finite(float64(glowAlpha), 0)*255)), At: 0},
			{Color: osRGBA(0x17, 0x63, 0xe6, 0x00), At: 1},
		},
	}, 0)

	// 3. Starfield fading smoothly out before daylight (alt 0.00 -> 0.72).
	if a < 0.74 {
		starFade := float32(1.0 - a/0.74)
		for _, st := range osSkyStars {
			cx := ox + st[0]*w
			cy := oy + st[1]*h
			r := st[2]
			alpha := st[3] * starFade
			if alpha <= 0.02 {
				continue
			}
			var dot ui.Path
			dot.Circle(cx, cy, r)
			p.FillPath(&dot, osRGBA(0xff, 0xff, 0xff, uint8(clamp01Finite(float64(alpha), 0)*255)))
		}
	}

	// 4. Four layered alpine mountain ridges + inter-layer valley mist.
	ridgeBlend := clamp01Finite((a-0.55)/0.45, 0)
	for idx, layer := range osSkyRidges {
		fillCol := lerpColor(layer.nightFill, layer.dayFill, ridgeBlend)
		rimCol := lerpColor(layer.nightRim, layer.dayRim, ridgeBlend)
		fillPath, rimPath := buildRidgePath(ox, oy, w, h, layer, a)
		p.FillPath(fillPath, fillCol)
		p.StrokePath(rimPath, layer.rimWidth, rimCol)

		// Soft atmospheric mist veil between layers 1->2 and 2->3.
		if idx == 0 || idx == 1 {
			mistTop := oy + h*(layer.baseYFrac-0.06+float32(a)*layer.parallaxDrop*0.55)
			mistH := h * 0.24
			mistAlpha := uint8(0x28)
			mistRGB := osRGBA(0x6e, 0xa8, 0xe8, mistAlpha)
			if a >= 0.75 {
				mistRGB = osRGBA(0xe8, 0xf3, 0xff, 0x48)
			}
			p.FillGradient(ui.Rect{X: ox, Y: mistTop, W: w, H: mistH}, ui.LinearGradient{
				Stops: []ui.GradientStop{
					{Color: osRGBA(mistRGB.R, mistRGB.G, mistRGB.B, 0x00), At: 0.0},
					{Color: mistRGB, At: 0.55},
					{Color: osRGBA(mistRGB.R, mistRGB.G, mistRGB.B, 0x00), At: 1.0},
				},
				Angle: 180,
			}, 0)
		}
	}

	// 5. Fluffy white cloud bank rising smoothly into daylight at altitude >= 0.70 (full sea at >= 0.85..1.00).
	if a >= 0.70 {
		cloudT := clamp01Finite((a-0.70)/0.30, 0)
		// Soft solid daylight deck at bottom so #0a2350 headline sits over clean cloud mist.
		deckY := h * (0.98 - float32(cloudT)*0.30)
		p.FillGradient(ui.Rect{X: ox, Y: oy + deckY - 36, W: w, H: h - deckY + 42}, ui.LinearGradient{
			Stops: []ui.GradientStop{
				{Color: osRGBA(0xf2, 0xf7, 0xff, 0x00), At: 0.00},
				{Color: osRGBA(0xf0, 0xf6, 0xff, uint8(float64(cloudT)*220)), At: 0.42},
				{Color: osRGBA(0xf2, 0xf7, 0xff, uint8(float64(cloudT)*248)), At: 0.76},
				{Color: osRGBA(0xed, 0xf5, 0xff, uint8(float64(cloudT)*255)), At: 1.00},
			},
			Angle: 180,
		}, 0)

		// Layered soft radial cloud puffs across horizon.
		type puff struct{ fx, fy, rx float32 }
		puffs := []puff{
			{0.05, 0.71, 130}, {0.20, 0.67, 145}, {0.36, 0.64, 135},
			{0.52, 0.69, 150}, {0.68, 0.62, 160}, {0.84, 0.65, 145}, {0.98, 0.70, 135},
			{0.12, 0.77, 165}, {0.32, 0.76, 170}, {0.58, 0.75, 175}, {0.79, 0.74, 170},
		}
		for _, pf := range puffs {
			cx := ox + pf.fx*w
			cy := oy + pf.fy*h + float32(1-cloudT)*h*0.24
			rad := pf.rx
			alpha := uint8(clamp01Finite(cloudT*0.92, 0) * 255)
			box := ui.Rect{X: cx - rad, Y: cy - rad*0.72, W: rad * 2, H: rad * 1.44}
			p.FillRadialGradient(box, ui.RadialGradient{
				Center: ui.Point{X: 0.5, Y: 0.5},
				Radius: rad * 0.92,
				Stops: []ui.GradientStop{
					{Color: osRGBA(0xff, 0xff, 0xff, alpha), At: 0.0},
					{Color: osRGBA(0xf2, 0xf7, 0xff, uint8(float64(alpha)*0.72)), At: 0.45},
					{Color: osRGBA(0xe6, 0xf0, 0xff, 0x00), At: 1.0},
				},
			}, 0)
		}
	}

	// 6. Subtle bottom scrim on dark-sky steps so bottom-left white display text stays >= 4.5:1.
	if a < 0.86 {
		scrimAlpha := uint8(clamp01Finite(1.0-a/0.92, 0.25) * 140)
		p.FillGradient(ui.Rect{X: ox, Y: oy + h*0.62, W: w, H: h * 0.38}, ui.LinearGradient{
			Stops: []ui.GradientStop{
				{Color: osRGBA(0x04, 0x0a, 0x1a, 0x00), At: 0.0},
				{Color: osRGBA(0x04, 0x0a, 0x1a, scrimAlpha), At: 1.0},
			},
			Angle: 180,
		}, 0)
	}

	// 7. Left-edge 17-tick vertical Altimeter rail (#rail, x=18..36).
	paintOpenskyAltimeterRail(p, bounds, a)
}

func paintOpenskyAltimeterRail(p *ui.Painter, bounds ui.Rect, alt float64) {
	const (
		railX   float32 = 18
		topY    float32 = 166
		botFrac float32 = 0.805
	)
	ox, oy, h := bounds.X, bounds.Y, bounds.H
	botY := h * botFrac
	if botY <= topY+40 {
		botY = topY + 40
	}
	span := botY - topY

	for i := 0; i < osAltimeterTickCount; i++ {
		frac := float64(i) / float64(osAltimeterTickCount-1)
		y := botY - float32(frac)*span
		isMajor := i%2 == 0
		tickW := float32(6.5)
		tickH := float32(1.2)
		if isMajor {
			tickW = 10.5
			tickH = 1.4
		}
		passed := frac <= alt+0.004

		col := osRGBA(0xff, 0xff, 0xff, 0x5c)
		if passed {
			col = osRGBA(0xff, 0xff, 0xff, 0xd8)
		}
		// Keep lower ticks softly legible over white cloud bank at ready daylight.
		if alt >= 0.88 && y > h*0.64 {
			if passed {
				col = osRGBA(0xff, 0xff, 0xff, 0xd0)
			} else {
				col = osRGBA(0xff, 0xff, 0xff, 0x90)
			}
		}
		p.Fill(ui.Rect{X: ox + railX, Y: oy + y - tickH*0.5, W: tickW, H: tickH}, col, tickH*0.5)
	}

	// Glowing horizontal pointer bar climbing with altitude.
	ptrY := oy + botY - float32(clamp01Finite(alt, 0))*span
	p.FillRadialGradient(ui.Rect{X: ox + railX - 8, Y: ptrY - 12, W: 36, H: 24}, ui.RadialGradient{
		Center: ui.Point{X: 0.5, Y: 0.5},
		Radius: 16,
		Stops: []ui.GradientStop{
			{Color: osGlow, At: 0.0},
			{Color: osRGBA(0x7c, 0xc4, 0xff, 0x00), At: 1.0},
		},
	}, 0)
	p.Fill(ui.Rect{X: ox + railX, Y: ptrY - 1.5, W: 20, H: 3}, osPrimary, 1.5)
}

// renderOpenskySkyBackdrop paints the full-bleed procedural GPU sky directly onto the Painter
// (no offscreen Canvas bitmap handle caching, so macOS Metal always reflects live altitude changes
// and still repaints at 0 fps when settled).
func renderOpenskySkyBackdrop(state *OnboardingUIState) {
	if state == nil {
		return
	}
	if state.sky == nil {
		state.sky = newSkyAltimeterState(control.StepAltitude(state.Step.Peek()))
	}
	sk := state.sky

	skyBox := ui.Box().Style(
		s.Position(s.Absolute),
		s.Top(0), s.Left(0), s.Right(0), s.Bottom(0),
	).AccessHidden(true).Draw(func(p *ui.Painter, r ui.Rect) {
		alt := sk.altSig.Get()
		reduceTransparency := state.ReduceTransparency != nil && state.ReduceTransparency.Get()
		paintOpenskySkyScene(p, r, alt, reduceTransparency)
	})
	ui.Watch(func() float64 {
		rt := 0.0
		if state.ReduceTransparency != nil && state.ReduceTransparency.Get() {
			rt = 10.0
		}
		return sk.altSig.Get() + rt
	}, func(_, _ float64) {
		skyBox.Repaint()
	})
}

// paintOpenskyVoiceWave draws the clean three-ridge mountain voice shape inside the Bar preview.
// Shows calm low ridges when level is quiet to prove the microphone is live.
func paintOpenskyVoiceWave(p *ui.Painter, r ui.Rect, level float32, phase float32) {
	if r.W <= 4 || r.H <= 4 {
		return
	}
	amp := float32(0.18)
	if level > 0 {
		lv := float32(clamp01Finite(float64(level), 0))
		amp = 0.22 + lv*0.72
	}
	baseY := r.Y + r.H*0.86
	layers := []struct {
		col   s.Color
		scale float32
		shift float32
	}{
		{osRGBA(0x66, 0xd7, 0xff, 0x70), 0.72, -0.14},
		{osRGBA(0xd3, 0xe3, 0xfa, 0xaa), 0.90, 0.09},
		{osPrimary, 1.00, 0.00},
	}
	const samples = 24
	for _, ly := range layers {
		var path ui.Path
		path.MoveTo(r.X, baseY)
		for i := 0; i <= samples; i++ {
			u := float32(i) / float32(samples)
			env := float32(math.Sin(float64(u) * math.Pi))
			env = env * env
			peak := float32(0.55 + 0.45*math.Abs(math.Sin(float64(u*3.6+phase+ly.shift)*math.Pi)))
			y := baseY - r.H*0.78*amp*ly.scale*env*peak
			path.LineTo(r.X+u*r.W, y)
		}
		path.LineTo(r.X+r.W, baseY)
		path.Close()
		p.FillPath(&path, ly.col)
	}
}
