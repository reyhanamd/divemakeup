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
	"os/signal"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode"

	"github.com/web-casa/divemakeup/internal/control"
	"github.com/web-casa/divemakeup/internal/domain"
)

const (
	cliExitOK          = 0
	cliExitFailed      = 1
	cliExitUsage       = 2
	cliExitInterrupted = 130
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
	getenv     func(string) string
	stdin      io.Reader
	stdout     io.Writer
	stderr     io.Writer
	openTTY    func() (io.ReadWriteCloser, error)
	randDigit  func() (string, error)
	runBuiltIn func(ctx context.Context, cmd control.ParsedOpenskyCommand, slow bool) error
}

func defaultCLIDeps() cliDeps {
	return cliDeps{
		getenv:    os.Getenv,
		stdin:     os.Stdin,
		stdout:    os.Stdout,
		stderr:    os.Stderr,
		openTTY:   openControllingTTY,
		randDigit: generateFourDigitCode,
	}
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

// promptTTYApproval enforces CLI-2: opens /dev/tty directly (never os.Stdin, so `echo yes |` fails closed),
// prints escaped action details, generates a fresh cryptographic 4-digit code, and requires exact match.
func promptTTYApproval(deps cliDeps, heading string, steps []cliActionStep) (bool, error) {
	if deps.openTTY == nil {
		return false, errors.New("cli: controlling TTY required for approval (fail-closed)")
	}
	tty, err := deps.openTTY()
	if err != nil {
		return false, fmt.Errorf("cli: cannot open /dev/tty for approval (piped stdin is forbidden): %w", err)
	}
	defer tty.Close()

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

	br := bufio.NewReaderSize(tty, 256)
	line, err := br.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return false, err
	}
	entered := strings.TrimRight(line, "\r\n")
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
				emit(cliEvent{Type: "error", Message: err.Error(), Code: cliExitFailed})
				return cliExitFailed
			}
			if !approved {
				emit(cliEvent{Type: "error", Message: "approval denied", Code: cliExitFailed})
				return cliExitFailed
			}
		}

		if cmd.Op == "label" || cmd.Op == "point_to" {
			emit(cliEvent{Type: "mark", Action: "label", Text: cmd.LiteralText + cmd.Target})
		}
		if deps.runBuiltIn != nil {
			if err := deps.runBuiltIn(ctx, cmd, *slowFlag); err != nil {
				if isInterrupted() {
					return cliExitInterrupted
				}
				emit(cliEvent{Type: "error", Message: err.Error(), Code: cliExitFailed})
				return cliExitFailed
			}
		}
		if cmd.Op == "scroll" && (cmd.Arg == "up" || cmd.Arg == "down") {
			lastScroll = &control.ScrollMemory{Direction: cmd.Arg, At: time.Now()}
		}
		emit(cliEvent{Type: "done", Text: "Done: " + cmd.Op})
	}
	return cliExitOK
}
