package ui

import (
	"errors"
	"image"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"

	mygoui "github.com/egoist/mygo/ui"

	"github.com/web-casa/divemakeup/internal/config"
	"github.com/web-casa/divemakeup/internal/control"
	"github.com/web-casa/divemakeup/internal/domain"
	"github.com/web-casa/divemakeup/internal/dsl"
	"github.com/web-casa/divemakeup/internal/platform/observe"
)

func TestOpenskyBar_Idle240x42_HoverZeroMicShift_And11States(t *testing.T) {
	lb := NewCompactLiveBarState(LangEN, 1)
	if w, h := lb.DesiredSize(); w != 240 || h != 42 {
		t.Fatalf("resting idle Bar must be 240x42 (bar.jpg), got %dx%d", w, h)
	}
	// Resting capsule must stay 240x42 even when launcher is connected (no resting mode-badge clutter).
	lb.LauncherConnected.Set(true)
	lb.ExecMode.Set(true)
	if w, h := lb.DesiredSize(); w != 240 || h != 42 {
		t.Fatalf("resting idle Bar with exec mode must remain 240x42, got %dx%d", w, h)
	}

	tt := mygoui.NewTester(func() { RenderLiveBar(lb) }, 400, 42)
	defer tt.Close()
	tt.Frame()

	// BAR-1: Right-hand 30x30 Mic button must NOT shift coordinates when hovered or across active states.
	micIdle, ok := tt.Find(copyFor(LangEN).PTTIdle)
	if !ok {
		t.Fatalf("expected idle Mic button on Bar; access=%+v", tt.AccessAll())
	}
	lb.Hovered.Set(true)
	tt.Frame()
	micHover, ok := tt.Find(copyFor(LangEN).PTTIdle)
	if !ok {
		t.Fatal("expected Mic button while hovered")
	}
	if micIdle != micHover {
		t.Fatalf("BAR-1 violated: Mic button shifted on hover! idle=%+v hover=%+v", micIdle, micHover)
	}

	// Verify 3-ridge real-RMS mountain wave in Listening responds to RMS 0.0 -> 0.90.
	lb.Hovered.Set(false)
	lb.Listening.Set(true)
	lb.MicRMS.Set(0.0)
	lb.ReduceMotion.Set(true)
	tt.Frame()
	imgLow := tt.Image()
	stopListen, ok := tt.Find(v0711Label(LangEN, "voice_tap_to_send"))
	if !ok {
		t.Fatal("expected white active voice circle while listening")
	}
	if stopListen.W != 30 || stopListen.H != 30 {
		t.Fatalf("expected 30x30 Stop circle, got %.0fx%.0f", stopListen.W, stopListen.H)
	}
	lb.MicRMS.Set(0.90)
	tt.Frame()
	imgHigh := tt.Image()
	if diff := pixelDiffRatio(imgLow, imgHigh, image.Rectangle{}, 6); diff <= 0.0001 {
		t.Fatalf("3-ridge mountain wave did not visibly change for RMS 0->0.90: diff=%.6f", diff)
	}
	lb.Listening.Set(false)

	// Recording state: red dot + Recording, 0:04 of 0:10 + Stop.
	lb.RecordingActive.Set(true)
	lb.RecordingElapsedSec.Set(4)
	lb.RecordingTotalSec.Set(10)
	tt.Frame()
	if !tt.HasText("Recording, 0:04 of 0:10") {
		t.Fatalf("expected Recording clock text; texts=%v", tt.Texts())
	}
	lb.RecordingActive.Set(false)

	// Paused state: Paused. You took over. + Carry on button.
	carriedOn := 0
	lb.OnCarryOn = func() { carriedOn++ }
	lb.PausedTakeover.Set(true)
	tt.Frame()
	if !tt.HasText("Paused. You took over.") {
		t.Fatalf("expected Paused text; texts=%v", tt.Texts())
	}
	if err := tt.Click("Carry on"); err != nil {
		t.Fatalf("click Carry on: %v", err)
	}
	if carriedOn != 1 {
		t.Fatalf("expected OnCarryOn called once, got %d", carriedOn)
	}
	lb.PausedTakeover.Set(false)

	// Waiting state, Missed state, Done state, Numbers state, Learning state.
	lb.WaitingForUser.Set(true)
	tt.Frame()
	if !tt.HasText("Waiting for you") {
		t.Fatalf("expected Waiting text; texts=%v", tt.Texts())
	}
	lb.WaitingForUser.Set(false)

	lb.MissedUtterance.Set(true)
	tt.Frame()
	if !tt.HasText("Didn’t catch that. Try again?") {
		t.Fatalf("expected Missed text; texts=%v", tt.Texts())
	}
	lb.MissedUtterance.Set(false)

	lb.DoneNotice.Set("Saved to Movies")
	tt.Frame()
	if !tt.HasText("Saved to Movies") {
		t.Fatalf("expected Done text; texts=%v", tt.Texts())
	}
	lb.DoneNotice.Set("")

	lb.NumbersActive.Set(true)
	tt.Frame()
	if !tt.HasText("Say “Click 7”") {
		t.Fatalf("expected Numbers Bar prompt; texts=%v", tt.Texts())
	}
	lb.NumbersActive.Set(false)

	lb.LearningSteps.Set(3)
	tt.Frame()
	if !tt.HasText("Learning, 3 of 8") {
		t.Fatalf("expected Learning workflow counter; texts=%v", tt.Texts())
	}
	lb.LearningSteps.Set(0)

	// Working state width capped <= 400 and height == 42.
	lb.Busy.Set(true)
	lb.ExecTaskStage.Set(strings.Repeat("Reading your spreadsheet ", 4))
	if w, h := lb.DesiredSize(); w > 400 || h != 42 {
		t.Fatalf("Working Bar must be <=400x42, got %dx%d", w, h)
	}
}

