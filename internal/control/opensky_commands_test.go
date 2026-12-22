package control

import (
	"slices"
	"testing"
	"time"
)

func TestParseOpenskyCommands(t *testing.T) {
	now := time.Now()
	recentDown := &ScrollMemory{Direction: "down", At: now.Add(-10 * time.Second)}
	staleDown := &ScrollMemory{Direction: "down", At: now.Add(-16 * time.Second)}

	// Literal preservation (CMD-4) & polite prefix stripping (CMD-2).
	cmd, ok := ParseOpenskyCommandForOS("Hey Opensky, can you type Hello, World!  ", "typing", "darwin", now, nil)
	if !ok || cmd.Op != "type_literal" || cmd.LiteralText != "Hello, World!  " {
		t.Fatalf("literal type mismatch: ok=%v cmd=%+v", ok, cmd)
	}
	cmd, ok = ParseOpenskyCommandForOS("please label Look here! ", "typing", "darwin", now, nil)
	if !ok || cmd.Op != "label" || cmd.LiteralText != "Look here! " {
		t.Fatalf("literal label mismatch: ok=%v cmd=%+v", ok, cmd)
	}

	// CMD-8: preserve literal '.' in press primary+.
	cmd, ok = ParseOpenskyCommandForOS("press primary+.", "typing", "darwin", now, nil)
	if !ok || cmd.Op != "press" || !slices.Equal(cmd.Keys, []string{"cmd", "."}) {
		t.Fatalf("darwin press primary+. mismatch: ok=%v cmd=%+v", ok, cmd)
	}
	cmd, ok = ParseOpenskyCommandForOS("press primary+.", "typing", "linux", now, nil)
	if !ok || cmd.Op != "press" || !slices.Equal(cmd.Keys, []string{"ctrl", "."}) {
		t.Fatalf("linux press primary+. mismatch: ok=%v cmd=%+v", ok, cmd)
	}

	// Scroll + CMD-5 15s repeat memory.
	cmd, ok = ParseOpenskyCommandForOS("scroll down", "voice", "darwin", now, nil)
	if !ok || cmd.Op != "scroll" || cmd.Arg != "down" || cmd.Amount != DefaultScrollAmount {
		t.Fatalf("scroll down mismatch: ok=%v cmd=%+v", ok, cmd)
	}
	cmd, ok = ParseOpenskyCommandForOS("scroll up a bit。", "voice", "darwin", now, nil)
	if !ok || cmd.Op != "scroll" || cmd.Arg != "up" || cmd.Amount != SmallScrollAmount {
		t.Fatalf("scroll up a bit mismatch: ok=%v cmd=%+v", ok, cmd)
	}
	cmd, ok = ParseOpenskyCommandForOS("scroll down 400", "typing", "darwin", now, nil)
	if !ok || cmd.Op != "scroll" || cmd.Arg != "down" || cmd.Amount != 400 {
		t.Fatalf("scroll down 400 mismatch: ok=%v cmd=%+v", ok, cmd)
	}
	if _, ok := ParseOpenskyCommandForOS("scroll down 3001", "typing", "darwin", now, nil); ok {
		t.Fatal("scroll > 3000 must be rejected")
	}
	for _, phrase := range []string{"a little more", "a bit more", "再滚动一点", "再滾動一點", "再捲動一點"} {
		cmd, ok = ParseOpenskyCommandForOS(phrase, "voice", "darwin", now, recentDown)
		if !ok || cmd.Op != "scroll" || cmd.Arg != "down" || cmd.Amount != SmallScrollAmount {
			t.Fatalf("repeat scroll %q failed: ok=%v cmd=%+v", phrase, ok, cmd)
		}
		if _, ok := ParseOpenskyCommandForOS(phrase, "voice", "darwin", now, staleDown); ok {
			t.Fatalf("expired repeat scroll %q must not match", phrase)
		}
	}

	// Apps & 5 standard folders.
	cmd, ok = ParseOpenskyCommandForOS("please open up my downloads folder。", "voice", "darwin", now, nil)
	if !ok || cmd.Op != "open" || cmd.Arg != "Downloads" {
		t.Fatalf("open downloads mismatch: ok=%v cmd=%+v", ok, cmd)
	}
	cmd, ok = ParseOpenskyCommandForOS("open vs code app", "typing", "windows", now, nil)
	if !ok || cmd.Op != "open" || cmd.Arg != "Visual Studio Code" {
		t.Fatalf("open vs code mismatch: ok=%v cmd=%+v", ok, cmd)
	}

	// Browser, editing, marks, capture.
	cmd, ok = ParseOpenskyCommandForOS("switch to tab 3", "typing", "darwin", now, nil)
	if !ok || cmd.Op != "press" || !slices.Equal(cmd.Keys, []string{"cmd", "3"}) {
		t.Fatalf("switch to tab 3 mismatch: ok=%v cmd=%+v", ok, cmd)
	}
	cmd, ok = ParseOpenskyCommandForOS("select to the end of the line", "typing", "linux", now, nil)
	if !ok || cmd.Op != "press" || !slices.Equal(cmd.Keys, []string{"shift", "End"}) {
		t.Fatalf("select end of line mismatch: ok=%v cmd=%+v", ok, cmd)
	}
	cmd, ok = ParseOpenskyCommandForOS("record 10", "typing", "darwin", now, nil)
	if !ok || cmd.Op != "record" || cmd.Amount != 10 {
		t.Fatalf("record 10 mismatch: ok=%v cmd=%+v", ok, cmd)
	}
	if _, ok := ParseOpenskyCommandForOS("record 20", "typing", "darwin", now, nil); ok {
		t.Fatal("record > 15 must be rejected")
	}
	cmd, ok = ParseOpenskyCommandForOS("point to the Search button", "voice", "darwin", now, nil)
	if !ok || cmd.Op != "point_to" || cmd.Target != "Search button" {
		t.Fatalf("point to mismatch: ok=%v cmd=%+v", ok, cmd)
	}
	cmd, ok = ParseOpenskyCommandForOS("指出静音按钮", "voice", "darwin", now, nil)
	if !ok || cmd.Op != "point_to" || cmd.Target != "静音按钮" {
		t.Fatalf("zh point to mismatch: ok=%v cmd=%+v", ok, cmd)
	}

	// Numbers (NUM-1..NUM-5).
	for _, tc := range []struct {
		raw     string
		wantNum int
		wantBad bool
	}{
		{"click 7", 7, false},
		{"click number twenty-three", 23, false},
		{"click number forty-eight", 48, false},
		{"点击编号 12", 12, false},
		{"點擊編號四十八", 48, false},
		{"click 49", 49, true},
		{"点击编号 0", 0, true},
	} {
		cmd, ok = ParseOpenskyCommandForOS(tc.raw, "voice", "darwin", now, nil)
		if !ok || cmd.Op != "number_click" || cmd.Number != tc.wantNum || cmd.InvalidNumber != tc.wantBad {
			t.Fatalf("number %q mismatch: ok=%v cmd=%+v", tc.raw, ok, cmd)
		}
	}

	// Single-window lock & self-check.
	if cmd, ok = ParseOpenskyCommandForOS("use this window", "typing", "darwin", now, nil); !ok || cmd.Op != "use_this_window" {
		t.Fatalf("use this window mismatch: ok=%v cmd=%+v", ok, cmd)
	}
	if cmd, ok = ParseOpenskyCommandForOS("检查我的电脑", "voice", "darwin", now, nil); !ok || cmd.Op != "check_computer" {
		t.Fatalf("check computer mismatch: ok=%v cmd=%+v", ok, cmd)
	}

	// Workflows + FLOW-5 typing enforcement + predicate parsing.
	saveCmd := `save workflow find-text ["expect selected Page 1","click Next","wait for selected Page 2","type {{query}}","expect named Selected photos"]`
	cmd, ok = ParseOpenskyCommandForOS(saveCmd, "typing", "darwin", now, nil)
	if !ok || cmd.Op != "workflow_save" || cmd.RejectedVoice || cmd.WorkflowName != "find-text" || len(cmd.WorkflowSteps) != 5 {
		t.Fatalf("workflow save failed: ok=%v cmd=%+v", ok, cmd)
	}
	if cmd.WorkflowSpecs[0].Kind != "expect" || cmd.WorkflowSpecs[0].State != "selected" || cmd.WorkflowSpecs[0].Target != "Page 1" {
		t.Fatalf("predicate parse mismatch: %+v", cmd.WorkflowSpecs[0])
	}
	if cmd.WorkflowSpecs[4].Kind != "expect" || !cmd.WorkflowSpecs[4].ExactNamed || cmd.WorkflowSpecs[4].Target != "Selected photos" {
		t.Fatalf("exact named predicate mismatch: %+v", cmd.WorkflowSpecs[4])
	}
	cmd, ok = ParseOpenskyCommandForOS(saveCmd, "voice", "darwin", now, nil)
	if !ok || !cmd.RejectedVoice || !cmd.RequiresTyping {
		t.Fatalf("voice workflow save must be flagged RejectedVoice: ok=%v cmd=%+v", ok, cmd)
	}
	cmd, ok = ParseOpenskyCommandForOS("delete workflow find-text", "voice", "darwin", now, nil)
	if !ok || !cmd.RejectedVoice || !cmd.RequiresTyping {
		t.Fatalf("voice workflow delete must be flagged RejectedVoice: ok=%v cmd=%+v", ok, cmd)
	}
	cmd, ok = ParseOpenskyCommandForOS("learn workflow quick-note", "voice", "darwin", now, nil)
	if !ok || !cmd.RejectedVoice || !cmd.RequiresTyping {
		t.Fatalf("voice workflow learn must be flagged RejectedVoice: ok=%v cmd=%+v", ok, cmd)
	}
	cmd, ok = ParseOpenskyCommandForOS("run workflow find-text with ferry tickets", "voice", "darwin", now, nil)
	if !ok || cmd.Op != "workflow_run" || cmd.WorkflowName != "find-text" || cmd.WorkflowVars["value"] != "ferry tickets" {
		t.Fatalf("workflow run with value mismatch: ok=%v cmd=%+v", ok, cmd)
	}
	cmd, ok = ParseOpenskyCommandForOS(`run workflow select-view {"section":"Reports"}`, "typing", "darwin", now, nil)
	if !ok || cmd.Op != "workflow_run" || cmd.WorkflowVars["section"] != "Reports" {
		t.Fatalf("workflow run json mismatch: ok=%v cmd=%+v", ok, cmd)
	}
	if _, ok := ParseOpenskyCommandForOS(`save workflow 1bad ["wait"]`, "typing", "darwin", now, nil); ok {
		t.Fatal("invalid workflow name starting with digit must be rejected")
	}

	// Voice approval words.
	for _, allowWord := range []string{"allow", "Allow", "允许"} {
		cmd, ok = ParseOpenskyCommandForOS(allowWord, "voice", "darwin", now, nil)
		if !ok || cmd.Op != "voice_approval" || cmd.ApprovalDecision != "allow" {
			t.Fatalf("allow word %q mismatch: ok=%v cmd=%+v", allowWord, ok, cmd)
		}
	}
	for _, denyWord := range []string{"no", "cancel", "stop", "don't send", "don't pay", "keep it", "取消"} {
		cmd, ok = ParseOpenskyCommandForOS(denyWord, "voice", "darwin", now, nil)
		if !ok || cmd.Op != "voice_approval" || cmd.ApprovalDecision != "deny" || cmd.InputOrigin != "voice" {
			t.Fatalf("deny word %q mismatch: ok=%v cmd=%+v", denyWord, ok, cmd)
		}
		if typedCmd, typedOK := ParseOpenskyCommandForOS(denyWord, "typing", "darwin", now, nil); typedOK && typedCmd.Op == "voice_approval" {
			t.Fatalf("typing %q must NEVER produce voice_approval: %+v", denyWord, typedCmd)
		}
	}
	for _, allowWord := range []string{"allow", "Allow", "允许"} {
		if typedCmd, typedOK := ParseOpenskyCommandForOS(allowWord, "typing", "darwin", now, nil); typedOK && typedCmd.Op == "voice_approval" {
			t.Fatalf("typing %q must NEVER produce voice_approval: %+v", allowWord, typedCmd)
		}
	}
	if cmd, ok = ParseOpenskyCommandForOS("scroll down", "typing", "darwin", now, nil); !ok || cmd.InputOrigin != "typing" {
		t.Fatalf("expected InputOrigin=typing, got %+v ok=%v", cmd, ok)
	}
}
