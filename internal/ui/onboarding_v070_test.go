package ui

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode"

	"github.com/egoist/mygo"
	mygoui "github.com/egoist/mygo/ui"

	"github.com/web-casa/divemakeup/internal/buildflags"
	"github.com/web-casa/divemakeup/internal/config"
	"github.com/web-casa/divemakeup/internal/control"
)

func TestOnboardingV070_WindowOptionsAndPlatformDefaults(t *testing.T) {
	langSig := mygoui.NewSignal(LangZH)
	st := NewOnboardingUIState(langSig, control.DefaultOnboardingState(), control.PermissionSnapshot{})
	opts := OnboardingWindowOptions(st)
	if opts.Width != 720 || opts.Height != 596 {
		t.Fatalf("expected Opensky Setup window 720x596, got %dx%d", opts.Width, opts.Height)
	}
	if opts.TitleBarStyle != mygo.TitleBarHiddenInset && opts.TitleBarStyle != mygo.TitleBarHidden {
		t.Fatalf("expected hidden/hidden-inset titlebar style for Setup window, got %v", opts.TitleBarStyle)
	}
	if opts.CornerRadius != int(ActiveRadiusSpec().Window) {
		t.Fatalf("expected Setup CornerRadius=%d, got %d", int(ActiveRadiusSpec().Window), opts.CornerRadius)
	}
	if opts.Vibrancy != mygo.VibrancyNone {
		t.Fatalf("expected Setup Vibrancy=VibrancyNone, got %v", opts.Vibrancy)
	}
	if st.ChooseAICard.Get() != "chatgpt" {
		t.Fatalf("expected default ChooseAICard='chatgpt', got %q", st.ChooseAICard.Get())
	}
	if st.SelectedPlatform.Get() != config.PlatformBailian {
		t.Fatalf("expected ZH default platform %q, got %q", config.PlatformBailian, st.SelectedPlatform.Get())
	}
	if st.OpenAtLogin.Get() {
		t.Fatal("expected OpenAtLogin default false")
	}
	wantDefaultLocal := "embedded"
	if buildflags.DisableExternalRuntimeDownload || buildflags.IsStoreBuild() {
		wantDefaultLocal = "ollama"
	}
	if st.SelectedLocalBackend.Get() != wantDefaultLocal || st.SelectedLocalModel.Get() != "qwen3-vl:4b" {
		t.Fatalf("expected default local %s/qwen3-vl:4b, got %q/%q", wantDefaultLocal, st.SelectedLocalBackend.Get(), st.SelectedLocalModel.Get())
	}

	stTW := NewOnboardingUIState(mygoui.NewSignal(LangZHTW), control.DefaultOnboardingState(), control.PermissionSnapshot{})
	if stTW.SelectedPlatform.Get() != config.PlatformBailian {
		t.Fatalf("expected zh-TW default platform %q, got %q", config.PlatformBailian, stTW.SelectedPlatform.Get())
	}

	for _, lang := range []Language{LangEN, LangJA, LangDE, LangKO, LangES, LangFR} {
		stOther := NewOnboardingUIState(mygoui.NewSignal(lang), control.DefaultOnboardingState(), control.PermissionSnapshot{})
		if stOther.SelectedPlatform.Get() != config.PlatformOpenRouter {
			t.Fatalf("expected %s default multi-platform %q, got %q", lang, config.PlatformOpenRouter, stOther.SelectedPlatform.Get())
		}
	}
}

