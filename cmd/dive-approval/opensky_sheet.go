package main

import (
	"bytes"
	"image/png"
	"math"
	"runtime"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/web-casa/divemakeup/internal/domain"
)

// Self-contained Night-Blue surface tokens for isolated cmd/dive-approval
// (Gate 3: cmd/dive-approval must never import internal/ui).
var (
	nbText          = s.Hex("#ffffff")
	nbText2         = s.RGBA(0xd3, 0xe3, 0xfa, float32(0xd9)/255.0) // #d3e3fad9
	nbOnLight       = s.Hex("#0a2350")
	nbSurfaceTop    = s.RGBA(0x22, 0x36, 0x5f, float32(0xf7)/255.0) // #22365ff7
	nbSurfaceBottom = s.RGBA(0x10, 0x1c, 0x3a, float32(0xfa)/255.0) // #101c3afa
	nbSurfaceSolid  = s.Hex("#1a2a4d")
	nbLine          = s.RGBA(0xff, 0xff, 0xff, float32(0x1f)/255.0) // #ffffff1f
	nbFill          = s.RGBA(0xff, 0xff, 0xff, float32(0x1c)/255.0) // #ffffff1c
	nbFillHover     = s.RGBA(0xff, 0xff, 0xff, float32(0x30)/255.0) // #ffffff30
	nbPrimary       = s.Hex("#ffffff")
	nbKeyFace       = s.Hex("#d7e7fa")
	nbAccent        = s.Hex("#1763e6")
	nbSky           = s.Hex("#268bff")
	nbIce           = s.Hex("#66d7ff")
	nbIndigo        = s.Hex("#3844df")
	nbStop          = s.Hex("#ff8d85")
	nbCropBackdrop  = s.Hex("#eef6ff")

	nbCardGrad = ui.LinearGradient{
		From:  nbSurfaceTop,
		To:    nbSurfaceBottom,
		Angle: 180,
		Oklab: true,
	}
	nbLogoGrad = ui.LinearGradient{
		From:  nbSky,
		To:    nbIndigo,
		Angle: 145,
		Oklab: true,
	}
)

const (
	approvalSheetWidth        = 352
	approvalSheetBaseHeight   = 196
	approvalSheetCropHeight   = 104
	approvalSheetCropExtraH   = 106
	approvalSheetBarTopOffset = 7
	approvalCropMaxPNGBytes   = 256 * 1024
)

func approvalSheetRadius() float32 {
	if runtime.GOOS == "darwin" {
		return 22
	}
	return 12
}

func approvalButtonRadius() float32 {
	if runtime.GOOS == "darwin" {
		return 999
	}
	return 8
}

func approvalCropRadius() float32 {
	if runtime.GOOS == "darwin" {
		return 14
	}
	return 8
}

func approvalTargetRectCollides(pos mygo.Point, winW, winH int, targetX, targetY float64, hasTarget bool, targetRect *domain.Rect) bool {
	if !hasTarget {
		return false
	}
	if targetRect != nil && targetRect.Valid() {
		expanded := mygo.Rectangle{
			X:      pos.X - approvalTargetClearPx,
			Y:      pos.Y - approvalTargetClearPx,
			Width:  winW + 2*approvalTargetClearPx,
			Height: winH + 2*approvalTargetClearPx,
		}
		return targetRect.X < float64(expanded.X+expanded.Width) &&
			float64(expanded.X) < targetRect.X+targetRect.Width &&
			targetRect.Y < float64(expanded.Y+expanded.Height) &&
			float64(expanded.Y) < targetRect.Y+targetRect.Height
	}
	if math.IsNaN(targetX) || math.IsInf(targetX, 0) || math.IsNaN(targetY) || math.IsInf(targetY, 0) {
		return false
	}
	return approvalWindowHitsTarget(pos, winW, winH, targetX, targetY)
}

// computeBarAnchoredApprovalPos anchors the 352px Night-Blue sheet at The Bar slot
// (top-center: wa.X + (wa.Width-winW)/2, wa.Y + 7), dodging to a safe corner ONLY when
// the action's target point/rect lies underneath that top-center card (3A / §2.1).
func computeBarAnchoredApprovalPos(winW, winH int, displays []mygo.Display, targetX, targetY float64, hasTarget bool, targetRect *domain.Rect) mygo.Point {
	if winW <= 0 {
		winW = approvalSheetWidth
	}
	if winH <= 0 {
		winH = approvalSheetBaseHeight
	}
	if hasTarget && targetRect == nil && (math.IsNaN(targetX) || math.IsInf(targetX, 0) || math.IsNaN(targetY) || math.IsInf(targetY, 0)) {
		hasTarget = false
	}

	var wa mygo.Rectangle
	haveChosen := false
	if hasTarget {
		px, py := targetX, targetY
		if targetRect != nil && targetRect.Valid() {
			px = targetRect.X + targetRect.Width/2
			py = targetRect.Y + targetRect.Height/2
		}
		for _, d := range displays {
			rect, ok := approvalDisplayUsableRect(d)
			if !ok {
				continue
			}
			if approvalDisplayContainsPoint(d, px, py) {
				wa = rect
				haveChosen = true
				break
			}
		}
	}
	if !haveChosen {
		for _, d := range displays {
			rect, ok := approvalDisplayUsableRect(d)
			if !ok {
				continue
			}
			if !haveChosen {
				wa = rect
				haveChosen = true
			}
			if d.Primary {
				wa = rect
				haveChosen = true
				break
			}
		}
	}
	if !haveChosen {
		return defaultApprovalFallbackPos
	}

	barX := wa.X + (wa.Width-winW)/2
	if barX < wa.X {
		barX = wa.X
	}
	barY := wa.Y + approvalSheetBarTopOffset
	if wa.Height < winH+approvalSheetBarTopOffset {
		barY = wa.Y
	}
	barPos := mygo.Point{X: barX, Y: barY}
	if !approvalTargetRectCollides(barPos, winW, winH, targetX, targetY, hasTarget, targetRect) {
		return barPos
	}
	return computeSafeApprovalCorner(winW, winH, displays, targetX, targetY, hasTarget)
}

