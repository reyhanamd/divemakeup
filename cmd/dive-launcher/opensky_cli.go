package main

import (
	"bufio"
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math/big"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode"

	"github.com/web-casa/divemakeup/internal/control"
	"github.com/web-casa/divemakeup/internal/domain"
	"github.com/web-casa/divemakeup/internal/ipc"
)

const (
	cliExitOK             = 0
	cliExitFailed         = 1
	cliExitUsage          = 2
	cliExitDenied         = 3
	cliExitInterrupted    = 130
	defaultCLITTYTimeout  = 15 * time.Second
)

var (
	errCLIApprovalTimeout = errors.New("cli: approval timed out after 15s (fail-closed)")
	errCLIWindowChanged   = errors.New("cli: active window changed during approval (fail-closed)")
)

// cliEvent encodes one NDJSON line emitted when --json is enabled (CLI-6).
type cliEvent struct {
	Type    string           `json:"type"` // "status" | "action" | "mark" | "done" | "error"
	Text    string           `json:"text,omitempty"`
	Steps   []cliActionStep  `json:"steps,omitempty"`
	Action  string           `json:"action,omitempty"`
	X       float64          `json:"x,omitempty"`
	Y       float64          `json:"y,omitempty"`
	Message string           `json:"message,omitempty"`
	Code    int              `json:"code,omitempty"`
	Meta    map[string]any   `json:"meta,omitempty"`
	_       *cliApprovalView `json:"-"`
}

type cliActionStep struct {
	Op      string   `json:"op"`
	Target  string   `json:"target,omitempty"`
	Keys    []string `json:"keys,omitempty"`
	Amount  int      `json:"amount,omitempty"`
	Literal string   `json:"literal,omitempty"`
}

type cliApprovalView struct {
	Heading string
	Payload string
}

type cliProviderConfig struct {
	Provider string
	Model    string
	BaseURL  string
	APIKey   string
}

type cliDeps struct {
	getenv          func(string) string
	stdin           io.Reader
	stdout          io.Writer
	stderr          io.Writer
	openTTY         func() (io.ReadWriteCloser, error)
	randDigit       func() (string, error)
	ttyTimeout      time.Duration
	observeWindowFn func() (string, error)
	runBuiltIn      func(ctx context.Context, cmd control.ParsedOpenskyCommand, slow bool) error
}

func defaultCLIDeps() cliDeps {
	return cliDeps{
		getenv:     os.Getenv,
		stdin:      os.Stdin,
		stdout:     os.Stdout,
		stderr:     os.Stderr,
		openTTY:    openControllingTTY,
		randDigit:  generateFourDigitCode,
		ttyTimeout: defaultCLITTYTimeout,
		runBuiltIn: defaultRunBuiltIn,
	}
}

type cliRuntimeDescriptor struct {
	ControlSocket string `json:"control_socket"`
	BrokerSocket  string `json:"broker_socket"`
	LauncherPID   int    `json:"launcher_pid"`
	StateDir      string `json:"state_dir"`
}

func defaultCLIDataDir() string {
	if v := strings.TrimSpace(os.Getenv("DIVE_DATA_DIR")); v != "" {
		return v
	}
	cfgDir, err := os.UserConfigDir()
	if err != nil || cfgDir == "" {
		return ""
	}
	return filepath.Join(cfgDir, "DiveMakeup")
}

