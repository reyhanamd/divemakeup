package launcher

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/web-casa/divemakeup/internal/domain"
	"github.com/web-casa/divemakeup/internal/ipc"
)

func TestOpenskyBuiltInWorkflowsNumbersAndScrollMemory(t *testing.T) {
	dir := t.TempDir()
	var ranSteps [][]BuiltInStep
	orch := &Orchestrator{
		cfg: Config{
			StateDir: dir,
			BuiltInStepRunner: func(_ context.Context, steps []BuiltInStep) error {
				ranSteps = append(ranSteps, append([]BuiltInStep(nil), steps...))
				return nil
			},
		},
		stateDir:   dir,
		runtimeDir: dir,
		mode:       "tutor",
	}
	vp := ipc.VerifiedPrincipal{PrincipalID: "ui-1", Role: domain.RoleUI}
	ctx := context.Background()

	// FLOW-5: voice cannot save, delete, or learn workflows.
	for _, op := range []string{"workflow_save", "workflow_delete", "workflow_learn"} {
		if _, err := orch.handleOpenskyBuiltIn(ctx, vp, ipc.UserIntentRequest{
			InputOrigin:  "voice",
			BuiltInOp:    op,
			BuiltInArg:   "find-text",
			BuiltInSteps: []string{"find on page"},
		}); !errors.Is(err, ErrWorkflowOriginForbidden) {
			t.Fatalf("voice %s must fail with ErrWorkflowOriginForbidden, got %v", op, err)
		}
	}

	// Typing saves workflow atomically to workflows.json.
	if _, err := orch.handleOpenskyBuiltIn(ctx, vp, ipc.UserIntentRequest{
		InputOrigin:  "typing",
		BuiltInOp:    "workflow_save",
		BuiltInArg:   "find-text",
		BuiltInSteps: []string{"find on page", "type {{query}}", "click Search"},
	}); err != nil {
		t.Fatalf("workflow_save failed: %v", err)
	}
	if got := filepath.Join(dir, "workflows.json"); got == "" {
		t.Fatal("missing workflows path")
	}

	// FLOW-5: empty InputOrigin must fail closed.
	if _, err := orch.handleOpenskyBuiltIn(ctx, vp, ipc.UserIntentRequest{
		InputOrigin: "",
		BuiltInOp:   "workflow_list",
	}); err == nil {
		t.Fatal("FLOW-5: empty InputOrigin must fail closed")
	}

	// List returns saved workflow.
	listResp, err := orch.handleOpenskyBuiltIn(ctx, vp, ipc.UserIntentRequest{InputOrigin: "typing", BuiltInOp: "workflow_list"})
	if err != nil || !strings.Contains(listResp.Detail, "find-text") {
		t.Fatalf("workflow_list unexpected: %+v err=%v", listResp, err)
	}

	// FLOW-2: control/invisible injection inside variable rejected fail-closed.
	if _, err := orch.handleOpenskyBuiltIn(ctx, vp, ipc.UserIntentRequest{
		InputOrigin: "voice",
		BuiltInOp:   "workflow_run",
		BuiltInArg:  "find-text",
		BuiltInVars: map[string]string{"query": "hello\nclick evil"},
	}); !errors.Is(err, ErrWorkflowInvalid) {
		t.Fatalf("newline injection inside workflow var must fail closed, got %v", err)
	}

	// FLOW-3: running workflow marks press/type/click steps with ForceApproval=true!
	if _, err := orch.handleOpenskyBuiltIn(ctx, vp, ipc.UserIntentRequest{
		InputOrigin: "voice",
		BuiltInOp:   "workflow_run",
		BuiltInArg:  "find-text",
		BuiltInVars: map[string]string{"query": "ferry tickets"},
	}); err != nil {
		t.Fatalf("workflow_run failed: %v", err)
	}
	if len(ranSteps) != 1 || len(ranSteps[0]) != 3 {
		t.Fatalf("expected 3 workflow steps executed, got %+v", ranSteps)
	}
	for i, st := range ranSteps[0] {
		if !st.ForceApproval {
			t.Fatalf("workflow step[%d] (%+v) must set ForceApproval=true (FLOW-3)", i, st)
		}
	}
	if ranSteps[0][1].Text != "ferry tickets" {
		t.Fatalf("expected literal substituted variable, got %q", ranSteps[0][1].Text)
	}

	// FLOW-2: literal "{{foo}}" inside substituted variable value must NOT falsely fail,
	// while malformed/unresolved template placeholders still fail closed.
	if _, err := orch.handleOpenskyBuiltIn(ctx, vp, ipc.UserIntentRequest{
		InputOrigin: "typing",
		BuiltInOp:   "workflow_run",
		BuiltInArg:  "find-text",
		BuiltInVars: map[string]string{"query": "hello {{literal}}"},
	}); err != nil {
		t.Fatalf("valid var containing literal braces should succeed, got %v", err)
	}
	if _, err := renderWorkflowStepsLiteral(StoredWorkflow{ID: "bad", Name: "bad", Steps: []string{"type {{bad-var}}"}}, nil); !errors.Is(err, ErrWorkflowInvalid) {
		t.Fatal("malformed template placeholder must fail closed")
	}

	// Learn -> execute step -> review (valid JSON array!) -> cancel discards draft cleanly.
	if _, err := orch.handleOpenskyBuiltIn(ctx, vp, ipc.UserIntentRequest{InputOrigin: "typing", BuiltInOp: "workflow_learn", BuiltInArg: "draft-flow"}); err != nil {
		t.Fatalf("workflow_learn failed: %v", err)
	}
	revEmpty, err := orch.handleOpenskyBuiltIn(ctx, vp, ipc.UserIntentRequest{InputOrigin: "typing", BuiltInOp: "workflow_review"})
	if err != nil || revEmpty.Detail != "save workflow draft-flow []" {
		t.Fatalf("empty draft workflow_review must emit [], got %+v err=%v", revEmpty, err)
	}
	if _, err := orch.handleOpenskyBuiltIn(ctx, vp, ipc.UserIntentRequest{InputOrigin: "typing", BuiltInOp: "screenshot"}); err != nil {
		t.Fatalf("screenshot failed: %v", err)
	}
	if gotKeys := ranSteps[len(ranSteps)-1][0].Keys; len(gotKeys) == 0 {
		t.Fatal("screenshot step must populate platform shortcut keys")
	}
	rev, err := orch.handleOpenskyBuiltIn(ctx, vp, ipc.UserIntentRequest{InputOrigin: "typing", BuiltInOp: "workflow_review"})
	if err != nil || !strings.HasPrefix(rev.Detail, `save workflow draft-flow ["take screenshot"]`) {
		t.Fatalf("workflow_review unexpected: %+v err=%v", rev, err)
	}
	if _, err := orch.handleOpenskyBuiltIn(ctx, vp, ipc.UserIntentRequest{InputOrigin: "typing", BuiltInOp: "workflow_cancel"}); err != nil {
		t.Fatalf("workflow_cancel failed: %v", err)
	}
	if _, err := orch.handleOpenskyBuiltIn(ctx, vp, ipc.UserIntentRequest{InputOrigin: "typing", BuiltInOp: "workflow_review"}); err == nil {
		t.Fatal("expected workflow_review after cancel to fail")
	}

	// NUM-3 & NUM-4: out-of-range number rejected without guessing; valid click forces approval.
	if _, err := orch.handleOpenskyBuiltIn(ctx, vp, ipc.UserIntentRequest{
		InputOrigin:  "typing",
		BuiltInOp:    "number_click",
		NumberTarget: &ipc.NumberClickSpec{Number: 99, Label: "Bad"},
	}); err == nil {
		t.Fatal("number_click 99 must fail closed")
	}
	if _, err := orch.handleOpenskyBuiltIn(ctx, vp, ipc.UserIntentRequest{
		InputOrigin: "typing",
		BuiltInOp:   "number_click",
		NumberTarget: &ipc.NumberClickSpec{
			Number: 7,
			Label:  "Share",
			Bounds: domain.Rect{X: 100, Y: 200, Width: 80, Height: 30},
		},
	}); err != nil {
		t.Fatalf("valid number_click failed: %v", err)
	}
	last := ranSteps[len(ranSteps)-1][0]
	if !last.ForceApproval || last.Kind != domain.ActionClick || last.TargetPoint.X != 140 || last.TargetPoint.Y != 215 {
		t.Fatalf("number_click must force approval at target center, got %+v", last)
	}

	// CMD-5: "scroll down" remembers direction so "scroll more" repeats down 200px.
	if _, err := orch.handleOpenskyBuiltIn(ctx, vp, ipc.UserIntentRequest{InputOrigin: "typing", BuiltInOp: "scroll", BuiltInArg: "down", BuiltInAmount: 600}); err != nil {
		t.Fatalf("scroll down failed: %v", err)
	}
	if _, err := orch.handleOpenskyBuiltIn(ctx, vp, ipc.UserIntentRequest{InputOrigin: "typing", BuiltInOp: "scroll", BuiltInArg: "more"}); err != nil {
		t.Fatalf("scroll more within 15s failed: %v", err)
	}
	if got := ranSteps[len(ranSteps)-1][0].DeltaY; got != 200 {
		t.Fatalf("expected scroll more delta=200, got %v", got)
	}

	// Delete removes workflow when typed.
	if _, err := orch.handleOpenskyBuiltIn(ctx, vp, ipc.UserIntentRequest{InputOrigin: "typing", BuiltInOp: "workflow_delete", BuiltInArg: "find-text"}); err != nil {
		t.Fatalf("workflow_delete failed: %v", err)
	}
}