func TestOnboardingV070_Step1WelcomeAndPreviewCycle(t *testing.T) {
	mygoui.TakeTurn(t)
	langSig := mygoui.NewSignal(LangEN)
	st := NewOnboardingUIState(langSig, control.OnboardingState{Step: control.OnboardingStepWelcome}, control.PermissionSnapshot{})
	startClicks := 0
	st.OnStart = func() {
		startClicks++
		st.Step.Set(control.OnboardingStepMic)
	}

	tt := mygoui.NewTester(func() { RenderOnboarding(st) }, osSetupWidth, osSetupHeight)
	defer tt.Close()
	tt.Frame()

	oc := openskyCopyFor(LangEN, st.effectiveOS())
	if !tt.HasText(oc.Task1) {
		t.Fatalf("expected initial Welcome preview task %q, texts=%v", oc.Task1, tt.Texts())
	}

	// Auto-cycle advances after 3.2s when ReduceMotion is false.
	tt.Advance(3300 * time.Millisecond)
	tt.Frame()
	if !tt.HasText(oc.Task2) {
		t.Fatalf("expected Welcome preview bar to cycle to task 2 %q, texts=%v", oc.Task2, tt.Texts())
	}
	tt.Advance(3300 * time.Millisecond)
	tt.Frame()
	if !tt.HasText(oc.Task3) {
		t.Fatalf("expected Welcome preview bar to cycle to task 3 %q, texts=%v", oc.Task3, tt.Texts())
	}

	// Under ReduceMotion, bar stays calmly on task 1.
	st.ReduceMotion.Set(true)
	tt.Frame()
	if !tt.HasText(oc.Task1) {
		t.Fatalf("expected ReduceMotion to hold preview bar on task 1, texts=%v", tt.Texts())
	}
	tt.Advance(4000 * time.Millisecond)
	tt.Frame()
	if !tt.HasText(oc.Task1) {
		t.Fatalf("expected ReduceMotion to prevent auto-cycling, texts=%v", tt.Texts())
	}

	if err := tt.Click(oc.WelcomeCTA); err != nil {
		t.Fatalf("click %q: %v", oc.WelcomeCTA, err)
	}
	if startClicks != 1 || st.Step.Get() != control.OnboardingStepMic {
		t.Fatalf("expected Welcome CTA to invoke OnStart and advance to Mic, got clicks=%d step=%s", startClicks, st.Step.Get())
	}
}

func TestOnboardingV070_Step4ChooseAI_1Plus3GridDirectEntry(t *testing.T) {
	mygoui.TakeTurn(t)
	langSig := mygoui.NewSignal(LangEN)
	st := NewOnboardingUIState(langSig, control.OnboardingState{Step: control.OnboardingStepProviderSetup}, control.PermissionSnapshot{})
	st.osOverride = "darwin"
	storeOff := false
	st.storeModeForTest = &storeOff

	tt := mygoui.NewTester(func() { RenderOnboarding(st) }, osSetupWidth, osSetupHeight)
	defer tt.Close()
	tt.Frame()

	oc := openskyCopyFor(LangEN, "darwin")
	heroRect, ok1 := tt.Find(oc.HeroTitle)
	localRect, ok2 := tt.Find(oc.LocalCardTitle)
	keyRect, ok3 := tt.Find(oc.KeyCardTitle)
	srvRect, ok4 := tt.Find(oc.ServerCardTitle)
	if !ok1 || !ok2 || !ok3 || !ok4 {
		t.Fatalf("missing 1+3 Choose AI cards: ok=(%v,%v,%v,%v) texts=%v", ok1, ok2, ok3, ok4, tt.Texts())
	}
	if !(heroRect.X < localRect.X && localRect.Y < keyRect.Y && keyRect.Y < srvRect.Y) {
		t.Fatalf("expected 1 left hero card + 3 stacked right cards: hero=%+v local=%+v key=%+v srv=%+v",
			heroRect, localRect, keyRect, srvRect)
	}

	// Clicking each card enters its subview immediately (no separate Continue click needed).
	for _, tc := range []struct {
		label string
		want  string
	}{
		{oc.HeroTitle, "chatgpt"},
		{oc.LocalCardTitle, "local"},
		{oc.KeyCardTitle, "apikey"},
		{oc.ServerCardTitle, "server"},
	} {
		st.ChooseAISubview.Set("")
		tt.Frame()
		if err := tt.Click(tc.label); err != nil {
			t.Fatalf("click card %q: %v", tc.label, err)
		}
		tt.Frame()
		if st.ChooseAISubview.Get() != tc.want {
			t.Fatalf("card %q entered %q, want %q", tc.label, st.ChooseAISubview.Get(), tc.want)
		}
	}

	// Store mode redirects hero card safely to API key subview (never ChatGPT/CLI subprocess).
	storeOn := true
	st.storeModeForTest = &storeOn
	st.ChooseAISubview.Set("")
	tt.Frame()
	if err := tt.Click(oc.HeroTitle); err != nil {
		t.Fatalf("click hero in store mode: %v", err)
	}
	tt.Frame()
	if st.ChooseAISubview.Get() != "apikey" {
		t.Fatalf("store mode must redirect hero card to apikey, got %q", st.ChooseAISubview.Get())
	}
}