func TestOpenskyQuickInput_Typing320_BAR2NoEcho_TypeToTakeover_Reply352_AndRecovery(t *testing.T) {
	qi := NewQuickInputState(LangEN)
	if w, h := qi.DesiredSize(); w != 320 || h != 42 {
		t.Fatalf("Typing Bar must be 320x42 (bar-typing.jpg), got %dx%d", w, h)
	}

	var cancelledMic int
	var dispatched []control.ParsedOpenskyCommand
	var submitted []string
	qi.OnToggleMic = func() {}
	qi.OnCancelMic = func() { cancelledMic++ }
	qi.OnOpenskyCommand = func(cmd control.ParsedOpenskyCommand) (bool, string) {
		dispatched = append(dispatched, cmd)
		return cmd.Op != "number_click" || !cmd.InvalidNumber, ""
	}
	qi.OnSubmit = func(s string) { submitted = append(submitted, s) }

	tt := mygoui.NewTester(func() { RenderQuickInput(qi) }, 352, 520)
	defer tt.Close()
	tt.Frame()

	// Type-to-Takeover: typing first character stops listening immediately and keeps the character.
	qi.Listening.Set(true)
	tt.Frame()
	qi.Draft.Set("s")
	tt.Frame()
	if cancelledMic != 1 || qi.Listening.Get() || qi.Draft.Get() != "s" {
		t.Fatalf("Type-to-Takeover failed: cancelMic=%d listening=%v draft=%q", cancelledMic, qi.Listening.Get(), qi.Draft.Get())
	}

	// BAR-2: Working state must NEVER echo typed secret/literal text.
	qi.LastSubmittedText.Set("my-secret-password-123")
	qi.Draft.Set("")
	qi.WorkingStageText.Set("Reading your budget")
	qi.Busy.Set(true)
	tt.Frame()
	if tt.HasText("my-secret-password-123") {
		t.Fatal("BAR-2 violated: Working Bar echoed user typed text/secret!")
	}
	if !tt.HasText("Reading your budget") {
		t.Fatalf("expected sanitized stage text in Working state; texts=%v", tt.Texts())
	}
	qi.Busy.Set(false)

	// Zero-LLM Opensky built-in command routing: scroll down dispatches locally WITHOUT recording
	// ScrollMem prematurely before async dispatch succeeds (CMD-5); invalid number NEVER leaks to AI.
	qi.Draft.Set("scroll down")
	tt.Frame()
	tt.Key(0, mygoui.KeyEnter)
	tt.Frame()
	if len(dispatched) != 1 || dispatched[0].Op != "scroll" || dispatched[0].InputOrigin != "typing" || len(submitted) != 0 {
		t.Fatalf("expected zero-LLM scroll dispatch with typing origin: dispatched=%+v submitted=%v", dispatched, submitted)
	}
	if qi.ScrollMem != nil {
		t.Fatalf("CMD-5 violated: ScrollMem must not be recorded before dispatch succeeds, got %+v", qi.ScrollMem)
	}
	qi.Draft.Set("click 99")
	tt.Frame()
	tt.Key(0, mygoui.KeyEnter)
	tt.Frame()
	if len(submitted) != 0 {
		t.Fatalf("NUM-4 violated: invalid number 'click 99' leaked to cloud LLM OnSubmit: %v", submitted)
	}

	// Reply sheet: 352px wide, bolded **key answer** spans, <=262px body cap.
	qi.UpdateStreamingReply("You're **$205 over** this month. Nearly all of it is groceries and eating out.")
	tt.Frame()
	if w, h := qi.DesiredSize(); w != 352 || h > 42+262+32 {
		t.Fatalf("Reply Sheet must be 352px wide and <=262px body, got %dx%d", w, h)
	}
	if !tt.HasText("$205 over") {
		t.Fatalf("expected bolded answer span rendered; texts=%v", tt.Texts())
	}
	segs := parseBoldSegments("You're **$205 over** this month.")
	if len(segs) != 3 || !segs[1].bold || segs[1].text != "$205 over" {
		t.Fatalf("unexpected bold segment parse: %+v", segs)
	}

	// Recovery card preserves LastSubmittedText (off-key.jpg).
	qi.Mode.Set(IslandModePrompt)
	qi.ReplyParagraphs.Set(nil)
	qi.LastSubmittedText.Set("Check my budget")
	qi.RecoveryCard.Set(&OSRecoveryCard{
		Kind:           OSRecoveryKeyRejected,
		ProviderName:   "Google",
		Title:          "Google didn’t accept your key",
		Body:           "It may have been deleted or replaced. Paste a new one to carry on.",
		SecondaryLabel: "Not now",
		PrimaryLabel:   "Paste a new key",
	})
	tt.Frame()
	if w, _ := qi.DesiredSize(); w != 352 {
		t.Fatalf("Recovery card width=%d, want 352", w)
	}
	if !tt.HasText("Google didn’t accept your key") || qi.LastSubmittedText.Get() != "Check my budget" {
		t.Fatalf("Recovery card missing title or dropped LastSubmittedText: texts=%v last=%q", tt.Texts(), qi.LastSubmittedText.Get())
	}
}