func decodeCropPreviewBitmap(raw []byte) *ui.Bitmap {
	if len(raw) == 0 || len(raw) > approvalCropMaxPNGBytes {
		return nil
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(raw))
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > 2048 || cfg.Height > 2048 {
		return nil
	}
	bm, err := ui.DecodeBitmap(raw)
	if err != nil {
		return nil
	}
	return bm
}

func inferApprovalCategory(p ApprovalPrompt) string {
	switch p.EffectiveEffect {
	case domain.EffectPay:
		return "pay"
	case domain.EffectDelete:
		return "delete"
	case domain.EffectRun:
		return "run"
	case domain.EffectSend:
		return "send"
	case domain.EffectRecord:
		return "record"
	case domain.EffectMove:
		return "move"
	case domain.EffectAgree:
		return "agree"
	}
	switch strings.ToLower(strings.TrimSpace(p.FloorCategory)) {
	case "pay", "payment":
		return "pay"
	case "delete":
		return "delete"
	case "run", "terminal", "terminal_run", "high_risk_app", "invalid_open_app", "invalid_open_url", "credential", "admin":
		return "run"
	case "send", "chat_send":
		return "send"
	case "record":
		return "record"
	case "move":
		return "move"
	case "agree":
		return "agree"
	}
	if p.ActionKind == domain.ActionRecord {
		return "record"
	}
	h := strings.ToLower(strings.TrimSpace(p.QuestionHeading + " " + p.CancelVerb))
	switch {
	case strings.Contains(h, "pay"):
		return "pay"
	case strings.Contains(h, "delete"), strings.Contains(h, "keep"):
		return "delete"
	case strings.Contains(h, "run"):
		return "run"
	case strings.Contains(h, "send"):
		return "send"
	case strings.Contains(h, "record"):
		return "record"
	case strings.Contains(h, "move"):
		return "move"
	default:
		return ""
	}
}

func pairedCancelVerb(p ApprovalPrompt, c approvalCopy) string {
	if c.lang == "en" {
		if v := strings.TrimSpace(p.CancelVerb); v != "" {
			return EscapeApprovalText(v, 40)
		}
	}
	switch inferApprovalCategory(p) {
	case "pay":
		return c.cancelPay
	case "delete":
		return c.cancelDelete
	case "run":
		return c.cancelRun
	case "send":
		return c.cancelSend
	case "record":
		return c.cancelRecord
	case "move":
		return c.cancelMove
	default:
		return c.cancelDefault
	}
}

func questionHeadingText(p ApprovalPrompt, c approvalCopy) string {
	if c.lang == "en" {
		if h := strings.TrimSpace(p.QuestionHeading); h != "" {
			return EscapeApprovalText(h, 96)
		}
	}
	switch inferApprovalCategory(p) {
	case "pay":
		return c.headingPay
	case "delete":
		return c.headingDelete
	case "run":
		return c.headingRun
	case "send":
		return c.headingSend
	case "record":
		return c.headingRecord
	case "move":
		return c.headingMove
	case "agree":
		return c.headingAllow
	}
	switch p.ActionKind {
	case domain.ActionClick, domain.ActionDoubleClick, domain.ActionRightClick:
		return c.headingClick
	case domain.ActionText:
		return c.headingType
	case domain.ActionHotkey, domain.ActionPress:
		return c.headingPress
	case domain.ActionRecord:
		return c.headingRecord
	}
	sum, _ := formatLocalizedActionSummary(p, c)
	if line, _, ok := strings.Cut(sum, "\n"); ok {
		return line
	}
	return sum
}

func voiceBlockedVerb(p ApprovalPrompt, c approvalCopy) string {
	switch inferApprovalCategory(p) {
	case "pay":
		return c.voiceVerbPay
	case "delete":
		return c.voiceVerbDelete
	case "run":
		return c.voiceVerbRun
	case "send":
		return c.voiceVerbSend
	default:
		return c.voiceVerbApprove
	}
}