func cliBuiltInStepJSON(cmd control.ParsedOpenskyCommand, slow bool) ([]byte, error) {
	step := map[string]any{
		"op":      cmd.Op,
		"summary": cmd.Op,
		"slow":    slow,
	}
	switch cmd.Op {
	case "open", "open_app", "open_folder":
		step["kind"] = domain.ActionOpenApp
		step["text"] = cmd.Arg
		step["summary"] = "Open " + cmd.Arg
	case "scroll":
		amt := cmd.Amount
		if amt <= 0 {
			amt = control.DefaultScrollAmount
		}
		dy := float64(amt)
		if cmd.Arg == "up" || cmd.Arg == "top" {
			dy = -dy
		}
		step["kind"] = domain.ActionScroll
		step["delta_y"] = dy
		step["text"] = cmd.Arg
		step["summary"] = "Scroll " + cmd.Arg
	case "press":
		step["kind"] = domain.ActionHotkey
		step["keys"] = cmd.Keys
		step["summary"] = "Press " + strings.Join(cmd.Keys, "+")
	case "type_literal":
		step["kind"] = domain.ActionText
		step["text"] = cmd.LiteralText
		step["summary"] = "Type text"
	case "click":
		step["kind"] = domain.ActionClick
		step["text"] = cmd.Target
	case "double_click":
		step["kind"] = domain.ActionDoubleClick
		step["text"] = cmd.Target
	case "right_click":
		step["kind"] = domain.ActionRightClick
		step["text"] = cmd.Target
	case "label":
		step["kind"] = domain.ActionLabel
		step["text"] = cmd.LiteralText
	case "point_to":
		step["kind"] = domain.ActionLabel
		step["text"] = cmd.Target
	case "screenshot":
		step["kind"] = domain.ActionHotkey
		switch runtime.GOOS {
		case "darwin":
			step["keys"] = []string{"Cmd", "Shift", "3"}
		case "windows":
			step["keys"] = []string{"Win", "Shift", "S"}
		default:
			step["keys"] = []string{"Print"}
		}
		step["summary"] = "Take screenshot"
	default:
		return nil, fmt.Errorf("cli: unsupported built-in op %q", cmd.Op)
	}
	return json.Marshal([]map[string]any{step})
}

func defaultRunBuiltIn(ctx context.Context, cmd control.ParsedOpenskyCommand, slow bool) error {
	// 1. Prefer an authenticated RoleUI control ticket to the running dive-launcher.
	for _, envKey := range []string{"DIVE_CLI_TICKET", "DIVE_LAUNCHER_TICKET"} {
		ticketPath := strings.TrimSpace(os.Getenv(envKey))
		if ticketPath == "" {
			continue
		}
		ticket, secret, err := ipc.ConsumeTicketFile(ticketPath)
		if err != nil {
			return fmt.Errorf("cli: consume %s: %w", envKey, err)
		}
		dialCtx, dialCancel := context.WithTimeout(ctx, 5*time.Second)
		client, err := ipc.Dial(dialCtx, ticket.SocketPath, ticket.PrincipalID, secret)
		clear(secret)
		dialCancel()
		if err != nil {
			return fmt.Errorf("cli: dial dive-launcher control socket: %w", err)
		}
		defer func() { _ = client.Close() }()
		req := ipc.UserIntentRequest{
			Action:        "opensky_builtin",
			InputOrigin:   "typing",
			BuiltInOp:     cmd.Op,
			BuiltInArg:    cmd.Arg,
			BuiltInSteps:  cmd.Keys,
			BuiltInAmount: cmd.Amount,
		}
		if cmd.LiteralText != "" {
			req.BuiltInArg = cmd.LiteralText
		} else if cmd.Target != "" && req.BuiltInArg == "" {
			req.BuiltInArg = cmd.Target
		}
		if slow {
			req.BuiltInVars = map[string]string{"slow": "true"}
		}
		var resp ipc.UserIntentResponse
		return client.Call(ctx, ipc.MsgUserIntent, req, &resp)
	}

	// 2. Or execute via sibling dive-runtime -opensky-builtin using an authenticated RoleRuntime broker ticket.
	if brokerTicket := strings.TrimSpace(os.Getenv("DIVE_BROKER_TICKET")); brokerTicket != "" {
		exe, err := os.Executable()
		if err != nil {
			return fmt.Errorf("cli: resolve executable dir: %w", err)
		}
		rtName := "dive-runtime"
		if runtime.GOOS == "windows" {
			rtName += ".exe"
		}
		rtBin := filepath.Join(filepath.Dir(exe), rtName)
		rawSteps, err := cliBuiltInStepJSON(cmd, slow)
		if err != nil {
			return err
		}
		sub := exec.CommandContext(ctx, rtBin, "-opensky-builtin")
		stdin, err := sub.StdinPipe()
		if err != nil {
			return err
		}
		sub.Stderr = os.Stderr
		if err := sub.Start(); err != nil {
			_ = stdin.Close()
			return fmt.Errorf("cli: start dive-runtime -opensky-builtin: %w", err)
		}
		_, _ = io.WriteString(stdin, brokerTicket+"\n"+string(rawSteps)+"\n")
		_ = stdin.Close()
		if err := sub.Wait(); err != nil {
			return fmt.Errorf("cli: dive-runtime -opensky-builtin failed: %w", err)
		}
		return nil
	}

	// 3. Check default data dir for an active dive-launcher runtime descriptor so we give a clear message.
	if dir := defaultCLIDataDir(); dir != "" {
		if raw, err := os.ReadFile(filepath.Join(dir, "runtime.json")); err == nil {
			var desc cliRuntimeDescriptor
			if json.Unmarshal(raw, &desc) == nil && desc.ControlSocket != "" {
				return fmt.Errorf("cli: active dive-launcher detected at %s (pid %d), but authenticated IPC requires DIVE_CLI_TICKET or DIVE_BROKER_TICKET", desc.ControlSocket, desc.LauncherPID)
			}
		}
	}
	return errors.New("cli: no active dive-broker desktop session found (start dive-launcher or provide DIVE_BROKER_TICKET)")
}