func TestOnboardingV070_GaugeOrderAndAll8Locales(t *testing.T) {
	steps := []control.OnboardingStep{
		control.OnboardingStepWelcome,
		control.OnboardingStepMic,
		control.OnboardingStepVoiceTry,
		control.OnboardingStepProviderSetup,
		control.OnboardingStepPermissions,
		control.OnboardingStepShortcut,
		control.OnboardingStepPractice,
		control.OnboardingStepComplete,
	}
	prevAlt := -1.0
	for i, step := range steps {
		if got := onboardingStageIndex(step); got != i {
			t.Fatalf("onboardingStageIndex(%s)=%d, want %d", step, got, i)
		}
		alt := control.StepAltitude(step)
		if alt <= prevAlt {
			t.Fatalf("StepAltitude(%s)=%.2f must strictly increase past %.2f", step, alt, prevAlt)
		}
		prevAlt = alt
	}

	noHanLangs := map[Language]bool{LangEN: true, LangDE: true, LangKO: true, LangES: true, LangFR: true}
	hasHan := func(str string) bool {
		for _, r := range str {
			if unicode.Is(unicode.Han, r) {
				return true
			}
		}
		return false
	}

	for _, lang := range []Language{LangEN, LangZH, LangZHTW, LangJA, LangDE, LangKO, LangES, LangFR} {
		oc := openskyCopyFor(lang, "darwin")
		fields := map[string]string{
			"WelcomeTitle":   oc.WelcomeTitle,
			"WelcomeCTA":     oc.WelcomeCTA,
			"MicTitle":       oc.MicTitle,
			"VoiceTryTitle":  oc.VoiceTryTitle,
			"AITitle":        oc.AITitle,
			"KeyTitle":       oc.KeyTitle,
			"ServerTitle":    oc.ServerTitle,
			"AccessTitle":    oc.AccessTitle,
			"ShortcutTitle":  oc.ShortcutTitle,
			"Practice1Title": oc.Practice1Title,
			"ReadyTitle":     oc.ReadyTitle,
			"ReadyStartBtn":  oc.ReadyStartBtn,
		}
		for k, val := range fields {
			if strings.TrimSpace(val) == "" {
				t.Fatalf("lang=%s field %s is empty", lang, k)
			}
			if noHanLangs[lang] && hasHan(val) {
				t.Fatalf("lang=%s field %s contains Han characters: %q", lang, k, val)
			}
		}
	}
}

