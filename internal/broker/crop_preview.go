package broker

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"math"

	"github.com/web-casa/divemakeup/internal/domain"
)

const (
	approvalCropTargetHeight = 104
	approvalCropMaxWidth     = 320
	approvalCropMaxPNGBytes  = 256 * 1024 // <= 256 KiB hard ceiling on IPC approval previews
)

func mapCropPointToFramePixel(pt domain.Point, displayID string, layout domain.CompositionLayout, fb image.Rectangle, physicalSpace bool) (domain.Point, bool) {
	if !pt.Valid() || fb.Empty() {
		return domain.Point{}, false
	}
	if len(layout.Tiles) > 0 {
		if mapped, ok := mapDesktopPointToFramePixel(domain.ActionProposal{Action: domain.Action{TargetPoint: pt, DisplayID: displayID}}, layout, fb, physicalSpace); ok {
			return mapped, true
		}
		// Fallback using display origin and frameWidth/displayBounds.Width ratio (e.g. Retina 2x captures).
		for _, tile := range layout.Tiles {
			if displayID != "" && tile.DisplayID != displayID {
				continue
			}
			db := tile.LogicalBounds
			if physicalSpace && tile.PhysicalBounds.Valid() {
				db = tile.PhysicalBounds
			}
			if !db.Valid() || db.Width <= 0 || db.Height <= 0 {
				continue
			}
			if pt.X >= db.X && pt.X < db.X+db.Width && pt.Y >= db.Y && pt.Y < db.Y+db.Height {
				sx := float64(fb.Dx()) / db.Width
				sy := float64(fb.Dy()) / db.Height
				mapped := domain.Point{
					X: float64(fb.Min.X) + (pt.X-db.X)*sx,
					Y: float64(fb.Min.Y) + (pt.Y-db.Y)*sy,
				}
				if mapped.Valid() {
					return mapped, true
				}
			}
		}
		return domain.Point{}, false
	}
	return pt, true
}

// buildApprovalCropPreviewPNG extracts a bounded <=104px-high target screenshot preview PNG
// around act.TargetPoint (or act.CopyRect) from the verified observation frame.
// Returns nil silently if no image is available, coordinates are invalid, or encoded PNG > 256 KiB.
func buildApprovalCropPreviewPNG(
	src *image.RGBA,
	jpegBytes []byte,
	act domain.Action,
	layout domain.CompositionLayout,
	physicalSpace bool,
) []byte {
	switch act.Kind {
	case domain.ActionClick, domain.ActionDoubleClick, domain.ActionRightClick, domain.ActionDrag, domain.ActionCopyRegion:
	default:
		return nil
	}

	if src == nil && len(jpegBytes) > 0 {
		if img, err := jpeg.Decode(bytes.NewReader(jpegBytes)); err == nil && img != nil {
			b := img.Bounds()
			rgba := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
			draw.Draw(rgba, rgba.Bounds(), img, b.Min, draw.Src)
			src = rgba
		}
	}
	if src == nil {
		return nil
	}
	fb := src.Bounds()
	if fb.Dx() <= 0 || fb.Dy() <= 0 {
		return nil
	}

	var centerX, centerY int
	haveCenter := false
	if act.Kind == domain.ActionCopyRegion && act.CopyRect != nil && act.CopyRect.Valid() {
		centerPt := domain.Point{
			X: act.CopyRect.X + act.CopyRect.Width/2,
			Y: act.CopyRect.Y + act.CopyRect.Height/2,
		}
		if mapped, ok := mapCropPointToFramePixel(centerPt, act.DisplayID, layout, fb, physicalSpace); ok {
			centerX = int(math.Round(mapped.X))
			centerY = int(math.Round(mapped.Y))
			haveCenter = true
		}
	} else if act.TargetPoint.Valid() {
		if mapped, ok := mapCropPointToFramePixel(act.TargetPoint, act.DisplayID, layout, fb, physicalSpace); ok {
			centerX = int(math.Round(mapped.X))
			centerY = int(math.Round(mapped.Y))
			haveCenter = true
		}
	}
	if !haveCenter {
		return nil
	}
	centerX = min(max(centerX, fb.Min.X), fb.Max.X-1)
	centerY = min(max(centerY, fb.Min.Y), fb.Max.Y-1)

	// Extract a generous ~3:1 crop around the target point, then scale cleanly to <=104px height.
	cropH := min(156, fb.Dy())
	cropW := min(cropH*3, fb.Dx())
	if cropW < 1 || cropH < 1 {
		return nil
	}

	x0 := centerX - cropW/2
	y0 := centerY - cropH/2
	if x0 < fb.Min.X {
		x0 = fb.Min.X
	}
	if y0 < fb.Min.Y {
		y0 = fb.Min.Y
	}
	if x0+cropW > fb.Max.X {
		x0 = fb.Max.X - cropW
	}
	if y0+cropH > fb.Max.Y {
		y0 = fb.Max.Y - cropH
	}

	outH := min(approvalCropTargetHeight, cropH)
	outW := int(math.Round(float64(cropW) * float64(outH) / float64(cropH)))
	outW = min(max(outW, 1), approvalCropMaxWidth)

	dst := image.NewRGBA(image.Rect(0, 0, outW, outH))
	for dy := 0; dy < outH; dy++ {
		sy := y0 + (dy*cropH)/outH
		for dx := 0; dx < outW; dx++ {
			sx := x0 + (dx*cropW)/outW
			dst.SetRGBA(dx, dy, src.RGBAAt(sx, sy))
		}
	}

	// Draw a crisp sky-blue (#268bff) target ring around the projected target point.
	tx := ((centerX - x0) * outW) / cropW
	ty := ((centerY - y0) * outH) / cropH
	ringColor := color.RGBA{R: 0x26, G: 0x8b, B: 0xff, A: 0xff}
	haloColor := color.RGBA{R: 0x66, G: 0xd7, B: 0xff, A: 0xcc}
	drawTargetRing(dst, tx, ty, 16, 2, ringColor, haloColor)

	var buf bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	if err := enc.Encode(&buf, dst); err != nil {
		return nil
	}
	if buf.Len() == 0 || buf.Len() > approvalCropMaxPNGBytes {
		return nil
	}
	return buf.Bytes()
}

func drawTargetRing(dst *image.RGBA, cx, cy, radius, thickness int, inner, outer color.RGBA) {
	b := dst.Bounds()
	rMin := float64(radius - thickness)
	rMax := float64(radius)
	rHalo := float64(radius + 2)
	for y := cy - radius - 3; y <= cy+radius+3; y++ {
		if y < b.Min.Y || y >= b.Max.Y {
			continue
		}
		for x := cx - radius - 3; x <= cx+radius+3; x++ {
			if x < b.Min.X || x >= b.Max.X {
				continue
			}
			dist := math.Hypot(float64(x-cx), float64(y-cy))
			switch {
			case dist >= rMin && dist <= rMax:
				dst.SetRGBA(x, y, inner)
			case dist > rMax && dist <= rHalo:
				dst.SetRGBA(x, y, outer)
			}
		}
	}
}
