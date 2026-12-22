package uiclient

import (
	"context"
	"testing"

	"github.com/web-casa/divemakeup/internal/domain"
)

func TestOpenskyIntentValidationFailClosed(t *testing.T) {
	lc := &LauncherClient{}
	ctx := context.Background()

	if _, err := lc.SendVoiceApprovalIntent(ctx, "maybe", "maybe"); err == nil {
		t.Fatal("expected invalid voice approval decision rejected")
	}
	if _, err := lc.SendWorkflowCommand(ctx, "workflow_save", "demo", []string{"wait"}, nil, "voice"); err == nil {
		t.Fatal("FLOW-5: expected voice workflow_save rejected")
	}
	if _, err := lc.SendWorkflowCommand(ctx, "workflow_delete", "demo", nil, nil, "voice"); err == nil {
		t.Fatal("FLOW-5: expected voice workflow_delete rejected")
	}
	if _, err := lc.SendWorkflowCommand(ctx, "workflow_learn", "demo", nil, nil, "voice"); err == nil {
		t.Fatal("FLOW-5: expected voice workflow_learn rejected")
	}
	if _, err := lc.SendNumberClick(ctx, NumberClickTarget{Number: 0, Bounds: domain.Rect{Width: 10, Height: 10}}, "voice"); err == nil {
		t.Fatal("NUM-4: expected number 0 rejected")
	}
	if _, err := lc.SendNumberClick(ctx, NumberClickTarget{Number: 49, Bounds: domain.Rect{Width: 10, Height: 10}}, "voice"); err == nil {
		t.Fatal("NUM-4: expected number 49 rejected")
	}
	// FLOW-5: empty InputOrigin must fail closed.
	if _, err := lc.SendBuiltInIntent(ctx, BuiltInIntent{InputOrigin: "", Op: "scroll", Arg: "down"}); err == nil {
		t.Fatal("FLOW-5: expected empty InputOrigin rejected")
	}
	if _, err := lc.SendWorkflowCommand(ctx, "workflow_list", "", nil, nil, ""); err == nil {
		t.Fatal("FLOW-5: expected empty InputOrigin on workflow_list rejected")
	}
	// Invalid NumberTarget bounds rejected.
	if _, err := lc.SendNumberClick(ctx, NumberClickTarget{Number: 1, Bounds: domain.Rect{X: 0, Y: 0, Width: -5, Height: 10}}, "typing"); err == nil {
		t.Fatal("expected negative width NumberTarget bounds rejected")
	}
}