func TestOpenskySettings_352_EightRows_More9Items_Instructions3000Save_AndNo7Tab(t *testing.T) {
	if QuickSettingsDrawerWidth != 352 {
		t.Fatalf("QuickSettingsDrawerWidth=%d, want 352", QuickSettingsDrawerWidth)
	}
	qs := NewQuickSettingsState(LangEN)
	qs.DisplayCount.Set(2)
	qs.DisplayOptions.Set([]string{"disp-1", "disp-2"})
	qs.AIConfigured.Set(true)
	qs.AISummary.Set("ChatGPT, GPT-6.1 Terra")
	qs.ActiveProviderName.Set("ChatGPT")
	qs.ScreenPermissionOK.Set(true)
	qs.MicPermissionOK.Set(true)
	qs.AppVersionLabel.Set("0.9.9")

	var savedInstr string
	qs.OnCustomInstructionsChange = func(txt string) { savedInstr = txt }

	tt := mygoui.NewTester(func() { RenderQuickSettings(qs) }, QuickSettingsDrawerWidth, 520)
	defer tt.Close()
	tt.Frame()

	// Exact 8 rows on root Settings (settings.jpg).
	for _, want := range []string{"Your AI", "Voice", "Ask before", "Access", "Shortcut", "Show Dive Makeup in", "Open at login", "More", "Version 0.9.9"} {
		if !tt.HasText(want) {
			t.Fatalf("Settings root missing %q; texts=%v", want, tt.Texts())
		}
	}
	if tt.HasText("Save") {
		t.Fatal("root Settings must have ZERO Save button")
	}

	// Ask before 3 radio rows + Never plain-language warning.
	_ = tt.Click("Ask before")
	tt.Frame()
	for _, want := range []string{"Only when it matters", "Suggested", "Every click and keystroke", "Never"} {
		if !tt.HasText(want) {
			t.Fatalf("Ask before missing %q; texts=%v", want, tt.Texts())
		}
	}
	_ = tt.Click("Never")
	tt.Frame()
	if !tt.HasText("A wrong click could send, buy or delete something.") {
		t.Fatalf("Ask before Never missing warning; texts=%v", tt.Texts())
	}
	_ = tt.Click("Back")
	tt.Frame()

	// More page: exact 9 items (multi-display enabled; Linux pause shown on Linux).
	_ = tt.Click("More")
	tt.Frame()
	wants := []string{
		"What you can say",
		"Instructions",
		"Screen to share until you quit",
		"One window only",
		"Slower mouse",
		"Share button names",
		"Updates",
		"Set up again",
	}
	if runtime.GOOS == "linux" {
		wants = append(wants, "Pause when I move the mouse")
	}
	for _, want := range wants {
		if !tt.HasText(want) {
			t.Fatalf("More page missing %q; texts=%v", want, tt.Texts())
		}
	}
	// 2A: NO legacy 7-Tab Control Center entry!
	if tt.HasText("Open Full Control Center") || tt.HasText("打开完整高级控制中心") {
		t.Fatal("2A violated: More page still exposes legacy 7-Tab Control Center button")
	}

	// Instructions: up to 3,000 runes with explicit Save button.
	_ = tt.Click("Instructions")
	tt.Frame()
	longDraft := strings.Repeat("a", MaxCustomInstructionsRunes+120)
	qs.InstructionsDraft.Set(longDraft)
	tt.Frame()
	if err := tt.Click("Save"); err != nil {
		t.Fatalf("click Save on Instructions: %v", err)
	}
	if len([]rune(savedInstr)) != 3000 {
		t.Fatalf("Instructions must clamp and save at 3000 runes, got %d", len([]rune(savedInstr)))
	}

	// 2A static check: app.go must NEVER call settingsWin.Show(), sandboxWin.Show(), or replayWin.Show().
	appSrc, err := os.ReadFile("app.go")
	if err != nil {
		t.Fatalf("read app.go: %v", err)
	}
	src := string(appSrc)
	for _, forbidden := range []string{"settingsWin.Show()", "sandboxWin.Show()", "replayWin.Show()"} {
		if strings.Contains(src, forbidden) {
			t.Fatalf("2A violated: app.go still contains %s", forbidden)
		}
	}
}