func voiceCaptionText(p ApprovalPrompt, c approvalCopy) string {
	if p.VoiceAllowPermitted {
		cv := pairedCancelVerb(p, c)
		return strings.ReplaceAll(c.voiceAllowedFmt, "%s", cv)
	}
	verb := voiceBlockedVerb(p, c)
	return strings.ReplaceAll(c.voiceBlockedFmt, "%s", verb)
}

func drawMountainArrowBadge(p *ui.Painter, r ui.Rect) {
	rad := float32(7)
	if runtime.GOOS != "darwin" {
		rad = 5
	}
	p.FillGradient(r, nbLogoGrad, rad)
	// Subtle upward mountain-arrow mark matching Opensky's 28px header badge.
	cx := r.X + r.W/2
	cy := r.Y + r.H/2
	arrow := &ui.Path{}
	arrow.MoveTo(cx, r.Y+6)
	arrow.LineTo(r.X+r.W-6, r.Y+r.H-6)
	arrow.LineTo(cx, cy+2)
	arrow.LineTo(r.X+6, r.Y+r.H-6)
	arrow.Close()
	p.FillPath(arrow, nbText)
}

func drawStaticMountainWave(p *ui.Painter, r ui.Rect) {
	baseY := r.Y + r.H - 3
	// Back ridge (ice translucent)
	back := &ui.Path{}
	back.MoveTo(r.X, baseY)
	back.QuadTo(r.X+r.W*0.30, r.Y+r.H*0.58, r.X+r.W*0.55, r.Y+r.H*0.42)
	back.QuadTo(r.X+r.W*0.78, r.Y+r.H*0.20, r.X+r.W, baseY)
	back.Close()
	p.FillPath(back, s.RGBA(0x66, 0xd7, 0xff, 0.35))

	// Middle ridge (soft white)
	mid := &ui.Path{}
	mid.MoveTo(r.X+4, baseY)
	mid.QuadTo(r.X+r.W*0.36, r.Y+r.H*0.38, r.X+r.W*0.64, r.Y+r.H*0.52)
	mid.QuadTo(r.X+r.W*0.84, r.Y+r.H*0.34, r.X+r.W, baseY)
	mid.Close()
	p.FillPath(mid, s.RGBA(0xd7, 0xe7, 0xfa, 0.65))

	// Front peak ridge (crisp white)
	front := &ui.Path{}
	front.MoveTo(r.X+8, baseY)
	front.LineTo(r.X+r.W*0.56, r.Y+r.H*0.48)
	front.LineTo(r.X+r.W*0.72, r.Y+r.H*0.64)
	front.LineTo(r.X+r.W*0.84, r.Y+r.H*0.46)
	front.LineTo(r.X+r.W-2, baseY)
	front.Close()
	p.FillPath(front, nbText)
}

func drawStopSquareIcon(p *ui.Painter, r ui.Rect) {
	p.Fill(r, nbPrimary, 999)
	sq := ui.Rect{X: r.X + (r.W-8)/2, Y: r.Y + (r.H-8)/2, W: 8, H: 8}
	p.Fill(sq, nbOnLight, 2)
}

func drawMicOutlineIcon(p *ui.Painter, r ui.Rect) {
	// Render crisp 13x13 outline mic using direct Border/Fill/Clip primitives (reliable on Metal).
	micCol := s.RGBA(0x66, 0xd7, 0xff, 0.95)
	const size = float32(13)
	ox := r.X + (r.W-size)/2
	oy := r.Y + (r.H-size)/2

	// Capsule outline (5x7 pill).
	capRect := ui.Rect{X: ox + 4.0, Y: oy + 0.5, W: 5.0, H: 7.2}
	p.Border(capRect, micCol, 1.3, 2.5)

	// U-shaped cradle arc: rounded box border clipped to its lower half.
	cradleRect := ui.Rect{X: ox + 2.0, Y: oy + 2.2, W: 9.0, H: 7.4}
	clipBottom := ui.Rect{X: ox + 1.0, Y: oy + 5.2, W: 11.0, H: 5.2}
	p.Clip(clipBottom, 0, func() {
		p.Border(cradleRect, micCol, 1.25, 4.5)
	})

	// Stem and base foot.
	p.Fill(ui.Rect{X: ox + 5.85, Y: oy + 9.4, W: 1.3, H: 2.3}, micCol, 0)
	p.Fill(ui.Rect{X: ox + 3.5, Y: oy + 11.3, W: 6.0, H: 1.25}, micCol, 0.6)
}

// isExplicitKeyboardApproveShortcut returns true for Cmd+Enter (macOS) or Ctrl+Enter (Win/Linux)
// without key repeat. Unshifted Enter is intentionally NOT matched here (ASK-7).
func isExplicitKeyboardApproveShortcut(k ui.KeyEvent) bool {
	if k.Repeat || k.Key != ui.KeyEnter {
		return false
	}
	if runtime.GOOS == "darwin" {
		return k.Mods&ui.Super != 0 && k.Mods&(ui.Alt|ui.Shift) == 0
	}
	return k.Mods&ui.Ctrl != 0 && k.Mods&(ui.Alt|ui.Shift) == 0
}
