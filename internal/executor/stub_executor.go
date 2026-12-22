//go:build !darwin && !windows && !linux

package executor

import (
	"context"

	"github.com/web-casa/divemakeup/internal/broker"
	"github.com/web-casa/divemakeup/internal/domain"
)

type stubExecutor struct {
	opts Options
}

func newNativeExecutor(opts Options) broker.Executor {
	return &stubExecutor{opts: opts}
}

func (s *stubExecutor) Execute(_ context.Context, act domain.Action) (domain.Outcome, error) {
	if handled, out, err := handleOpenskyAction(context.Background(), act, s.opts); handled {
		return out, err
	}
	return domain.OutcomeRejected, ErrExecutorUnsupported
}

func (s *stubExecutor) ExecuteWithProgress(ctx context.Context, act domain.Action) (domain.Outcome, broker.ExecProgress, error) {
	if handled, out, err := handleOpenskyAction(ctx, act, s.opts); handled {
		return out, broker.ExecProgress{}, err
	}
	return domain.OutcomeRejected, broker.ExecProgress{}, ErrExecutorUnsupported
}

func (s *stubExecutor) ReleaseKey(_ string) error {
	return ErrExecutorUnsupported
}

func (s *stubExecutor) ReleaseButton(_ string) error {
	return ErrExecutorUnsupported
}
