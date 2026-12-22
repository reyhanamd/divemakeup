package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/web-casa/divemakeup/internal/control"
)

type fakeTTY struct {
	in  *bytes.Buffer
	out bytes.Buffer
}

func (f *fakeTTY) Read(p []byte) (int, error)  { return f.in.Read(p) }
func (f *fakeTTY) Write(p []byte) (int, error) { return f.out.Write(p) }
func (f *fakeTTY) Close() error                { return nil }

func TestOpenskyCLIEnvOnlyProviders(t *testing.T) {
	emptyEnv := func(string) string { return "" }
	if _, err := resolveCLIProviderFromEnv("openrouter", "", emptyEnv); err == nil {
		t.Fatal("openrouter without OPENROUTER_API_KEY must fail closed")
	}
	if _, err := resolveCLIProviderFromEnv("vercel", "", emptyEnv); err == nil {
		t.Fatal("vercel without AI_GATEWAY_API_KEY must fail closed")
	}
	if _, err := resolveCLIProviderFromEnv("custom", "", func(k string) string {
		if k == "OPENSKY_CUSTOM_BASE_URL" {
			return "http://127.0.0.1:8080/v1"
		}
		return ""
	}); err == nil {
		t.Fatal("custom without --model must fail closed")
	}
	cfg, err := resolveCLIProviderFromEnv("ollama", "", func(k string) string {
		if k == "OPENSKY_OLLAMA_PORT" {
			return "11435"
		}
		return ""
	})
	if err != nil || cfg.Model != "qwen3-vl:2b-instruct" || !strings.Contains(cfg.BaseURL, ":11435/") {
		t.Fatalf("ollama env resolution failed: %+v err=%v", cfg, err)
	}
}

