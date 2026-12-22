package launcher

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
	"unicode"

	"github.com/web-casa/divemakeup/internal/buildflags"
	"github.com/web-casa/divemakeup/internal/config"
	"github.com/web-casa/divemakeup/internal/control"
	"github.com/web-casa/divemakeup/internal/domain"
	"github.com/web-casa/divemakeup/internal/ipc"
)

const (
	maxStoredWorkflows   = 64
	maxWorkflowFileBytes = 1 << 20 // 1 MiB ceiling on workflows.json
	workflowLearnTTL     = 5 * time.Minute
)

var (
	ErrWorkflowOriginForbidden = errors.New("launcher: workflows can only be saved, deleted, or learned by typing (voice forbidden)")
	ErrWorkflowInvalid         = errors.New("launcher: invalid workflow definition")
	ErrWorkflowNotFound        = errors.New("launcher: workflow not found")
	launcherWorkflowVarRe      = regexp.MustCompile(`\{\{([A-Za-z0-9_]{1,32})\}\}`)
)

// StoredWorkflow mirrors the plain-text workflows.json schema without importing internal/store (Gate 2e).
type StoredWorkflow struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	Variables   []string `json:"variables,omitempty"`
	Steps       []string `json:"steps"`
}

// BuiltInStep is a normalized zero-LLM action step dispatched over authenticated RoleRuntime IPC.
type BuiltInStep struct {
	Op            string            `json:"op"`
	Kind          domain.ActionKind `json:"kind"`
	Text          string            `json:"text,omitempty"`
	Keys          []string          `json:"keys,omitempty"`
	TargetPoint   domain.Point      `json:"target_point,omitempty"`
	DeltaY        float64           `json:"delta_y,omitempty"`
	RecordSeconds int               `json:"record_seconds,omitempty"`
	Summary       string            `json:"summary,omitempty"`
	Effect        string            `json:"effect,omitempty"`
	ForceApproval bool              `json:"force_approval,omitempty"`
	State         string            `json:"state,omitempty"`
	WaitMs        int               `json:"wait_ms,omitempty"`
}

type workflowLearnDraft struct {
	Name      string
	Steps     []string
	StartedAt time.Time
	UpdatedAt time.Time
}

func (o *Orchestrator) workflowsFilePath() string {
	dir := strings.TrimSpace(o.stateDir)
	if dir == "" {
		dir = o.runtimeDir
	}
	return filepath.Join(dir, "workflows.json")
}

func rejectWorkflowSymlink(path string) error {
	if fi, err := os.Lstat(path); err == nil && fi.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("%w: refusing symlink workflows path", ErrWorkflowInvalid)
	}
	dir := filepath.Dir(path)
	if dfi, err := os.Lstat(dir); err == nil && dfi.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("%w: refusing symlink workflows directory", ErrWorkflowInvalid)
	}
	return nil
}

func hasForbiddenWorkflowRune(s string) bool {
	for _, r := range s {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) || r == '\u0085' || r == '\u2028' || r == '\u2029' || domain.IsInvisibleTextRune(r) {
			return true
		}
	}
	return false
}

func validateStoredWorkflow(wf StoredWorkflow) error {
	if !control.IsValidWorkflowName(wf.Name) {
		return fmt.Errorf("%w: invalid workflow name %q", ErrWorkflowInvalid, wf.Name)
	}
	if strings.TrimSpace(wf.ID) == "" || len(wf.ID) > 64 {
		return fmt.Errorf("%w: invalid workflow id", ErrWorkflowInvalid)
	}
	if len(wf.Steps) < 1 || len(wf.Steps) > control.MaxWorkflowSteps {
		return fmt.Errorf("%w: workflow steps must be 1..%d", ErrWorkflowInvalid, control.MaxWorkflowSteps)
	}
	for i, s := range wf.Steps {
		if _, err := control.ParseWorkflowStep(s); err != nil {
			return fmt.Errorf("%w: step[%d]: %v", ErrWorkflowInvalid, i, err)
		}
	}
	return nil
}

func platformScreenshotKeys(goos string) []string {
	switch goos {
	case "darwin":
		return []string{"Cmd", "Shift", "3"}
	case "windows":
		return []string{"Win", "Shift", "S"}
	default:
		return []string{"Print"}
	}
}

func hasUnresolvedTemplateBraces(tmpl string) bool {
	spans := launcherWorkflowVarRe.FindAllStringIndex(tmpl, -1)
	if len(spans) == 0 {
		return strings.Contains(tmpl, "{{") || strings.Contains(tmpl, "}}")
	}
	pos := 0
	for _, sp := range spans {
		seg := tmpl[pos:sp[0]]
		if strings.Contains(seg, "{{") || strings.Contains(seg, "}}") {
			return true
		}
		pos = sp[1]
	}
	tail := tmpl[pos:]
	return strings.Contains(tail, "{{") || strings.Contains(tail, "}}")
}