func TestOpenskyNumbers48And20s_MarkExpiry7s_AndDynamicTray(t *testing.T) {
	// 1. Numbers constants: MaxNumberBadges=48, NumberBadgeTTL=20s, #1763e6 accent fill, overlap skip.
	if MaxNumberBadges != 48 {
		t.Fatalf("MaxNumberBadges=%d, want 48", MaxNumberBadges)
	}
	if NumberBadgeTTL != 20*time.Second {
		t.Fatalf("NumberBadgeTTL=%v, want 20s", NumberBadgeTTL)
	}
	var elems []observe.UIElement
	for i := 0; i < 60; i++ {
		elems = append(elems, observe.UIElement{
			Role:    "AXButton",
			Name:    "Btn",
			Enabled: true,
			Bounds:  domain.Rect{X: float64(40 + (i%10)*60), Y: float64(40 + (i/10)*60), Width: 40, Height: 30},
		})
	}
	// Overlapping duplicate right next to element 0 must be skipped.
	elems = append(elems, observe.UIElement{
		Role:    "AXButton",
		Name:    "Overlap",
		Enabled: true,
		Bounds:  domain.Rect{X: 48, Y: 44, Width: 40, Height: 30},
	})
	targets, badges := BuildNumberedTargets(elems, domain.Rect{X: 0, Y: 0, Width: 1280, Height: 720}, domain.Point{}, domain.Point{}, domain.Size{Width: 1280, Height: 720}, MaxNumberBadges)
	if len(targets) != 48 || len(badges) != 48 {
		t.Fatalf("expected 48 capped non-overlapping targets/badges, got %d/%d", len(targets), len(badges))
	}
	if badges[0].Color != "#1763e6" {
		t.Fatalf("badge color=%q, want #1763e6", badges[0].Color)
	}

	// 2. Overlay mark auto-expiry (default 7s, tested deterministically at 40ms).
	mgr := NewOverlayManager(1, false)
	defer mgr.Close()
	if mgr.markTTL != 7*time.Second {
		t.Fatalf("OverlayManager default markTTL=%v, want 7s", mgr.markTTL)
	}
	mgr.markTTL = 40 * time.Millisecond
	if _, err := mgr.BindDisplay("d1", domain.Size{Width: 800, Height: 600}, domain.Point{}, 1); err != nil {
		t.Fatalf("BindDisplay: %v", err)
	}
	if err := mgr.Apply("d1", 1, dsl.AnnotationCommand{Op: dsl.AnnotLabel, ID: "lbl-ttl", Points: []domain.Point{{X: 100, Y: 100}}, Text: "Look here", Color: "#1763e6"}); err != nil {
		t.Fatalf("Apply mark: %v", err)
	}
	time.Sleep(110 * time.Millisecond)
	if _, items, _ := mgr.SnapshotDisplay("d1"); len(items) != 0 {
		t.Fatalf("expected mark to auto-expire after markTTL, still have %d items", len(items))
	}
	// Pinned evidence ring (.ring) must NOT expire on the 7s mark timer.
	if err := mgr.SetEvidenceRing("d1", domain.Rect{X: 100, Y: 100, Width: 200, Height: 60}); err != nil {
		t.Fatalf("SetEvidenceRing: %v", err)
	}
	time.Sleep(90 * time.Millisecond)
	if _, items, _ := mgr.SnapshotDisplay("d1"); len(items) != 1 || items[0].ID != "ring:evidence" {
		t.Fatalf("expected pinned ring:evidence to persist until cleared, got %+v", items)
	}
	mgr.ClearEvidenceRing()
	if _, items, _ := mgr.SnapshotDisplay("d1"); len(items) != 0 {
		t.Fatalf("expected ClearEvidenceRing to clear ring, got %+v", items)
	}

	// 3. Dynamic Tray menu (menu-mac, menu-working, menu-mic-off, HOME-1..7).
	idleMenu := BuildTrayMenuWithState(TrayState{
		Lang:           LangEN,
		AIConfigured:   true,
		VoiceAvailable: true,
		ShortcutLabel:  "⌃ Space",
	}, TrayCallbacks{OnTogglePTT: func() {}})
	if idleMenu.ItemByID("start_listening") == nil || idleMenu.ItemByID("busy_stop") != nil || idleMenu.ItemByID("turn_on_mic") != nil {
		t.Fatal("idle Tray must show Start listening without Stop or Turn on microphone")
	}

	workingMenu := BuildTrayMenuWithState(TrayState{
		Lang:           LangEN,
		AIConfigured:   true,
		Busy:           true,
		VoiceAvailable: true,
		ShortcutLabel:  "⌃ Space",
	}, TrayCallbacks{OnTogglePTT: func() {}})
	if workingMenu.ItemByID("busy_stop") == nil || workingMenu.ItemByID("start_listening") != nil {
		t.Fatal("working Tray must hoist Stop and HIDE Start listening")
	}

	micOffMenu := BuildTrayMenuWithState(TrayState{
		Lang:          LangEN,
		AIConfigured:  true,
		MicOff:        true,
		ShortcutLabel: "⌃ Space",
	}, TrayCallbacks{OnTogglePTT: func() {}})
	if micOffMenu.ItemByID("turn_on_mic") == nil || micOffMenu.ItemByID("start_listening") != nil {
		t.Fatal("mic-off Tray must hoist Turn on microphone and HIDE Start listening")
	}

	// Ensure zero disabled action items exist in dynamic Tray.
	for _, it := range idleMenu.Items() {
		if it.Disabled {
			t.Fatalf("dynamic Tray must hide unavailable items instead of disabling %q", it.ID)
		}
	}
	for _, it := range workingMenu.Items() {
		if it.Disabled {
			t.Fatalf("dynamic working Tray must have zero Disabled items, got %q", it.ID)
		}
	}
}