func TestOpenskyCLITTYApprovalFailClosedAndNDJSON(t *testing.T) {
	// 1. Non-TTY fails closed even when stdin contains "yes\n".
	var out, errBuf bytes.Buffer
	code := runOpenskyCLI([]string{"--json", "type hello "}, cliDeps{
		getenv:    func(string) string { return "" },
		stdin:     strings.NewReader("yes\n"),
		stdout:    &out,
		stderr:    &errBuf,
		openTTY:   func() (io.ReadWriteCloser, error) { return nil, errors.New("no controlling tty") },
		randDigit: func() (string, error) { return "4829", nil },
	})
	if code != cliExitFailed {
		t.Fatalf("non-TTY approval MUST fail closed with exit 1, got %d (out=%s err=%s)", code, out.String(), errBuf.String())
	}
	if !strings.Contains(out.String(), `"type":"error"`) {
		t.Fatalf("expected NDJSON error event, got %s", out.String())
	}

	// 2. Wrong 4-digit code cancels; exact 4-digit code approves and preserves trailing space (CLI-5).
	var gotLit string
	ttyWrong := &fakeTTY{in: bytes.NewBufferString("0000\n")}
	out.Reset()
	code = runOpenskyCLI([]string{"--json"}, cliDeps{
		getenv:    func(string) string { return "" },
		stdin:     strings.NewReader("type hello \n"),
		stdout:    &out,
		stderr:    &errBuf,
		openTTY:   func() (io.ReadWriteCloser, error) { return ttyWrong, nil },
		randDigit: func() (string, error) { return "4829", nil },
		runBuiltIn: func(_ context.Context, cmd control.ParsedOpenskyCommand, _ bool) error {
			gotLit = cmd.LiteralText
			return nil
		},
	})
	if code != cliExitDenied || gotLit != "" {
		t.Fatalf("wrong 4-digit code must deny with exit 3, got code=%d lit=%q", code, gotLit)
	}

	ttyOK := &fakeTTY{in: bytes.NewBufferString("4829\n")}
	out.Reset()
	code = runOpenskyCLI([]string{"--json"}, cliDeps{
		getenv:    func(string) string { return "" },
		stdin:     strings.NewReader("type hello \n"),
		stdout:    &out,
		stderr:    &errBuf,
		openTTY:   func() (io.ReadWriteCloser, error) { return ttyOK, nil },
		randDigit: func() (string, error) { return "4829", nil },
		runBuiltIn: func(_ context.Context, cmd control.ParsedOpenskyCommand, _ bool) error {
			gotLit = cmd.LiteralText
			return nil
		},
	})
	if code != cliExitOK || gotLit != "hello " {
		t.Fatalf("exact 4-digit match must approve & preserve trailing space, got code=%d lit=%q out=%s", code, gotLit, out.String())
	}
	for _, line := range strings.Split(strings.TrimSpace(out.String()), "\n") {
		var ev cliEvent
		if err := json.Unmarshal([]byte(line), &ev); err != nil {
			t.Fatalf("invalid NDJSON line %q: %v", line, err)
		}
	}

	// 3. Unsupported CLI commands (workflow / numbers / browser) rejected with exit 2.
	for _, bad := range []string{"list workflows", "show numbers", "open browser https://example.org/"} {
		out.Reset()
		code = runOpenskyCLI([]string{"--json", bad}, cliDeps{
			getenv: func(string) string { return "" },
			stdin:  strings.NewReader(""),
			stdout: &out,
			stderr: &errBuf,
		})
		if code != cliExitUsage {
			t.Fatalf("CLI must reject %q with exit 2, got %d", bad, code)
		}
	}

	// 4. Nil runBuiltIn MUST fail closed with exit 1 and NEVER emit {"type":"done"}.
	out.Reset()
	code = runOpenskyCLI([]string{"--json", "scroll down"}, cliDeps{
		getenv: func(string) string { return "" },
		stdin:  strings.NewReader(""),
		stdout: &out,
		stderr: &errBuf,
	})
	if code != cliExitFailed || strings.Contains(out.String(), `"type":"done"`) {
		t.Fatalf("nil runBuiltIn must fail closed without done event, got code=%d out=%s", code, out.String())
	}

	// 5. TTY approval timeout (15s policy verified via short injected ttyTimeout) returns cliExitDenied (3).
	pr, pw := io.Pipe()
	defer pw.Close()
	blockTTY := &blockingTTY{r: pr}
	out.Reset()
	code = runOpenskyCLI([]string{"--json", "type secret"}, cliDeps{
		getenv:     func(string) string { return "" },
		stdin:      strings.NewReader(""),
		stdout:     &out,
		stderr:     &errBuf,
		openTTY:    func() (io.ReadWriteCloser, error) { return blockTTY, nil },
		randDigit:  func() (string, error) { return "1234", nil },
		ttyTimeout: 60 * time.Millisecond,
		runBuiltIn: func(context.Context, control.ParsedOpenskyCommand, bool) error {
			t.Fatal("runBuiltIn must not execute on timeout")
			return nil
		},
	})
	if code != cliExitDenied {
		t.Fatalf("TTY timeout must exit %d, got %d (out=%s)", cliExitDenied, code, out.String())
	}

	// 6. Active window change during TTY approval returns cliExitDenied (3).
	winStep := 0
	ttyWin := &fakeTTY{in: bytes.NewBufferString("5678\n")}
	out.Reset()
	code = runOpenskyCLI([]string{"--json", "type secret"}, cliDeps{
		getenv:    func(string) string { return "" },
		stdin:     strings.NewReader(""),
		stdout:    &out,
		stderr:    &errBuf,
		openTTY:   func() (io.ReadWriteCloser, error) { return ttyWin, nil },
		randDigit: func() (string, error) { return "5678", nil },
		observeWindowFn: func() (string, error) {
			winStep++
			if winStep == 1 {
				return "win-notes", nil
			}
			return "win-terminal", nil
		},
		runBuiltIn: func(context.Context, control.ParsedOpenskyCommand, bool) error {
			t.Fatal("runBuiltIn must not execute when active window changed")
			return nil
		},
	})
	if code != cliExitDenied {
		t.Fatalf("window change during approval must exit %d, got %d (out=%s)", cliExitDenied, code, out.String())
	}
}

type blockingTTY struct {
	r *io.PipeReader
}

func (b *blockingTTY) Read(p []byte) (int, error)  { return b.r.Read(p) }
func (b *blockingTTY) Write(p []byte) (int, error) { return len(p), nil }
func (b *blockingTTY) Close() error                { return b.r.Close() }