func renderWorkflowStepsLiteral(wf StoredWorkflow, vars map[string]string) ([]string, error) {
	if err := validateStoredWorkflow(wf); err != nil {
		return nil, err
	}
	out := make([]string, len(wf.Steps))
	for i, step := range wf.Steps {
		if hasUnresolvedTemplateBraces(step) {
			return nil, fmt.Errorf("%w: unresolved placeholder in step[%d]", ErrWorkflowInvalid, i)
		}
		var renderErr error
		rendered := launcherWorkflowVarRe.ReplaceAllStringFunc(step, func(match string) string {
			sub := launcherWorkflowVarRe.FindStringSubmatch(match)
			if len(sub) != 2 {
				return match
			}
			val, ok := vars[sub[1]]
			if !ok || strings.TrimSpace(val) == "" {
				// Support single positional `with <value>` binding when variable key isn't named "value".
				if fallback, okV := vars["value"]; okV && strings.TrimSpace(fallback) != "" && len(vars) == 1 {
					val = fallback
				} else {
					renderErr = fmt.Errorf("%w: missing required variable %q", ErrWorkflowInvalid, sub[1])
					return ""
				}
			}
			if hasForbiddenWorkflowRune(val) {
				renderErr = fmt.Errorf("%w: variable %q contains forbidden control/invisible characters", ErrWorkflowInvalid, sub[1])
				return ""
			}
			return val
		})
		if renderErr != nil {
			return nil, renderErr
		}
		out[i] = rendered
	}
	return out, nil
}

func loadStoredWorkflows(path string) ([]StoredWorkflow, error) {
	if err := rejectWorkflowSymlink(path); err != nil {
		return nil, err
	}
	f, err := os.Open(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, maxWorkflowFileBytes+1))
	if err != nil {
		return nil, err
	}
	if len(raw) > maxWorkflowFileBytes {
		return nil, fmt.Errorf("%w: workflows.json exceeds 1 MiB ceiling", ErrWorkflowInvalid)
	}
	var list []StoredWorkflow
	if err := json.Unmarshal(raw, &list); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrWorkflowInvalid, err)
	}
	if len(list) > maxStoredWorkflows {
		return nil, fmt.Errorf("%w: too many workflows (%d > %d)", ErrWorkflowInvalid, len(list), maxStoredWorkflows)
	}
	seen := make(map[string]struct{}, len(list))
	for _, wf := range list {
		if err := validateStoredWorkflow(wf); err != nil {
			return nil, err
		}
		if _, dup := seen[wf.Name]; dup {
			return nil, fmt.Errorf("%w: duplicate workflow %q", ErrWorkflowInvalid, wf.Name)
		}
		seen[wf.Name] = struct{}{}
	}
	return list, nil
}

func saveStoredWorkflowsAtomic(path, inputOrigin string, list []StoredWorkflow) error {
	// FLOW-5: saving/mutating workflows strictly requires typing origin (OriginUser).
	if !strings.EqualFold(strings.TrimSpace(inputOrigin), "typing") {
		return ErrWorkflowOriginForbidden
	}
	if len(list) > maxStoredWorkflows {
		return fmt.Errorf("%w: too many workflows (%d > %d)", ErrWorkflowInvalid, len(list), maxStoredWorkflows)
	}
	seen := make(map[string]struct{}, len(list))
	for _, wf := range list {
		if err := validateStoredWorkflow(wf); err != nil {
			return err
		}
		if _, dup := seen[wf.Name]; dup {
			return fmt.Errorf("%w: duplicate workflow %q", ErrWorkflowInvalid, wf.Name)
		}
		seen[wf.Name] = struct{}{}
	}
	if err := rejectWorkflowSymlink(path); err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	if err := rejectWorkflowSymlink(path); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".workflows-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := func() { _ = os.Remove(tmpName) }
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		cleanup()
		return err
	}
	if _, err := tmp.Write(raw); err != nil {
		_ = tmp.Close()
		cleanup()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		cleanup()
		return err
	}
	if err := tmp.Close(); err != nil {
		cleanup()
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		cleanup()
		return err
	}
	if df, err := os.Open(dir); err == nil {
		_ = df.Sync()
		_ = df.Close()
	}
	return nil
}

