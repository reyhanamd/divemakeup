package ui

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// OrbState selects the semantic mood of Dive Makeup's flat mascot ("Dive").
type OrbState int

const (
	OrbIdle OrbState = iota
	OrbListening
	OrbPaused
	OrbExec
	OrbSafetyStop
	OrbStopped
	OrbThinking
	OrbSpeaking
	OrbDone
)

// mascotPalette is the flat two-tone body gradient plus face ink for each OrbState. Status is always
// paired with the LiveBar's text label, never conveyed by color alone.
type mascotPalette struct {
	top, bottom, ink, halo s.Color
}

func mascotColors(st OrbState) mascotPalette {
	switch st {
	case OrbListening:
		return mascotPalette{s.Hex("#5EEAD4"), s.Hex("#0EA5A4"), s.Hex("#06343A"), s.RGBA(20, 184, 166, 0.22)}
	case OrbThinking:
		return mascotPalette{s.Hex("#60A5FA"), s.Hex("#2563EB"), s.Hex("#0B1B4D"), s.RGBA(59, 130, 246, 0.22)}
	case OrbSpeaking:
		return mascotPalette{s.Hex("#38BDF8"), s.Hex("#0284C7"), s.Hex("#082F49"), s.RGBA(2, 132, 199, 0.24)}
	case OrbDone:
		return mascotPalette{s.Hex("#34D399"), s.Hex("#047857"), s.Hex("#FFFFFF"), s.RGBA(16, 185, 129, 0.22)}
	case OrbExec:
		return mascotPalette{s.Hex("#FCD34D"), s.Hex("#F59E0B"), s.Hex("#4A2A04"), s.RGBA(245, 158, 11, 0.20)}
	case OrbSafetyStop:
		return mascotPalette{s.Hex("#FCA5A5"), s.Hex("#EF4444"), s.Hex("#4C0B0B"), s.RGBA(239, 68, 68, 0.20)}
	case OrbPaused, OrbStopped:
		return mascotPalette{s.Hex("#CBD5E1"), s.Hex("#94A3B8"), s.Hex("#1E293B"), s.RGBA(100, 116, 139, 0.14)}
	default:
		return mascotPalette{s.Hex("#38BDF8"), s.Hex("#2563EB"), s.Hex("#0B1B4D"), s.RGBA(37, 99, 235, 0.16)}
	}
}