func openControllingTTY() (io.ReadWriteCloser, error) {
	if runtime.GOOS == "windows" {
		return nil, errors.New("cli: /dev/tty approval unavailable on Windows (fail-closed)")
	}
	return os.OpenFile("/dev/tty", os.O_RDWR, 0)
}

func generateFourDigitCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(10000))
	if err != nil {
		return "", fmt.Errorf("cli: CSPRNG unavailable for approval code: %w", err)
	}
	return fmt.Sprintf("%04d", n.Int64()), nil
}

// resolveCLIProviderFromEnv reads API keys STRICTLY from environment variables (CLI-4).
// It NEVER touches GUI config files or the OS keychain.
func resolveCLIProviderFromEnv(providerFlag, modelFlag string, getenv func(string) string) (cliProviderConfig, error) {
	if getenv == nil {
		getenv = os.Getenv
	}
	p := strings.ToLower(strings.TrimSpace(providerFlag))
	m := strings.TrimSpace(modelFlag)

	check := func(name string) (cliProviderConfig, bool, error) {
		switch name {
		case "openrouter":
			key := strings.TrimSpace(getenv("OPENROUTER_API_KEY"))
			if key == "" {
				return cliProviderConfig{}, false, nil
			}
			if m == "" {
				m = "gpt-6.1-terra"
			}
			return cliProviderConfig{Provider: "openrouter", Model: m, BaseURL: "https://openrouter.ai/api/v1", APIKey: key}, true, nil
		case "vercel":
			key := strings.TrimSpace(getenv("AI_GATEWAY_API_KEY"))
			if key == "" {
				return cliProviderConfig{}, false, nil
			}
			if m == "" {
				m = "gpt-6.1-terra"
			}
			return cliProviderConfig{Provider: "vercel", Model: m, BaseURL: "https://ai-gateway.vercel.sh/v1", APIKey: key}, true, nil
		case "custom":
			base := strings.TrimSpace(getenv("OPENSKY_CUSTOM_BASE_URL"))
			if base == "" {
				return cliProviderConfig{}, false, nil
			}
			if m == "" {
				return cliProviderConfig{}, true, errors.New("cli: --provider custom requires --model <id>")
			}
			return cliProviderConfig{
				Provider: "custom",
				Model:    m,
				BaseURL:  base,
				APIKey:   strings.TrimSpace(getenv("OPENSKY_CUSTOM_API_KEY")),
			}, true, nil
		case "ollama":
			port := strings.TrimSpace(getenv("OPENSKY_OLLAMA_PORT"))
			if port == "" {
				port = "11434"
			}
			if m == "" {
				m = "qwen3-vl:2b-instruct"
			}
			return cliProviderConfig{
				Provider: "ollama",
				Model:    m,
				BaseURL:  "http://127.0.0.1:" + port + "/v1",
			}, true, nil
		case "chatgpt":
			key := strings.TrimSpace(getenv("OPENAI_API_KEY"))
			if key == "" {
				return cliProviderConfig{}, false, nil
			}
			if m == "" {
				m = "gpt-6.1-terra"
			}
			return cliProviderConfig{Provider: "chatgpt", Model: m, BaseURL: "https://api.openai.com/v1", APIKey: key}, true, nil
		default:
			return cliProviderConfig{}, true, fmt.Errorf("cli: unsupported provider %q (want openrouter, vercel, custom, ollama, or chatgpt)", name)
		}
	}

	if p != "" {
		cfg, found, err := check(p)
		if err != nil {
			return cliProviderConfig{}, err
		}
		if !found {
			return cliProviderConfig{}, fmt.Errorf("cli: provider %q requires its environment variable (GUI stored keys are never read)", p)
		}
		return cfg, nil
	}

	for _, cand := range []string{"openrouter", "vercel", "custom", "chatgpt", "ollama"} {
		cfg, found, err := check(cand)
		if err != nil {
			return cliProviderConfig{}, err
		}
		if found {
			return cfg, nil
		}
	}
	return cliProviderConfig{}, errors.New("cli: no usable provider configured via environment variables")
}

