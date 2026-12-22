package executor

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/web-casa/divemakeup/internal/domain"
)

func TestOpenskyExecutorActionsAndSlowerMouse(t *testing.T) {
	if mouseHeldMaxWait != 5*time.Second {
		t.Fatalf("expected mouseHeldMaxWait=5s (Spec §6.4), got %v", mouseHeldMaxWait)
	}

	// Visual markers are pure no-ops.
	for _, kind := range []domain.ActionKind{domain.ActionLabel, domain.ActionBox, domain.ActionLine} {
		handled, out, err := handleOpenskyAction(context.Background(), domain.Action{Kind: kind, Text: "Here"}, Options{})
		if !handled || out != domain.OutcomeVerified || err != nil {
			t.Fatalf("%s must be pure visual no-op, got handled=%v out=%v err=%v", kind, handled, out, err)
		}
	}

	// CopyRegion requires explicit valid rect and calls provider.
	if handled, out, err := handleOpenskyAction(context.Background(), domain.Action{Kind: domain.ActionCopyRegion}, Options{}); !handled || out != domain.OutcomeRejected || err == nil {
		t.Fatalf("missing copy_rect must fail closed, got %v %v %v", handled, out, err)
	}
	var gotRect domain.Rect
	handled, out, err := handleOpenskyAction(context.Background(), domain.Action{
		Kind:     domain.ActionCopyRegion,
		CopyRect: &domain.Rect{X: 10, Y: 20, Width: 200, Height: 100},
	}, Options{
		CopyRegionFn: func(_ context.Context, r domain.Rect) error {
			gotRect = r
			return nil
		},
	})
	if !handled || out != domain.OutcomeVerified || err != nil || gotRect.Width != 200 {
		t.Fatalf("copy_region failed: handled=%v out=%v err=%v rect=%+v", handled, out, err, gotRect)
	}

	// Record enforces 1..15s bounds and passes Movies/Videos directory.
	if _, out, err := handleOpenskyAction(context.Background(), domain.Action{Kind: domain.ActionRecord, RecordSeconds: 16}, Options{}); out != domain.OutcomeRejected || err == nil {
		t.Fatalf("record 16s must fail closed, got out=%v err=%v", out, err)
	}
	var gotDir string
	var gotSec int
	if _, out, err := handleOpenskyAction(context.Background(), domain.Action{Kind: domain.ActionRecord, RecordSeconds: 5}, Options{
		RecordFn: func(_ context.Context, sec int, dir string) (string, error) {
			gotSec = sec
			gotDir = dir
			return dir + "/rec.webm", nil
		},
	}); out != domain.OutcomeVerified || err != nil || gotSec != 5 || (!strings.HasSuffix(gotDir, "Movies") && !strings.HasSuffix(gotDir, "Videos")) {
		t.Fatalf("record 5s failed: out=%v err=%v sec=%d dir=%q", out, err, gotSec, gotDir)
	}

	// SlowerMouse doubles deliberate step duration relative to default balanced.
	_, fastDelay := interpolatePathForOptions(domain.Point{X: 0, Y: 0}, domain.Point{X: 300, Y: 0}, domain.SpeedBalanced, Options{SlowerMouse: false})
	_, slowDelay := interpolatePathForOptions(domain.Point{X: 0, Y: 0}, domain.Point{X: 300, Y: 0}, domain.SpeedBalanced, Options{SlowerMouse: true})
	if slowDelay <= fastDelay {
		t.Fatalf("expected SlowerMouse delay (%v) > default delay (%v)", slowDelay, fastDelay)
	}
}