func extractWorkflowVars(steps []string) []string {
	var vars []string
	seen := make(map[string]bool)
	for _, st := range steps {
		for _, m := range launcherWorkflowVarRe.FindAllStringSubmatch(st, -1) {
			if len(m) == 2 && !seen[m[1]] {
				seen[m[1]] = true
				vars = append(vars, m[1])
			}
		}
	}
	return vars
}

func buildWorkflowExecutionSteps(rendered []string) ([]BuiltInStep, error) {
	out := make([]BuiltInStep, 0, len(rendered))
	for _, raw := range rendered {
		spec, err := control.ParseWorkflowStep(raw)
		if err != nil {
			return nil, err
		}
		switch spec.Kind {
		case "wait":
			out = append(out, BuiltInStep{Op: "wait", WaitMs: 400})
		case "wait_for":
			out = append(out, BuiltInStep{Op: "wait_for", Text: spec.Target, State: spec.State, WaitMs: 4000})
		case "expect":
			out = append(out, BuiltInStep{Op: "expect", Text: spec.Target, State: spec.State})
		case "click":
			// FLOW-3: every click step inside a workflow ALWAYS requires approval even in Never!
			out = append(out, BuiltInStep{
				Op:            "click_target",
				Kind:          domain.ActionClick,
				Text:          spec.Target,
				Summary:       fmt.Sprintf("Click %q", spec.Target),
				ForceApproval: true,
			})
		case "type":
			// FLOW-3: every type step inside a workflow ALWAYS requires approval even in Never!
			out = append(out, BuiltInStep{
				Op:            "type_literal",
				Kind:          domain.ActionText,
				Text:          spec.LiteralText,
				Summary:       "Type workflow text",
				ForceApproval: true,
			})
		case "builtin":
			parsed, ok := control.ParseOpenskyCommand(spec.Target, "typing", time.Now(), nil)
			if !ok {
				return nil, fmt.Errorf("%w: unrecognized workflow builtin step %q", ErrWorkflowInvalid, spec.Target)
			}
			step, err := builtInStepFromParsed(parsed)
			if err != nil {
				return nil, err
			}
			// FLOW-3: click/type/press steps inside workflows ALWAYS force approval even in Never!
			if step.Kind == domain.ActionClick || step.Kind == domain.ActionDoubleClick ||
				step.Kind == domain.ActionRightClick || step.Kind == domain.ActionText ||
				step.Kind == domain.ActionPress || step.Kind == domain.ActionHotkey {
				step.ForceApproval = true
			}
			out = append(out, step)
		default:
			return nil, fmt.Errorf("%w: unsupported workflow step kind %q", ErrWorkflowInvalid, spec.Kind)
		}
	}
	return out, nil
}

func builtInStepFromParsed(cmd control.ParsedOpenskyCommand) (BuiltInStep, error) {
	switch cmd.Op {
	case "open_app":
		return BuiltInStep{Op: "open_app", Kind: domain.ActionOpenApp, Text: cmd.Arg, Summary: fmt.Sprintf("Open %s", cmd.Arg)}, nil
	case "open_folder":
		return BuiltInStep{Op: "open_folder", Kind: domain.ActionOpenApp, Text: cmd.Arg, Summary: fmt.Sprintf("Open %s folder", cmd.Arg)}, nil
	case "scroll":
		dy := float64(cmd.Amount)
		if dy == 0 {
			dy = float64(control.DefaultScrollAmount)
		}
		if cmd.Arg == "up" || cmd.Arg == "top" {
			dy = -dy
		}
		return BuiltInStep{Op: "scroll", Kind: domain.ActionScroll, DeltaY: dy, Text: cmd.Arg, Summary: fmt.Sprintf("Scroll %s", cmd.Arg)}, nil
	case "press":
		return BuiltInStep{Op: "press", Kind: domain.ActionHotkey, Keys: append([]string(nil), cmd.Keys...), Summary: fmt.Sprintf("Press %s", strings.Join(cmd.Keys, "+"))}, nil
	case "type_literal":
		return BuiltInStep{Op: "type_literal", Kind: domain.ActionText, Text: cmd.LiteralText, Summary: "Type text"}, nil
	case "click":
		return BuiltInStep{Op: "click", Kind: domain.ActionClick, Summary: "Click"}, nil
	case "double_click":
		return BuiltInStep{Op: "double_click", Kind: domain.ActionDoubleClick, Summary: "Double-click"}, nil
	case "right_click":
		return BuiltInStep{Op: "right_click", Kind: domain.ActionRightClick, Summary: "Right-click"}, nil
	case "label":
		return BuiltInStep{Op: "label", Kind: domain.ActionLabel, Text: cmd.LiteralText, Summary: cmd.LiteralText}, nil
	case "point_to":
		return BuiltInStep{Op: "point_to", Kind: domain.ActionLabel, Text: cmd.Target, Summary: cmd.Target}, nil
	case "record":
		return BuiltInStep{
			Op:            "record",
			Kind:          domain.ActionRecord,
			RecordSeconds: cmd.Amount,
			Effect:        string(domain.EffectRecord),
			Summary:       fmt.Sprintf("Record screen for %ds", cmd.Amount),
		}, nil
	case "screenshot":
		keys := platformScreenshotKeys(runtime.GOOS)
		return BuiltInStep{Op: "screenshot", Kind: domain.ActionHotkey, Keys: keys, Summary: "Take screenshot"}, nil
	default:
		return BuiltInStep{}, fmt.Errorf("launcher: unsupported built-in op %q", cmd.Op)
	}
}

