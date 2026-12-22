package ui

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/web-casa/divemakeup/internal/config"
	"github.com/web-casa/divemakeup/internal/domain"
	"github.com/web-casa/divemakeup/internal/platform/observe"
)

func TestOpenskyFixesRGBAAndContrast(t *testing.T) {
	// s.Color.set is unexported, so verify alpha-scaled equality against s.RGBA indirectly
	// by verifying osRGBA produces non-zero channels and zero-alpha transparent matches cleanly.
	if osPrimary.R != 255 || osPrimary.G != 255 || osPrimary.B != 255 || osPrimary.A != 255 {
		t.Fatalf("unexpected osPrimary RGBA: %+v", osPrimary)
	}
	for _, pair := range openskyContrastPairs() {
		// Sanity verify all tokens are visible (A > 0) and contrast helper runs.
		if pair.Fg.A == 0 || pair.Bg.A == 0 {
			t.Fatalf("pair %q has zero-alpha color: fg=%+v bg=%+v", pair.Name, pair.Fg, pair.Bg)
		}
	}
	// Verify s.RGBA set=true behavior by comparing osRGBA with a known hex color.
	if osRGBA(0x17, 0x63, 0xe6, 0xff) != osAccent {
		t.Fatalf("osAccent mismatch: got %+v", osAccent)
	}
}

func TestOpenskyFixesTwoStageEscArm(t *testing.T) {
	now := time.Now()
	ctrl := NewTwoStageEscController(func() time.Time { return now })
	// After cancelling active listening, Arm() opens the 1s window so next idle Esc hides Bar.
	ctrl.Arm()
	now = now.Add(500 * time.Millisecond)
	if got := ctrl.HandleEsc(false, true); got != EscActionHideBar {
		t.Fatalf("expected EscActionHideBar after Arm within 1s, got %v", got)
	}
	// Expired arm falls back to closing drawer.
	ctrl.Arm()
	now = now.Add(1500 * time.Millisecond)
	if got := ctrl.HandleEsc(false, true); got != EscActionCloseDrawer {
		t.Fatalf("expected EscActionCloseDrawer after expired Arm, got %v", got)
	}
}

func TestOpenskyFixesNumberBadgeExclusionAndSingleUse(t *testing.T) {
	elems := []observe.UIElement{
		{Name: "UnderBar", Role: "AXButton", Enabled: true, Bounds: domain.Rect{X: 500, Y: 10, Width: 80, Height: 30}},
		{Name: "ClearBtn", Role: "AXButton", Enabled: true, Bounds: domain.Rect{X: 100, Y: 200, Width: 80, Height: 30}},
	}
	barRects := []domain.Rect{{X: 480, Y: 7, Width: 320, Height: 42}}
	targets, badges := BuildNumberedTargetsExcluding(
		elems,
		domain.Rect{X: 0, Y: 0, Width: 1280, Height: 800},
		domain.Point{},
		domain.Point{},
		domain.Size{Width: 1280, Height: 800},
		barRects,
		MaxNumberBadges,
	)
	if len(targets) != 1 || targets[0].Label != "ClearBtn" || len(badges) != 1 {
		t.Fatalf("expected bar-overlapping badge excluded, got targets=%+v badges=%+v", targets, badges)
	}

	var store NumberBadgeStore
	t0 := time.Now()
	gen1 := store.SetForWindow("d1", "w1", 10, targets, t0)
	if _, _, _, _, gotGen, ok := store.LookupWithMetaAndGen(1, t0); !ok || gotGen != gen1 {
		t.Fatalf("expected gen1 lookup hit, got gen=%d ok=%v", gotGen, ok)
	}
	gen2 := store.SetForWindow("d1", "w1", 10, targets, t0)
	if store.ConsumeIfGen(gen1, 1) {
		t.Fatal("stale gen1 must not consume newer gen2 badges")
	}
	if !store.ConsumeIfGen(gen2, 1) {
		t.Fatal("matching gen2 must consume active badge set once")
	}
	if _, _, ok := store.Lookup(1, t0); ok {
		t.Fatal("consumed badge set must be empty")
	}
}

func TestOpenskyFixesTrayStopShownAlongsideMicIssue(t *testing.T) {
	items := BuildTrayMenuWithState(TrayState{
		Lang:   LangEN,
		MicOff: true,
		Busy:   true,
	}, TrayCallbacks{}).Items()
	ids := make([]string, 0, len(items))
	for _, it := range items {
		if it != nil && it.ID != "" {
			ids = append(ids, it.ID)
		}
	}
	if !slices.Contains(ids, "turn_on_mic") || !slices.Contains(ids, "busy_stop") {
		t.Fatalf("STOP-1 violated: expected both turn_on_mic and busy_stop, got %v", ids)
	}
}

func TestOpenskyFixesLocalizationAndShortcutFormatting(t *testing.T) {
	if got := formatShortcutDisplayLabelForOS("Cmd+Space", "darwin"); got != "⌘ Space" {
		t.Fatalf("Cmd+Space on darwin = %q, want %q", got, "⌘ Space")
	}
	if got := formatOSVoiceLocalSummary(LangZH, osCopyFor(LangZH), "这台 Mac"); got != "在这台 Mac 上本地转写" {
		t.Fatalf("ZH Mac voice summary = %q", got)
	}
	for _, lang := range []Language{LangZH, LangZHTW, LangJA, LangKO, LangDE, LangES, LangFR} {
		msg := localizedProviderPrivacyNotice(lang, config.PlatformOpenAI, false)
		if msg == "" || strings.Contains(msg, "Requests go to OpenAI") {
			t.Fatalf("lang %s leaked English or empty PrivacyNotice: %q", lang, msg)
		}
		oc := openskyCopyFor(lang, "darwin")
		if oc.ReadyChipVoiceOff == "" || oc.ReadyChipAIOff == "" || oc.ReadyChipScreenOff == "" {
			t.Fatalf("lang %s missing explicit Ready off chips: %+v", lang, oc)
		}
		if oc.ReadyChipVoiceOff == oc.ReadyChipTurnOn || oc.ReadyChipAIOff == oc.ReadyChipTurnOn {
			t.Fatalf("lang %s Ready off chips must name what is off", lang)
		}
	}
	if config.DefaultTogglePTTHotkey != "Ctrl+Space" {
		t.Fatalf("config.DefaultTogglePTTHotkey = %q, want Ctrl+Space", config.DefaultTogglePTTHotkey)
	}
}
