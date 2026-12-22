package takeover

import (
	"testing"
	"time"

	"github.com/web-casa/divemakeup/internal/domain"
)

func TestOpenskyLinuxThreeTierMouseSensitivity(t *testing.T) {
	base := time.Now()
	w := newWithRunner(&fakeRunner{}, Options{LinuxMouseSensitivity: "easily"})
	if w.LinuxMouseSensitivity() != "easily" {
		t.Fatalf("expected easily, got %s", w.LinuxMouseSensitivity())
	}

	// Easily: 5px during click, 6px before click.
	_ = w.ShouldPauseOnLinuxMove(base, domain.Point{X: 100, Y: 100}, true)
	if w.ShouldPauseOnLinuxMove(base.Add(50*time.Millisecond), domain.Point{X: 105, Y: 100}, true) {
		t.Fatal("easily should allow 5px during click")
	}
	if !w.ShouldPauseOnLinuxMove(base.Add(80*time.Millisecond), domain.Point{X: 106, Y: 100}, true) {
		t.Fatal("easily must pause on 6px during click")
	}
	_ = w.ShouldPauseOnLinuxMove(base, domain.Point{X: 100, Y: 100}, false)
	if w.ShouldPauseOnLinuxMove(base.Add(50*time.Millisecond), domain.Point{X: 106, Y: 100}, false) {
		t.Fatal("easily should allow 6px before click")
	}
	if !w.ShouldPauseOnLinuxMove(base.Add(80*time.Millisecond), domain.Point{X: 107, Y: 100}, false) {
		t.Fatal("easily must pause on 7px before click")
	}

	// Normal: 10px both during and before click.
	w.SetLinuxMouseSensitivity("normal")
	_ = w.ShouldPauseOnLinuxMove(base, domain.Point{X: 100, Y: 100}, false)
	if w.ShouldPauseOnLinuxMove(base.Add(50*time.Millisecond), domain.Point{X: 110, Y: 100}, false) {
		t.Fatal("normal should allow 10px")
	}
	if !w.ShouldPauseOnLinuxMove(base.Add(80*time.Millisecond), domain.Point{X: 111, Y: 100}, false) {
		t.Fatal("normal must pause on 11px")
	}

	// Less: 16px, plus slow drift <=64px at <=25px/s before click.
	w.SetLinuxMouseSensitivity("less")
	_ = w.ShouldPauseOnLinuxMove(base, domain.Point{X: 100, Y: 100}, false)
	if w.ShouldPauseOnLinuxMove(base.Add(100*time.Millisecond), domain.Point{X: 116, Y: 100}, false) {
		t.Fatal("less should allow 16px")
	}
	// 50px over 2.5s = 20px/s <= 25px/s and <= 64px -> tolerated.
	if w.ShouldPauseOnLinuxMove(base.Add(2500*time.Millisecond), domain.Point{X: 150, Y: 100}, false) {
		t.Fatal("less should tolerate slow drift <=64px at <=25px/s before click")
	}
	// 65px exceeds hard cap even at slow speed -> pause!
	if !w.ShouldPauseOnLinuxMove(base.Add(5*time.Second), domain.Point{X: 165, Y: 100}, false) {
		t.Fatal("less must pause when drift exceeds 64px")
	}
	// Fast drift >16px -> pause!
	_ = w.ShouldPauseOnLinuxMove(base, domain.Point{X: 100, Y: 100}, false)
	if !w.ShouldPauseOnLinuxMove(base.Add(500*time.Millisecond), domain.Point{X: 130, Y: 100}, false) {
		t.Fatal("less must pause on fast drift >25px/s beyond 16px")
	}
}