func TestOnboardingV070_ResetAndBackendReviewFixesRegressions(t *testing.T) {
	mygoui.TakeTurn(t)
	langSig := mygoui.NewSignal(LangZH)
	st := NewOnboardingUIState(langSig, control.OnboardingState{Step: control.OnboardingStepProviderSetup}, control.PermissionSnapshot{})
	storeOn := true
	st.storeModeForTest = &storeOn
	st.APIKeyDraft.Set("sk-draft")
	st.ServerURLDraft.Set("http://192.168.1.20:11434/v1")
	st.ShortcutPressed.Set(true)
	st.VoiceTryHeard.Set(true)
	st.ChatGPTConnected.Set(true)
	st.LocalDownloadBusy.Set(true)
	st.LocalDownloadPct.Set(66)
	st.PracticeActiveIdx.Set(2)
	st.ResetTransientForOnboarding()
	if st.SelectedLocalBackend.Get() != string(config.LocalRuntimeOllama) ||
		st.ChooseAICard.Get() != "chatgpt" ||
		st.APIKeyDraft.Get() != "" ||
		st.ServerURLDraft.Get() != "" ||
		st.ShortcutPressed.Get() ||
		st.VoiceTryHeard.Get() ||
		st.ChatGPTConnected.Get() ||
		st.LocalDownloadBusy.Get() ||
		st.LocalDownloadPct.Get() != 0 ||
		st.PracticeActiveIdx.Get() != 0 {
		t.Fatal("ResetTransientForOnboarding left stale state behind")
	}

	// Backend applyOnboardingLocalBackend & custom-port loopback regressions preserved.
	cfgPath := filepath.Join(t.TempDir(), "config.json")
	cfgStore, err := config.NewStore(cfgPath)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	cloudCfg := config.DefaultConfig()
	cloudCfg.Provider.Active = config.ProviderOpenAI
	if err := cfgStore.Save(cloudCfg); err != nil {
		t.Fatalf("Save initial cloudCfg: %v", err)
	}
	core := NewSessionCore(SessionCoreOptions{ConfigStore: cfgStore, Secrets: newFakeSecretStore()})
	defer core.Close()
	disp := NewUIDispatcher()
	defer disp.Close()
	onb := NewOnboardingUIState(mygoui.NewSignal(LangEN), control.OnboardingState{Step: control.OnboardingStepProviderSetup}, control.PermissionSnapshot{})
	app := &DesktopApp{Core: core, Onboarding: onb, Dispatcher: disp}
	app.lastLang.Store(LangEN)

	waitForStatus := func(wantSub string) {
		t.Helper()
		deadline := time.Now().Add(3 * time.Second)
		for time.Now().Before(deadline) {
			flushUIDispatcher(disp, WindowRoleOnboarding)
			if strings.Contains(onb.LocalStatusText.Get(), wantSub) {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatalf("timed out waiting for LocalStatusText containing %q, got %q", wantSub, onb.LocalStatusText.Get())
	}

	// Embedded failure must preserve existing cloud config.
	onb.LocalStatusText.Set("")
	app.applyOnboardingLocalBackend("embedded", "", "", "qwen3-vl:4b", nil, nil)
	if buildflags.DisableExternalRuntimeDownload || buildflags.IsStoreBuild() {
		waitForStatus(storeLabel(LangEN, "local_err_store_disabled"))
	} else {
		waitForStatus(v050Label(LangEN, "local_no_launcher"))
	}
	if core.Config().Provider.Active != config.ProviderOpenAI || onb.ProviderReady.Get() {
		t.Fatalf("embedded failure mutated config=%q or ready=%v", core.Config().Provider.Active, onb.ProviderReady.Get())
	}

	// Invalid loopback endpoint rejected.
	onb.LocalStatusText.Set("")
	app.applyOnboardingLocalBackend("ollama", "https://example.com/v1", "", "qwen3-vl:4b", nil, nil)
	waitForStatus(v071Label(LangEN, "local_err_bad_endpoint"))

	// Unreachable loopback endpoint rejected.
	closedSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	closedURL := closedSrv.URL
	closedSrv.Close()
	onb.LocalStatusText.Set("")
	app.applyOnboardingLocalBackend("ollama", closedURL, "", "qwen3-vl:4b", nil, nil)
	waitForStatus(v050Label(LangEN, "local_offline_hint"))

	// Reachable custom-port Ollama persists custom loopback port + /v1.
	ollamaSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/tags" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"models":[{"name":"qwen3-vl:4b"}]}`))
			return
		}
		http.NotFound(w, r)
	}))
	defer ollamaSrv.Close()
	onb.LocalStatusText.Set("")
	app.applyOnboardingLocalBackend("ollama", ollamaSrv.URL, "", "qwen3-vl:4b", nil, nil)
	waitForStatus(v050Label(LangEN, "local_connected"))
	wantOllamaURL := strings.TrimRight(ollamaSrv.URL, "/") + "/v1"
	if got := core.Config().Provider.CustomBaseURL; got != wantOllamaURL {
		t.Fatalf("custom-port ollama CustomBaseURL = %q, want %q", got, wantOllamaURL)
	}

	if norm, err := validateOnboardingLoopbackEndpoint(config.LocalRuntimeLMStudio, "http://127.0.0.1:1235"); err != nil || norm != "http://127.0.0.1:1235/v1" {
		t.Fatalf("LM Studio normalize got (%q, %v)", norm, err)
	}
	onb.SyncLocalEndpointsFromConfig(config.LocalLLMConfig{
		OllamaBaseURL:   "http://127.0.0.1:11439/v1",
		LMStudioBaseURL: "http://127.0.0.1:1239/v1",
	})
	if got := onb.effectiveEndpointForLocalBackend(string(config.LocalRuntimeOllama)); got != "http://127.0.0.1:11439/v1" {
		t.Fatalf("expected hydrated custom Ollama URL, got %q", got)
	}
	if reachable, authReq, models, _ := app.runOnboardingLocalLoopbackProbe(context.Background(), config.LocalRuntimeOllama, wantOllamaURL, nil); !reachable || authReq || len(models) != 1 || models[0] != "qwen3-vl:4b" {
		t.Fatalf("runOnboardingLocalLoopbackProbe unexpected result: reachable=%v authReq=%v models=%v", reachable, authReq, models)
	}
}