func (o *Orchestrator) clearWorkflowLearnDraft() {
	o.mu.Lock()
	o.workflowDraft = nil
	o.mu.Unlock()
}

func (o *Orchestrator) activeWorkflowLearnDraft(now time.Time) *workflowLearnDraft {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.workflowDraft == nil {
		return nil
	}
	if now.Sub(o.workflowDraft.UpdatedAt) > workflowLearnTTL {
		o.workflowDraft = nil
		return nil
	}
	return o.workflowDraft
}

func (o *Orchestrator) recordWorkflowLearnStep(step string) {
	step = strings.TrimSpace(step)
	if step == "" {
		return
	}
	now := time.Now()
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.workflowDraft == nil {
		return
	}
	if now.Sub(o.workflowDraft.UpdatedAt) > workflowLearnTTL {
		o.workflowDraft = nil
		return
	}
	if len(o.workflowDraft.Steps) >= control.MaxWorkflowSteps {
		return
	}
	if o.workflowDraft.Steps == nil {
		o.workflowDraft.Steps = []string{}
	}
	o.workflowDraft.Steps = append(o.workflowDraft.Steps, step)
	o.workflowDraft.UpdatedAt = now
}

func (o *Orchestrator) isVoiceApprovalEnabledInConfig() bool {
	if o.localSTT != nil && o.localSTT.StatusPayload().Running {
		return true
	}
	if strings.TrimSpace(o.configPath) == "" {
		// In unit tests without a config path or localSTT runtime, allow broker-level checks to proceed.
		return o.localSTT == nil
	}
	cs, err := config.NewStore(o.configPath)
	if err != nil {
		return false
	}
	res, err := cs.Load()
	if err != nil {
		return false
	}
	return res.Config.Audio.MicEnabled || res.Config.Speech.STTEnabled
}