// RenderGlacierOrb draws Dive Makeup's flat Fluent-style mascot: a two-tone gradient disc with a simple
// face whose expression follows the session state (happy arcs when idle, open attentive eyes while
// listening/thinking/speaking/acting, a crisp checkmark when done, sleepy lines when paused/stopped,
// alert dots on a safety stop). It bobs and blinks gently, listening/speaking add a soft pulsing halo,
// and every motion freezes under OS or user Reduce Motion.
// There is no 3D shading, specular highlight, or glass: the character matches the onboarding art.
func RenderGlacierOrb(size float32, stateFn func() OrbState, reduceMotionFn func() bool) ui.Element {
	// Reused per mascot instance so the always-visible animation allocates no paths per frame.
	var eyePaths [2]ui.Path
	var mouthPath ui.Path
	el := ui.Box().Style(s.Width(size), s.Height(size), s.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
		if p == nil || r.Empty() {
			return
		}
		st := OrbIdle
		if stateFn != nil {
			st = stateFn()
		}
		reduce := p.ReduceMotion()
		if reduceMotionFn != nil && reduceMotionFn() {
			reduce = true
		}
		pal := mascotColors(st)

		var sec float64
		animating := !reduce && (st == OrbIdle || st == OrbListening || st == OrbExec || st == OrbThinking || st == OrbSpeaking)
		if animating {
			sec = float64(p.Now().UnixNano()) / 1e9
			if st == OrbListening || st == OrbSpeaking {
				p.AnimationFrame()
			} else {
				p.AnimationFrameRate(30) // slow idle bob / thinking pulse needs no display-rate repaint
			}
		}

		cx := r.X + r.W*0.5
		cy := r.Y + r.H*0.5
		radius := r.W * 0.40

		// Gentle bob (idle/exec/thinking) or lively bounce (listening/speaking).
		if animating {
			amp := float64(r.W) * 0.025
			freq := 1.6
			if st == OrbListening || st == OrbSpeaking {
				amp = float64(r.W) * 0.035
				freq = 3.2
			}
			cy += float32(math.Sin(sec*freq) * amp)
		}

		// Soft flat halo: static for safety/thinking, breathing while listening or speaking.
		haloR := r.W * 0.5
		if (st == OrbListening || st == OrbSpeaking) && animating {
			haloR = r.W * float32(0.44+0.06*(0.5+0.5*math.Sin(sec*4.2)))
		}
		if st == OrbListening || st == OrbSpeaking || st == OrbSafetyStop {
			p.Fill(ui.Rect{X: cx - haloR, Y: r.Y + r.H*0.5 - haloR, W: haloR * 2, H: haloR * 2}, pal.halo, haloR)
		}
		if st == OrbSpeaking {
			ringR := radius * 1.14
			if animating {
				ringR = radius * float32(1.10+0.08*(0.5+0.5*math.Sin(sec*5.6)))
			}
			ringRect := ui.Rect{X: cx - ringR, Y: r.Y + r.H*0.5 - ringR, W: ringR * 2, H: ringR * 2}
			ringW := radius * 0.10
			if ringW < 1.2 {
				ringW = 1.2
			}
			p.Border(ringRect, s.RGBA(56, 189, 248, 0.55), ringW, ringR)
		}

		body := ui.Rect{X: cx - radius, Y: cy - radius, W: radius * 2, H: radius * 2}
		p.FillGradient(body, ui.LinearGradient{From: pal.top, To: pal.bottom, Angle: 155, Oklab: true}, radius)

		// Done state renders a crisp, unmistakable white checkmark badge instead of a face.
		if st == OrbDone {
			checkStroke := radius * 0.22
			if checkStroke < 2.0 {
				checkStroke = 2.0
			}
			path := mouthPath.Reset().
				MoveTo(cx-radius*0.36, cy+radius*0.02).
				LineTo(cx-radius*0.08, cy+radius*0.30).
				LineTo(cx+radius*0.38, cy-radius*0.26)
			p.StrokePath(path, checkStroke, pal.ink)
			return
		}

		// Face geometry (relative to body).
		eyeDX := radius * 0.36
		eyeY := cy - radius*0.04
		eyeW := radius * 0.26
		stroke := radius * 0.14
		if stroke < 1.4 {
			stroke = 1.4
		}

		// Blink every ~3.8s for ~140ms when eyes are open.
		blink := float32(1)
		if animating && (st == OrbListening || st == OrbExec || st == OrbThinking || st == OrbSpeaking) {
			if math.Mod(sec, 3.8) < 0.14 {
				blink = 0.15
			}
		}

		for i, side := range [2]float32{-1, 1} {
			ex := cx + side*eyeDX
			switch st {
			case OrbIdle:
				// Happy closed arcs (∩).
				path := eyePaths[i].Reset().MoveTo(ex-eyeW*0.5, eyeY+eyeW*0.22).
					QuadTo(ex, eyeY-eyeW*0.62, ex+eyeW*0.5, eyeY+eyeW*0.22)
				p.StrokePath(path, stroke, pal.ink)
			case OrbPaused, OrbStopped:
				// Sleepy flat lines.
				p.Line(ex-eyeW*0.46, eyeY+eyeW*0.1, ex+eyeW*0.46, eyeY+eyeW*0.1, stroke, pal.ink)
			default:
				// Open attentive eyes (listening / thinking / speaking / exec / safety).
				eh := eyeW * 0.78 * blink
				if eh < stroke {
					eh = stroke
				}
				ew := eyeW * 0.62
				if st == OrbSafetyStop {
					ew *= 0.82
					eh = eyeW * 0.62
				}
				p.Fill(ui.Rect{X: ex - ew*0.5, Y: eyeY - eh*0.5, W: ew, H: eh}, pal.ink, ew*0.5)
			}
		}

		// Expressive mouth / indicator for active conversational states.
		switch st {
		case OrbListening:
			mw := radius * 0.30
			my := cy + radius*0.34
			path := mouthPath.Reset().MoveTo(cx-mw*0.5, my).QuadTo(cx, my+mw*0.55, cx+mw*0.5, my)
			p.StrokePath(path, stroke*0.85, pal.ink)
		case OrbThinking:
			// Subtle 3-dot processing indicator (static crisp step under Reduce Motion).
			dotR := radius * 0.10
			if dotR < 1.2 {
				dotR = 1.2
			}
			dotY := cy + radius*0.36
			dotDX := radius * 0.28
			activeDot := 1
			if animating {
				activeDot = int(math.Floor(sec*3.5)) % 3
			}
			for i := 0; i < 3; i++ {
				dx := cx + float32(i-1)*dotDX
				rCur := dotR
				alpha := float32(0.55)
				if i == activeDot {
					rCur = dotR * 1.32
					alpha = 0.98
				}
				p.Fill(ui.Rect{X: dx - rCur, Y: dotY - rCur, W: rCur * 2, H: rCur * 2}, s.RGBA(255, 255, 255, alpha), rCur)
			}
		case OrbSpeaking:
			// Expressive speaking mouth arc with gentle cadence when motion is enabled.
			mw := radius * 0.36
			my := cy + radius*0.32
			depth := mw * 0.58
			if animating {
				depth = mw * float32(0.32+0.46*math.Abs(math.Sin(sec*9.0)))
			}
			path := mouthPath.Reset().MoveTo(cx-mw*0.5, my).QuadTo(cx, my+depth, cx+mw*0.5, my)
			p.StrokePath(path, stroke*0.90, pal.ink)
		case OrbSafetyStop:
			mw := radius * 0.18
			my := cy + radius*0.38
			p.Line(cx-mw*0.5, my, cx+mw*0.5, my, stroke*0.85, pal.ink)
		}
	})

	if stateFn != nil {
		ui.Watch(stateFn, func(_, _ OrbState) {
			el.Repaint()
		})
	}
	if reduceMotionFn != nil {
		ui.Watch(reduceMotionFn, func(_, _ bool) {
			el.Repaint()
		})
	}
	return el
}

