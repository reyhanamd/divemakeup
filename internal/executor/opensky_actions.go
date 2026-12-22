package executor

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/web-casa/divemakeup/internal/domain"
)

const (
	MinRecordSeconds = 1
	MaxRecordSeconds = 15
)

func (o Options) slowerMouseEnabled() bool {
	if o.IsSlowerMouse != nil {
		return o.IsSlowerMouse()
	}
	return o.SlowerMouse
}

// interpolatePathForOptions honors SlowerMouse (Spec §7.1 / §6.4): when enabled, forces smooth
// deliberate pacing scaled 2x so the user can clearly follow the pointer glide.
func interpolatePathForOptions(from, to domain.Point, preset domain.SpeedPreset, opts Options) ([]domain.Point, time.Duration) {
	effective := preset
	slower := opts.slowerMouseEnabled()
	if slower {
		effective = domain.SpeedDeliberate
	}
	pts, stepDelay := InterpolatePath(from, to, effective)
	if slower && stepDelay > 0 {
		stepDelay *= 2
	}
	if opts.StepIntervalOverride > 0 {
		stepDelay = opts.StepIntervalOverride
	}
	return pts, stepDelay
}

// DefaultRecordOutputDir resolves the user's Movies (macOS) or Videos (Linux/Windows) directory
// for silent Opensky screen recordings (REC-1..REC-4). Never follows a symlink leaf.
func DefaultRecordOutputDir(goos string) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return "", errors.New("executor: cannot determine user home directory for recording")
	}
	sub := "Videos"
	if goos == "darwin" {
		sub = "Movies"
	}
	dir := filepath.Join(home, sub)
	if fi, stErr := os.Lstat(dir); stErr == nil && fi.Mode()&os.ModeSymlink != 0 {
		return "", fmt.Errorf("executor: refusing symlink recording directory %q", dir)
	}
	return dir, nil
}

// handleOpenskyAction executes pure visual markers, copy_region, and bounded silent record actions
// uniformly across all OS executors. Returns handled=false for standard OS input actions.
func handleOpenskyAction(ctx context.Context, act domain.Action, opts Options) (handled bool, outcome domain.Outcome, err error) {
	switch act.Kind {
	case domain.ActionLabel, domain.ActionBox, domain.ActionLine:
		// Pure visual markers (MARK-1..MARK-4): zero OS input injection, never move or click.
		return true, domain.OutcomeVerified, nil

	case domain.ActionCopyRegion:
		if act.CopyRect == nil || !act.CopyRect.Valid() {
			return true, domain.OutcomeRejected, errors.New("executor: copy_region requires a valid x,y,width,height rect (never defaults to full screen)")
		}
		if opts.CopyRegionFn == nil {
			return true, domain.OutcomeFailed, fmt.Errorf("%w: copy_region capture provider not configured", ErrExecutorUnsupported)
		}
		if err := ctx.Err(); err != nil {
			return true, domain.OutcomeNotStarted, err
		}
		if cErr := opts.CopyRegionFn(ctx, *act.CopyRect); cErr != nil {
			return true, domain.OutcomeFailed, cErr
		}
		return true, domain.OutcomeVerified, nil

	case domain.ActionRecord:
		if act.RecordSeconds < MinRecordSeconds || act.RecordSeconds > MaxRecordSeconds {
			return true, domain.OutcomeRejected, fmt.Errorf("executor: record duration must be %d..%d seconds", MinRecordSeconds, MaxRecordSeconds)
		}
		outDir, dErr := DefaultRecordOutputDir(runtime.GOOS)
		if dErr != nil {
			return true, domain.OutcomeFailed, dErr
		}
		if opts.RecordFn == nil {
			return true, domain.OutcomeFailed, fmt.Errorf("%w: silent screen recorder not configured", ErrExecutorUnsupported)
		}
		recCtx, cancel := context.WithTimeout(ctx, time.Duration(act.RecordSeconds)*time.Second+5*time.Second)
		defer cancel()
		if _, rErr := opts.RecordFn(recCtx, act.RecordSeconds, outDir); rErr != nil {
			return true, domain.OutcomeFailed, rErr
		}
		return true, domain.OutcomeVerified, nil

	default:
		return false, domain.OutcomeNotStarted, nil
	}
}