func (o *Orchestrator) handleOpenskyBuiltIn(ctx context.Context, _ ipc.VerifiedPrincipal, req ipc.UserIntentRequest) (ipc.UserIntentResponse, error) {
	op := strings.ToLower(strings.TrimSpace(req.BuiltInOp))
	origin := strings.ToLower(strings.TrimSpace(req.InputOrigin))
	if origin != "typing" && origin != "voice" {
		return ipc.UserIntentResponse{}, fmt.Errorf("launcher: invalid or missing input_origin %q (must be typing or voice)", req.InputOrigin)
	}
	wfPath := o.workflowsFilePath()

	switch op {
	case "voice_approval":
		if origin != "voice" {
			return ipc.UserIntentResponse{}, errors.New("launcher: voice_approval requires voice input origin")
		}
		dec := strings.ToLower(strings.TrimSpace(req.BuiltInArg))
		if dec != "allow" && dec != "deny" {
			return ipc.UserIntentResponse{}, fmt.Errorf("launcher: invalid voice approval decision %q", dec)
		}
		if winLockOn, _, _ := o.brokerWindowLockStatus(ctx); winLockOn {
			return ipc.UserIntentResponse{}, errors.New("launcher: voice_approval is disabled while One window only is active")
		}
		if !o.isVoiceApprovalEnabledInConfig() {
			return ipc.UserIntentResponse{}, errors.New("launcher: voice mode / local STT is disabled")
		}
		nowMs := time.Now().UTC().UnixMilli()
		tsMs := req.TimestampUnixMs
		if tsMs > 0 {
			if tsMs > nowMs+500 || nowMs-tsMs > 24000 {
				return ipc.UserIntentResponse{}, errors.New("launcher: voice approval timestamp out of bounds")
			}
		} else {
			tsMs = nowMs
		}
		utt := strings.TrimSpace(req.Utterance)
		if utt == "" {
			utt = strings.TrimSpace(req.Prompt)
		}
		o.mu.Lock()
		bc := o.brokerClient
		mode := o.mode
		appPID := o.approvalProc.pid()
		o.mu.Unlock()
		if bc == nil || mode != "controlled_exec" {
			return ipc.UserIntentResponse{}, errors.New("launcher: controlled execution broker is not active")
		}
		callCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
		err := bc.Call(callCtx, ipc.MsgApprovalVoiceIntent, ipc.ApprovalVoiceIntentPayload{
			Decision:        dec,
			Utterance:       utt,
			TimestampUnixMs: tsMs,
		}, nil)
		cancel()
		if err != nil {
			return ipc.UserIntentResponse{}, err
		}
		return ipc.UserIntentResponse{
			Mode:        mode,
			ApprovalPID: appPID,
			BrokerReady: true,
			Detail:      "voice_intent:" + dec,
		}, nil

	case "use_this_window", "clear_window_lock":
		if buildflags.DisableControlledExecution {
			return ipc.UserIntentResponse{}, errors.New("launcher: controlled execution is disabled on this build")
		}
		enable := op == "use_this_window"
		o.mu.Lock()
		mode := o.mode
		appPID := o.approvalProc.pid()
		bc := o.brokerClient
		tier := o.approvalTier
		ready := bc != nil && mode == "controlled_exec"
		o.mu.Unlock()
		if !ready {
			return ipc.UserIntentResponse{}, errors.New("launcher: controlled execution broker is not active")
		}
		callCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		var lockResp ipc.SetWindowLockResponse
		callErr := bc.Call(callCtx, ipc.MsgSetWindowLock, ipc.SetWindowLockRequest{Enabled: enable}, &lockResp)
		cancel()
		if callErr != nil {
			return ipc.UserIntentResponse{}, fmt.Errorf("launcher: update broker window lock: %w", callErr)
		}
		detail := "window_lock_cleared"
		if lockResp.WindowLockEnabled {
			detail = "Using this window only"
		}
		return ipc.UserIntentResponse{
			Mode:              mode,
			ApprovalPID:       appPID,
			BrokerReady:       true,
			ApprovalTier:      tier,
			WindowLockEnabled: lockResp.WindowLockEnabled,
			LockedWindowID:    lockResp.LockedWindowID,
			LockedAppLabel:    lockResp.LockedAppLabel,
			Detail:            detail,
		}, nil

	case "workflow_save":
		if origin != "typing" {
			return ipc.UserIntentResponse{}, ErrWorkflowOriginForbidden
		}
		name := strings.TrimSpace(req.BuiltInArg)
		wf := StoredWorkflow{
			ID:        name,
			Name:      name,
			Variables: extractWorkflowVars(req.BuiltInSteps),
			Steps:     append([]string(nil), req.BuiltInSteps...),
		}
		if err := validateStoredWorkflow(wf); err != nil {
			return ipc.UserIntentResponse{}, err
		}
		o.workflowMu.Lock()
		defer o.workflowMu.Unlock()
		existing, err := loadStoredWorkflows(wfPath)
		if err != nil {
			return ipc.UserIntentResponse{}, err
		}
		replaced := false
		for i := range existing {
			if existing[i].Name == name {
				existing[i] = wf
				replaced = true
				break
			}
		}
		if !replaced {
			existing = append(existing, wf)
		}
		if err := saveStoredWorkflowsAtomic(wfPath, origin, existing); err != nil {
			return ipc.UserIntentResponse{}, err
		}
		o.clearWorkflowLearnDraft()
		return ipc.UserIntentResponse{Mode: o.currentMode(), Detail: fmt.Sprintf("Saved workflow %s", name)}, nil

	case "workflow_list":
		o.workflowMu.Lock()
		list, err := loadStoredWorkflows(wfPath)
		o.workflowMu.Unlock()
		if err != nil {
			return ipc.UserIntentResponse{}, err
		}
		if len(list) == 0 {
			return ipc.UserIntentResponse{Mode: o.currentMode(), Detail: "No saved workflows"}, nil
		}
		names := make([]string, 0, len(list))
		for _, wf := range list {
			names = append(names, wf.Name)
		}
		return ipc.UserIntentResponse{Mode: o.currentMode(), Detail: strings.Join(names, ", ")}, nil

	case "workflow_delete":
		if origin != "typing" {
			return ipc.UserIntentResponse{}, ErrWorkflowOriginForbidden
		}
		name := strings.TrimSpace(req.BuiltInArg)
		if !control.IsValidWorkflowName(name) {
			return ipc.UserIntentResponse{}, fmt.Errorf("%w: invalid workflow name %q", ErrWorkflowInvalid, name)
		}
		o.workflowMu.Lock()
		defer o.workflowMu.Unlock()
		existing, err := loadStoredWorkflows(wfPath)
		if err != nil {
			return ipc.UserIntentResponse{}, err
		}
		next := make([]StoredWorkflow, 0, len(existing))
		found := false
		for _, wf := range existing {
			if wf.Name == name {
				found = true
				continue
			}
			next = append(next, wf)
		}
		if !found {
			return ipc.UserIntentResponse{}, fmt.Errorf("%w: %s", ErrWorkflowNotFound, name)
		}
		if err := saveStoredWorkflowsAtomic(wfPath, origin, next); err != nil {
			return ipc.UserIntentResponse{}, err
		}
		return ipc.UserIntentResponse{Mode: o.currentMode(), Detail: fmt.Sprintf("Deleted workflow %s", name)}, nil

	case "workflow_learn":
		if origin != "typing" {
			return ipc.UserIntentResponse{}, ErrWorkflowOriginForbidden
		}
		if winLockOn, _, _ := o.brokerWindowLockStatus(ctx); winLockOn {
			return ipc.UserIntentResponse{}, errors.New("launcher: workflow_learn is disabled while One window only is active")
		}
		name := strings.TrimSpace(req.BuiltInArg)
		if !control.IsValidWorkflowName(name) {
			return ipc.UserIntentResponse{}, fmt.Errorf("%w: invalid workflow name %q", ErrWorkflowInvalid, name)
		}
		now := time.Now()
		o.mu.Lock()
		o.workflowDraft = &workflowLearnDraft{Name: name, Steps: []string{}, StartedAt: now, UpdatedAt: now}
		o.mu.Unlock()
		return ipc.UserIntentResponse{Mode: o.currentMode(), Detail: fmt.Sprintf("Learning workflow %s (0/%d steps)", name, control.MaxWorkflowSteps)}, nil

	case "workflow_review":
		draft := o.activeWorkflowLearnDraft(time.Now())
		if draft == nil {
			return ipc.UserIntentResponse{}, errors.New("launcher: no active workflow draft")
		}
		steps := draft.Steps
		if steps == nil {
			steps = []string{}
		}
		stepsJSON, err := json.Marshal(steps)
		if err != nil {
			return ipc.UserIntentResponse{}, err
		}
		return ipc.UserIntentResponse{
			Mode:   o.currentMode(),
			Detail: fmt.Sprintf("save workflow %s %s", draft.Name, string(stepsJSON)),
		}, nil

	case "workflow_cancel":
		o.clearWorkflowLearnDraft()
		return ipc.UserIntentResponse{Mode: o.currentMode(), Detail: "Workflow draft discarded"}, nil

	case "workflow_run":
		name := strings.TrimSpace(req.BuiltInArg)
		if !control.IsValidWorkflowName(name) {
			return ipc.UserIntentResponse{}, fmt.Errorf("%w: invalid workflow name %q", ErrWorkflowInvalid, name)
		}
		o.workflowMu.Lock()
		list, err := loadStoredWorkflows(wfPath)
		o.workflowMu.Unlock()
		if err != nil {
			return ipc.UserIntentResponse{}, err
		}
		var target *StoredWorkflow
		for i := range list {
			if list[i].Name == name {
				target = &list[i]
				break
			}
		}
		if target == nil {
			return ipc.UserIntentResponse{}, fmt.Errorf("%w: %s", ErrWorkflowNotFound, name)
		}
		rendered, err := renderWorkflowStepsLiteral(*target, req.BuiltInVars)
		if err != nil {
			return ipc.UserIntentResponse{}, err
		}
		steps, err := buildWorkflowExecutionSteps(rendered)
		if err != nil {
			return ipc.UserIntentResponse{}, err
		}
		return o.dispatchBuiltInSteps(ctx, steps, "workflow:"+name)

	case "number_click":
		if req.NumberTarget == nil || req.NumberTarget.Number < 1 || req.NumberTarget.Number > control.MaxNumberBadges {
			// NUM-4: nonexistent/invalid number NEVER guesses or falls through to LLM!
			return ipc.UserIntentResponse{}, errors.New("launcher: invalid or missing number target (1..48)")
		}
		nt := req.NumberTarget
		cx := nt.Bounds.X + nt.Bounds.Width/2
		cy := nt.Bounds.Y + nt.Bounds.Height/2
		step := BuiltInStep{
			Op:            "number_click",
			Kind:          domain.ActionClick,
			TargetPoint:   domain.Point{X: cx, Y: cy},
			Summary:       fmt.Sprintf("Click #%d (%s)", nt.Number, nt.Label),
			ForceApproval: true, // NUM-3: always ask even in Never!
		}
		return o.dispatchBuiltInSteps(ctx, []BuiltInStep{step}, fmt.Sprintf("number_click:%d", nt.Number))

	case "check_computer":
		return ipc.UserIntentResponse{Mode: o.currentMode(), Detail: "open_settings_access"}, nil

	case "open", "open_app", "open_folder":
		target := strings.TrimSpace(req.BuiltInArg)
		if target == "" {
			return ipc.UserIntentResponse{}, errors.New("launcher: open target is required")
		}
		step := BuiltInStep{Op: op, Kind: domain.ActionOpenApp, Text: target, Summary: fmt.Sprintf("Open %s", target)}
		resp, err := o.dispatchBuiltInSteps(ctx, []BuiltInStep{step}, op+":"+target)
		if err == nil {
			o.recordWorkflowLearnStep("open " + target)
		}
		return resp, err

	case "scroll":
		dir := strings.ToLower(strings.TrimSpace(req.BuiltInArg))
		amt := req.BuiltInAmount
		o.mu.Lock()
		last := o.lastScroll
		o.mu.Unlock()
		if dir == "more" {
			if last == nil || time.Since(last.At) > control.ScrollRepeatWindow {
				return ipc.UserIntentResponse{}, errors.New("launcher: no recent scroll within 15s")
			}
			dir = last.Direction
			amt = control.SmallScrollAmount
		}
		if dir != "up" && dir != "down" && dir != "top" && dir != "bottom" {
			return ipc.UserIntentResponse{}, fmt.Errorf("launcher: invalid scroll direction %q", dir)
		}
		if amt <= 0 {
			amt = control.DefaultScrollAmount
		}
		if amt > control.MaxScrollAmount {
			amt = control.MaxScrollAmount
		}
		dy := float64(amt)
		if dir == "up" || dir == "top" {
			dy = -dy
		}
		step := BuiltInStep{Op: "scroll", Kind: domain.ActionScroll, DeltaY: dy, Text: dir, Summary: fmt.Sprintf("Scroll %s", dir)}
		resp, err := o.dispatchBuiltInSteps(ctx, []BuiltInStep{step}, "scroll:"+dir)
		if err == nil {
			if dir == "up" || dir == "down" {
				o.mu.Lock()
				o.lastScroll = &control.ScrollMemory{Direction: dir, At: time.Now()}
				o.mu.Unlock()
			}
			o.recordWorkflowLearnStep("scroll " + dir)
		}
		return resp, err

	case "press":
		var keys []string
		if len(req.BuiltInSteps) > 0 {
			keys = append([]string(nil), req.BuiltInSteps...)
		} else if strings.TrimSpace(req.BuiltInArg) != "" {
			keys = strings.Split(strings.TrimSpace(req.BuiltInArg), "+")
		}
		if len(keys) == 0 {
			return ipc.UserIntentResponse{}, errors.New("launcher: press requires at least one key")
		}
		step := BuiltInStep{Op: "press", Kind: domain.ActionHotkey, Keys: keys, Summary: fmt.Sprintf("Press %s", strings.Join(keys, "+"))}
		resp, err := o.dispatchBuiltInSteps(ctx, []BuiltInStep{step}, "press")
		if err == nil {
			o.recordWorkflowLearnStep("press " + strings.Join(keys, "+"))
		}
		return resp, err

	case "type_literal":
		step := BuiltInStep{Op: "type_literal", Kind: domain.ActionText, Text: req.BuiltInArg, Summary: "Type text"}
		resp, err := o.dispatchBuiltInSteps(ctx, []BuiltInStep{step}, "type_literal")
		if err == nil && req.BuiltInArg != "" {
			o.recordWorkflowLearnStep("type " + req.BuiltInArg)
		}
		return resp, err

	case "label", "point_to":
		step := BuiltInStep{Op: op, Kind: domain.ActionLabel, Text: req.BuiltInArg, Summary: req.BuiltInArg}
		resp, err := o.dispatchBuiltInSteps(ctx, []BuiltInStep{step}, op)
		if err == nil && strings.TrimSpace(req.BuiltInArg) != "" {
			o.recordWorkflowLearnStep(op + " " + strings.TrimSpace(req.BuiltInArg))
		}
		return resp, err

	case "screenshot":
		keys := platformScreenshotKeys(runtime.GOOS)
		step := BuiltInStep{Op: "screenshot", Kind: domain.ActionHotkey, Keys: keys, Summary: "Take screenshot"}
		resp, err := o.dispatchBuiltInSteps(ctx, []BuiltInStep{step}, "screenshot")
		if err == nil {
			o.recordWorkflowLearnStep("take screenshot")
		}
		return resp, err

	case "record":
		sec := req.BuiltInAmount
		if sec < 1 || sec > control.MaxRecordSeconds {
			return ipc.UserIntentResponse{}, fmt.Errorf("launcher: record duration must be 1..%d seconds", control.MaxRecordSeconds)
		}
		step := BuiltInStep{
			Op:            "record",
			Kind:          domain.ActionRecord,
			RecordSeconds: sec,
			Effect:        string(domain.EffectRecord),
			Summary:       fmt.Sprintf("Record screen for %ds", sec),
		}
		return o.dispatchBuiltInSteps(ctx, []BuiltInStep{step}, fmt.Sprintf("record:%d", sec))

	case "click", "double_click", "right_click":
		kind := domain.ActionClick
		if op == "double_click" {
			kind = domain.ActionDoubleClick
		} else if op == "right_click" {
			kind = domain.ActionRightClick
		}
		step := BuiltInStep{Op: op, Kind: kind, Text: strings.TrimSpace(req.BuiltInArg), Summary: op}
		resp, err := o.dispatchBuiltInSteps(ctx, []BuiltInStep{step}, op)
		if err == nil {
			if tgt := strings.TrimSpace(req.BuiltInArg); tgt != "" {
				o.recordWorkflowLearnStep(op + " " + tgt)
			} else {
				o.recordWorkflowLearnStep(op)
			}
		}
		return resp, err

	default:
		return ipc.UserIntentResponse{}, fmt.Errorf("launcher: unsupported opensky built-in op %q", op)
	}
}