func escapeCLIText(raw string) string {
	var b strings.Builder
	b.Grow(len(raw))
	for _, r := range raw {
		switch {
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\r':
			b.WriteString(`\r`)
		case r == '\t':
			b.WriteString(`\t`)
		case unicode.IsControl(r) || unicode.Is(unicode.Cf, r) || unicode.Is(unicode.Zl, r) || unicode.Is(unicode.Zp, r) || domain.IsInvisibleTextRune(r):
			if r <= 0xFFFF {
				fmt.Fprintf(&b, `\u%04x`, r)
			} else {
				fmt.Fprintf(&b, `\U%08x`, r)
			}
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// promptTTYApproval enforces CLI-2 and CLI-4: opens /dev/tty directly (never os.Stdin, so `echo yes |`
// fails closed), snapshots the active window before prompting, prints escaped action details,
// generates a fresh cryptographic 4-digit code, enforces a 15-second timeout, and re-verifies the
// active window has not changed before approving.
func promptTTYApproval(deps cliDeps, heading string, steps []cliActionStep) (bool, error) {
	if deps.openTTY == nil {
		return false, errors.New("cli: controlling TTY required for approval (fail-closed)")
	}
	var initialWin string
	if deps.observeWindowFn != nil {
		w, err := deps.observeWindowFn()
		if err != nil {
			return false, fmt.Errorf("cli: observe active window before approval: %w", err)
		}
		initialWin = w
	}
	tty, err := deps.openTTY()
	if err != nil {
		return false, fmt.Errorf("cli: cannot open /dev/tty for approval (piped stdin is forbidden): %w", err)
	}
	var closeOnce sync.Once
	closeTTY := func() { closeOnce.Do(func() { _ = tty.Close() }) }
	defer closeTTY()

	code, err := deps.randDigit()
	if err != nil {
		return false, err
	}
	if len(code) != 4 {
		return false, errors.New("cli: invalid generated approval code length")
	}

	var b strings.Builder
	fmt.Fprintf(&b, "\nApproval required: %s\n", escapeCLIText(heading))
	for i, st := range steps {
		fmt.Fprintf(&b, "  %d. %s", i+1, escapeCLIText(st.Op))
		if st.Target != "" {
			fmt.Fprintf(&b, " %s", escapeCLIText(st.Target))
		}
		if len(st.Keys) > 0 {
			fmt.Fprintf(&b, " [%s]", escapeCLIText(strings.Join(st.Keys, "+")))
		}
		if st.Literal != "" {
			fmt.Fprintf(&b, " %q", escapeCLIText(st.Literal))
		}
		b.WriteByte('\n')
	}
	fmt.Fprintf(&b, "Enter %s to allow (anything else cancels): ", code)
	if _, err := io.WriteString(tty, b.String()); err != nil {
		return false, err
	}

	timeout := deps.ttyTimeout
	if timeout <= 0 {
		timeout = defaultCLITTYTimeout
	}
	type readRes struct {
		line string
		err  error
	}
	resCh := make(chan readRes, 1)
	go func() {
		br := bufio.NewReaderSize(tty, 256)
		line, rErr := br.ReadString('\n')
		resCh <- readRes{line: line, err: rErr}
	}()

	timer := time.NewTimer(timeout)
	defer timer.Stop()
	var got readRes
	select {
	case got = <-resCh:
	case <-timer.C:
		closeTTY()
		return false, errCLIApprovalTimeout
	}
	if got.err != nil && !errors.Is(got.err, io.EOF) {
		return false, got.err
	}
	if deps.observeWindowFn != nil {
		afterWin, err := deps.observeWindowFn()
		if err != nil {
			return false, fmt.Errorf("cli: re-verify active window after approval: %w", err)
		}
		if afterWin != initialWin {
			return false, errCLIWindowChanged
		}
	}
	entered := strings.TrimRight(got.line, "\r\n")
	if len(entered) != len(code) || subtle.ConstantTimeCompare([]byte(entered), []byte(code)) != 1 {
		return false, nil
	}
	return true, nil
}

func cliCommandRejectedInCLI(op string) bool {
	switch op {
	case "workflow_save", "workflow_run", "workflow_list", "workflow_delete",
		"workflow_learn", "workflow_review", "workflow_cancel",
		"show_numbers", "hide_numbers", "number_click",
		"record":
		return true
	default:
		return false
	}
}

func cliCommandNeedsApproval(cmd control.ParsedOpenskyCommand) bool {
	switch cmd.Op {
	case "type_literal", "press", "click", "double_click", "right_click":
		return true
	default:
		return false
	}
}

func runOpenskyCLI(args []string, deps cliDeps) int {
	fs := flag.NewFlagSet("dive-launcher cli", flag.ContinueOnError)
	fs.SetOutput(deps.stderr)
	providerFlag := fs.String("provider", "", "Provider id: openrouter|vercel|custom|ollama|chatgpt (env keys only)")
	modelFlag := fs.String("model", "", "Model id override")
	jsonFlag := fs.Bool("json", false, "Emit NDJSON events on stdout")
	slowFlag := fs.Bool("slow", false, "Use slower visible pointer glide")
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return cliExitOK
		}
		return cliExitUsage
	}

	emit := func(ev cliEvent) {
		if *jsonFlag {
			raw, _ := json.Marshal(ev)
			_, _ = fmt.Fprintf(deps.stdout, "%s\n", raw)
			return
		}
		switch ev.Type {
		case "status", "done":
			if ev.Text != "" {
				_, _ = fmt.Fprintf(deps.stdout, "%s\n", ev.Text)
			}
		case "error":
			_, _ = fmt.Fprintf(deps.stderr, "error: %s\n", ev.Message)
		case "mark":
			_, _ = fmt.Fprintf(deps.stdout, "mark %s (%.0f, %.0f) %s\n", ev.Action, ev.X, ev.Y, ev.Text)
		}
	}

	// Verify provider strictly from environment variables (CLI-4).
	if strings.TrimSpace(*providerFlag) != "" {
		if _, err := resolveCLIProviderFromEnv(*providerFlag, *modelFlag, deps.getenv); err != nil {
			emit(cliEvent{Type: "error", Message: err.Error(), Code: cliExitUsage})
			return cliExitUsage
		}
	}

	var prompts []string
	if fs.NArg() > 0 {
		prompts = append(prompts, strings.Join(fs.Args(), " "))
	} else {
		// CLI-5: preserve trailing spaces (e.g. inside `type hello `) by trimming only line terminators.
		br := bufio.NewReaderSize(deps.stdin, 64*1024)
		for {
			line, err := br.ReadString('\n')
			if line != "" {
				cleaned := strings.TrimRight(line, "\r\n")
				if cleaned != "" {
					prompts = append(prompts, cleaned)
				}
			}
			if errors.Is(err, io.EOF) {
				break
			}
			if err != nil {
				emit(cliEvent{Type: "error", Message: err.Error(), Code: cliExitFailed})
				return cliExitFailed
			}
		}
	}
	if len(prompts) == 0 {
		emit(cliEvent{Type: "error", Message: "cli: no prompt provided", Code: cliExitUsage})
		return cliExitUsage
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	sigCh := make(chan os.Signal, 2)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(sigCh)

	var (
		interruptedMu sync.Mutex
		interrupted   bool
		firstSigAt    time.Time
	)
	go func() {
		for range sigCh {
			interruptedMu.Lock()
			now := time.Now()
			if !firstSigAt.IsZero() && now.Sub(firstSigAt) <= 2*time.Second {
				interruptedMu.Unlock()
				os.Exit(cliExitInterrupted)
			}
			firstSigAt = now
			interrupted = true
			interruptedMu.Unlock()
			cancel()
		}
	}()
	isInterrupted := func() bool {
		interruptedMu.Lock()
		defer interruptedMu.Unlock()
		return interrupted
	}

	var lastScroll *control.ScrollMemory
	for _, prompt := range prompts {
		if ctx.Err() != nil || isInterrupted() {
			emit(cliEvent{Type: "error", Message: "interrupted", Code: cliExitInterrupted})
			return cliExitInterrupted
		}
		lower := strings.ToLower(strings.TrimSpace(prompt))
		if strings.HasPrefix(lower, "open browser http") || strings.HasPrefix(lower, "browser ") || lower == "close browser" {
			emit(cliEvent{Type: "error", Message: "cli: separate browser commands are not supported in CLI mode", Code: cliExitUsage})
			return cliExitUsage
		}

		cmd, matched := control.ParseOpenskyCommand(prompt, "typing", time.Now(), lastScroll)
		if !matched {
			prov, err := resolveCLIProviderFromEnv(*providerFlag, *modelFlag, deps.getenv)
			if err != nil {
				emit(cliEvent{Type: "error", Message: err.Error(), Code: cliExitUsage})
				return cliExitUsage
			}
			emit(cliEvent{Type: "status", Text: fmt.Sprintf("Using provider %s (%s)", prov.Provider, prov.Model)})
			emit(cliEvent{Type: "error", Message: "cli: remote LLM turn execution requires an active dive-broker desktop session", Code: cliExitFailed})
			return cliExitFailed
		}
		if cliCommandRejectedInCLI(cmd.Op) {
			emit(cliEvent{Type: "error", Message: fmt.Sprintf("cli: command %q is not supported in CLI mode", cmd.Op), Code: cliExitUsage})
			return cliExitUsage
		}

		step := cliActionStep{
			Op:      cmd.Op,
			Target:  cmd.Arg,
			Keys:    cmd.Keys,
			Amount:  cmd.Amount,
			Literal: cmd.LiteralText,
		}
		emit(cliEvent{Type: "action", Steps: []cliActionStep{step}})

		if cliCommandNeedsApproval(cmd) {
			approved, err := promptTTYApproval(deps, fmt.Sprintf("Run %s?", cmd.Op), []cliActionStep{step})
			if err != nil {
				code := cliExitFailed
				if errors.Is(err, errCLIApprovalTimeout) || errors.Is(err, errCLIWindowChanged) {
					code = cliExitDenied
				}
				emit(cliEvent{Type: "error", Message: err.Error(), Code: code})
				return code
			}
			if !approved {
				emit(cliEvent{Type: "error", Message: "approval denied", Code: cliExitDenied})
				return cliExitDenied
			}
		}

		if cmd.Op == "label" || cmd.Op == "point_to" {
			emit(cliEvent{Type: "mark", Action: "label", Text: cmd.LiteralText + cmd.Target})
		}
		if deps.runBuiltIn == nil {
			emit(cliEvent{Type: "error", Message: "cli: no active dive-broker runner available (fail-closed)", Code: cliExitFailed})
			return cliExitFailed
		}
		if err := deps.runBuiltIn(ctx, cmd, *slowFlag); err != nil {
			if isInterrupted() {
				return cliExitInterrupted
			}
			emit(cliEvent{Type: "error", Message: err.Error(), Code: cliExitFailed})
			return cliExitFailed
		}
		if cmd.Op == "scroll" && (cmd.Arg == "up" || cmd.Arg == "down") {
			lastScroll = &control.ScrollMemory{Direction: cmd.Arg, At: time.Now()}
		}
		emit(cliEvent{Type: "done", Text: "Done: " + cmd.Op})
	}
	return cliExitOK
}