type fakeTakenShortcutRegistrar struct {
	taken      map[string]bool
	registered []string
}

func (f *fakeTakenShortcutRegistrar) Register(accel string, _ func()) error {
	if f.taken[accel] {
		return errors.New("already registered")
	}
	f.registered = append(f.registered, accel)
	return nil
}

func (f *fakeTakenShortcutRegistrar) Unregister(_ string) {}

func TestOpenskyDefaultShortcutAndFallback(t *testing.T) {
	// Fresh config defaults to Ctrl+Space; saved legacy config is honored (HOME-3).
	if got := effectiveOpenskyPTTHotkey(config.UIConfig{}); got != "Ctrl+Space" {
		t.Fatalf("fresh config PTT hotkey = %q, want Ctrl+Space", got)
	}
	if got := effectiveOpenskyPTTHotkey(config.UIConfig{TogglePTTHotkey: "CmdOrCtrl+Shift+Space"}); got != "CmdOrCtrl+Shift+Space" {
		t.Fatalf("saved legacy hotkey must be preserved, got %q", got)
	}

	// Fallback order: Ctrl+Space -> Alt+Space -> Ctrl+Alt+Space when taken.
	reg := &fakeTakenShortcutRegistrar{taken: map[string]bool{"Ctrl+Space": true}}
	gotPTT, _, err := rebindOpenskyPTTHotkeyWithFallback(reg, "", "", "Ctrl+Space", DefaultEmergencyStopHotkey, func() {}, func() {})
	if err != nil || gotPTT != "Alt+Space" {
		t.Fatalf("expected fallback to Alt+Space, got ptt=%q err=%v", gotPTT, err)
	}

	reg2 := &fakeTakenShortcutRegistrar{taken: map[string]bool{"Ctrl+Space": true, "Alt+Space": true}}
	gotPTT2, _, err := rebindOpenskyPTTHotkeyWithFallback(reg2, "", "", "Ctrl+Space", DefaultEmergencyStopHotkey, func() {}, func() {})
	if err != nil || gotPTT2 != "Ctrl+Alt+Space" {
		t.Fatalf("expected fallback to Ctrl+Alt+Space, got ptt=%q err=%v", gotPTT2, err)
	}

	// Explicit custom hotkey must NOT silently fall back to Alt+Space.
	reg3 := &fakeTakenShortcutRegistrar{taken: map[string]bool{"Ctrl+Shift+K": true}}
	if _, _, err := rebindOpenskyPTTHotkeyWithFallback(reg3, "", "", "Ctrl+Shift+K", DefaultEmergencyStopHotkey, func() {}, func() {}); err == nil {
		t.Fatal("expected custom taken hotkey to fail without silent fallback")
	}
}
