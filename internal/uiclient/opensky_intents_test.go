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
}