// RenderVoiceWave draws 5 compact rounded bars pulsing smoothly while Listening is active.
func RenderVoiceWave(activeFn func() bool, reduceMotionFn func() bool) ui.Element {
	return RenderVoiceWaveWithRMS(activeFn, nil, reduceMotionFn)
}

// RenderVoiceWaveWithRMS draws 5 compact rounded bars driven by normalized real microphone RMS [0, 1].
// When rms == 0 while active, it shows a gentle low living baseline (0.22..0.34) rather than faking
// loud speech. Under Reduce Motion it renders pure in-place amplitude bars with zero AnimationFrame spin.
func RenderVoiceWaveWithRMS(activeFn func() bool, rmsFn func() float32, reduceMotionFn func() bool) ui.Element {
	el := ui.Box().Style(s.Width(26), s.Height(18), s.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
		if p == nil || r.Empty() || activeFn == nil || !activeFn() {
			return
		}
		reduce := p.ReduceMotion()
		if reduceMotionFn != nil && reduceMotionFn() {
			reduce = true
		}

		var rms float32
		if rmsFn != nil {
			v := rmsFn()
			if !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0) && v > 0 {
				if v > 1 {
					v = 1
				}
				rms = v
			}
		}

		var t float64
		if !reduce {
			if rms > 0 {
				t = float64(p.Now().UnixNano()) / 1e9 * 8.5
				p.AnimationFrame()
			} else {
				t = float64(p.Now().UnixNano()) / 1e9 * 3.0
				p.AnimationFrameRate(30) // gentle idle mic breathing needs no display-rate repaint
			}
		}

		idleBase := [5]float32{0.24, 0.30, 0.34, 0.28, 0.22}
		weights := [5]float32{0.58, 0.86, 1.0, 0.82, 0.62}
		barW := float32(3)
		gap := float32(2.5)
		totalW := float32(5)*barW + float32(4)*gap
		startX := r.X + (r.W-totalW)*0.5
		for i := 0; i < 5; i++ {
			var frac float32
			if rms <= 0 {
				frac = idleBase[i]
				if !reduce {
					breath := float32(0.5 + 0.5*math.Sin(t+float64(i)*0.9))
					frac = 0.22 + 0.12*breath*(idleBase[i]/0.34)
				}
			} else if reduce {
				frac = 0.24 + 0.76*rms*weights[i]
			} else {
				phase := float32(0.80 + 0.20*math.Sin(t+float64(i)*1.15))
				frac = 0.24 + 0.76*rms*weights[i]*phase
			}
			if frac > 1 {
				frac = 1
			}
			h := r.H * frac
			if h < 4 {
				h = 4
			}
			bar := ui.Rect{
				X: startX + float32(i)*(barW+gap),
				Y: r.Y + (r.H-h)*0.5,
				W: barW,
				H: h,
			}
			p.Fill(bar, s.Hex("#0EA5A4"), barW*0.5)
		}
	})
	if activeFn != nil {
		ui.Watch(activeFn, func(_, _ bool) {
			el.Repaint()
		})
	}
	if rmsFn != nil {
		ui.Watch(rmsFn, func(_, _ float32) {
			el.Repaint()
		})
	}
	if reduceMotionFn != nil {
		ui.Watch(reduceMotionFn, func(_, _ bool) {
			el.Repaint()
		})
	}
	return el
}