func (o *Orchestrator) dispatchBuiltInSteps(ctx context.Context, steps []BuiltInStep, label string) (ipc.UserIntentResponse, error) {
	if o.cfg.BuiltInStepRunner != nil {
		if err := o.cfg.BuiltInStepRunner(ctx, steps); err != nil {
			o.clearWorkflowLearnDraft()
			return ipc.UserIntentResponse{}, err
		}
		return ipc.UserIntentResponse{Mode: o.currentMode(), BrokerReady: true, Detail: label}, nil
	}
	if buildflags.DisableControlledExecution {
		return ipc.UserIntentResponse{}, errors.New("launcher: controlled execution is disabled on this build")
	}
	o.mu.Lock()
	mode := o.mode
	bc := o.brokerClient
	appPID := o.approvalProc.pid()
	ready := bc != nil && mode == "controlled_exec"
	o.mu.Unlock()
	if !ready {
		return ipc.UserIntentResponse{}, errors.New("launcher: controlled execution broker is not active")
	}

	rawSteps, err := json.Marshal(steps)
	if err != nil {
		return ipc.UserIntentResponse{}, err
	}
	cmd := exec.CommandContext(ctx, o.bins.Runtime, "-opensky-builtin")
	configureBackgroundCmd(cmd)
	stdinPipe, err := cmd.StdinPipe()
	if err != nil {
		return ipc.UserIntentResponse{}, err
	}
	cmd.Stderr = newBoundedStderrCapture(4096)
	if err := cmd.Start(); err != nil {
		_ = stdinPipe.Close()
		return ipc.UserIntentResponse{}, err
	}
	if o.guard != nil && cmd.Process != nil {
		if gErr := o.guard.Attach(cmd.Process.Pid); gErr != nil {
			_ = stdinPipe.Close()
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
			return ipc.UserIntentResponse{}, gErr
		}
	}
	provCtx, provCancel := context.WithTimeout(ctx, 5*time.Second)
	rtProv, pErr := o.provisionBrokerPeer(provCtx, domain.RoleRuntime, cmd.Process.Pid, o.bins.Runtime)
	provCancel()
	if pErr != nil {
		_ = stdinPipe.Close()
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		return ipc.UserIntentResponse{}, pErr
	}
	payloadLine := rtProv.TicketPath + "\n" + string(rawSteps) + "\n"
	_, _ = stdinPipe.Write([]byte(payloadLine))
	_ = stdinPipe.Close()
	if err := cmd.Wait(); err != nil {
		o.clearWorkflowLearnDraft()
		return ipc.UserIntentResponse{}, fmt.Errorf("launcher: built-in %s failed: %w", label, err)
	}
	return ipc.UserIntentResponse{
		Mode:        mode,
		ApprovalPID: appPID,
		BrokerReady: true,
		Detail:      label,
	}, nil
}