// RenderMountainWave draws Opensky v0.9.9's 3-ridge mountain voice shape (104x26 in Listening,
// 56x20 in Waiting) driven strictly by real microphone RMS [0, 1].
// When silent (rms == 0), it displays a low alive ridge baseline so the user knows the mic is live
// without faking speech. Under Reduce Motion, ridges rise in place vertically with zero horizontal scroll.
func RenderMountainWave(w, h float32, activeFn func() bool, rmsFn func() float32, reduceMotionFn func() bool) ui.Element {
	if w <= 0 {
		w = osWaveListenW
	}
	if h <= 0 {
		h = osWaveListenH
	}
	el := ui.Box().Style(s.Width(w), s.Height(h), s.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
		if p == nil || r.Empty() || activeFn == nil || !activeFn() {
			return
		}
		reduce := p.ReduceMotion()
		if reduceMotionFn != nil && reduceMotionFn() {
			reduce = true
		}
		var rms float32
		if rmsFn != nil {
			v := rmsFn()
			if !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0) && v > 0 {
				if v > 1 {
					v = 1
				}
				rms = v
			}
		}

		var phase float64
		if !reduce {
			if rms > 0.01 {
				phase = float64(p.Now().UnixNano()) / 1e9 * 5.2
				p.AnimationFrame()
			} else {
				phase = float64(p.Now().UnixNano()) / 1e9 * 1.8
				p.AnimationFrameRate(30)
			}
		}

		baseY := r.Y + r.H - 2
		maxAmp := r.H - 4
		if maxAmp < 6 {
			maxAmp = 6
		}
		type ridgeSpec struct {
			ampScale float64
			baseFrac float64
			freq     float64
			shift    float64
			fill     s.Color
			stroke   s.Color
			strokeW  float32
		}
		ridges := [3]ridgeSpec{
			// Back ice-blue silhouette ridge
			{ampScale: 0.72, baseFrac: 0.22, freq: 1.0, shift: -0.9, fill: s.RGBA(0x66, 0xd7, 0xff, 0.28), stroke: s.RGBA(0x66, 0xd7, 0xff, 0.55), strokeW: 1.0},
			// Mid sky-blue mountain ridge
			{ampScale: 0.86, baseFrac: 0.19, freq: 1.18, shift: 0.75, fill: s.RGBA(0x26, 0x8b, 0xff, 0.44), stroke: s.RGBA(0x66, 0xd7, 0xff, 0.85), strokeW: 1.15},
			// Primary white foreground mountain ridge
			{ampScale: 1.0, baseFrac: 0.16, freq: 1.32, shift: 0.0, fill: s.RGBA(0xff, 0xff, 0xff, 0.90), stroke: osText, strokeW: 1.4},
		}

		const samples = 24
		if rms > 0.05 && !reduce {
			glowRect := ui.Rect{X: r.X + r.W*0.18, Y: baseY - maxAmp*rms*0.65, W: r.W * 0.64, H: maxAmp*rms*0.65 + 2}
			p.Fill(glowRect, s.RGBA(0x7c, 0xc4, 0xff, 0.16*rms), glowRect.H*0.5)
		}

		for ri, rg := range ridges {
			path := &ui.Path{}
			crest := &ui.Path{}
			path.MoveTo(r.X, baseY)
			for i := 0; i <= samples; i++ {
				u := float64(i) / float64(samples)
				// Smooth center bell envelope so ridges taper cleanly to baseline at left/right edges.
				env := math.Pow(math.Sin(u*math.Pi), 1.45)
				var mod float64
				if reduce {
					// In-place vertical rise only — zero horizontal phase scroll.
					mod = 0.62 + 0.38*math.Sin((u-0.5)*math.Pi*2.4*rg.freq+rg.shift)
					if mod < 0.2 {
						mod = 0.2
					}
				} else {
					waveA := 0.5 + 0.5*math.Sin((u-0.5)*math.Pi*2.8*rg.freq+rg.shift+phase*float64(ri+1)*0.42)
					waveB := 0.5 + 0.5*math.Cos((u-0.5)*math.Pi*5.2*rg.freq-phase*0.65+float64(ri))
					mod = 0.40 + 0.60*(0.65*waveA+0.35*waveB)
				}
				frac := rg.baseFrac*env + float64(rms)*rg.ampScale*env*mod
				if frac > 1.0 {
					frac = 1.0
				}
				px := r.X + float32(u)*r.W
				py := baseY - float32(frac)*maxAmp
				path.LineTo(px, py)
				if i == 0 {
					crest.MoveTo(px, py)
				} else {
					crest.LineTo(px, py)
				}
			}
			path.LineTo(r.X+r.W, baseY).Close()
			p.FillPath(path, rg.fill)
			p.StrokePath(crest, rg.strokeW, rg.stroke)
		}
	})
	if activeFn != nil {
		ui.Watch(activeFn, func(_, _ bool) { el.Repaint() })
	}
	if rmsFn != nil {
		ui.Watch(rmsFn, func(_, _ float32) { el.Repaint() })
	}
	if reduceMotionFn != nil {
		ui.Watch(reduceMotionFn, func(_, _ bool) { el.Repaint() })
	}
	return el
}
