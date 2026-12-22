package control

import (
	"encoding/json"
	"errors"
	"fmt"
	"runtime"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	// ScrollRepeatWindow limits how long "a little more" / "再滚动一点" repeats the prior scroll (CMD-5).
	ScrollRepeatWindow = 15 * time.Second

	DefaultScrollAmount = 600
	SmallScrollAmount   = 200
	MaxScrollAmount     = 3000

	MaxNumberBadges    = 48
	MaxRecordSeconds   = 15
	MaxWorkflowNameLen = 48
	MaxWorkflowSteps   = 8
	MaxWorkflowTarget  = 96
)

// ScrollMemory remembers the most recent successful scroll direction and monotonic timestamp
// so CMD-5 ("a little more") only fires within 15 seconds in the same direction.
type ScrollMemory struct {
	Direction string // "up" or "down"
	At        time.Time
}

// WorkflowStepSpec represents a parsed step template inside a local workflow (FLOW-1..FLOW-9).
type WorkflowStepSpec struct {
	Raw         string
	Kind        string // "wait", "wait_for", "expect", "click", "type", "builtin"
	State       string // optional predicate: selected, unselected, checked, unchecked, expanded, collapsed
	Target      string
	ExactNamed  bool
	LiteralText string
}

// ParsedOpenskyCommand is the normalized output of the pure-Go zero-LLM local command parser.
type ParsedOpenskyCommand struct {
	Op               string
	Arg              string
	Amount           int
	Target           string
	Keys             []string
	LiteralText      string
	Number           int
	InvalidNumber    bool
	WorkflowName     string
	WorkflowSteps    []string
	WorkflowSpecs    []WorkflowStepSpec
	WorkflowVars     map[string]string
	ApprovalDecision string // "allow" or "deny"
	InputOrigin      string // "typing" or "voice"
	RequiresTyping   bool
	RejectedVoice    bool
}

var politePrefixes = []string{
	"hey opensky",
	"hey dive makeup",
	"hey dive",
	"can you",
	"could you",
	"please",
	"帮我",
	"幫我",
	"请你",
	"請你",
	"请",
	"請",
}

var whitelistedFolders = map[string]string{
	"desktop":   "Desktop",
	"downloads": "Downloads",
	"documents": "Documents",
	"pictures":  "Pictures",
	"videos":    "Videos",
}

var whitelistedApps = map[string]string{
	"browser":            "browser",
	"chrome":             "Google Chrome",
	"google chrome":      "Google Chrome",
	"safari":             "Safari",
	"firefox":            "Firefox",
	"edge":               "Microsoft Edge",
	"microsoft edge":     "Microsoft Edge",
	"finder":             "Finder",
	"files":              "Files",
	"file explorer":      "Files",
	"explorer":           "Files",
	"calculator":         "Calculator",
	"calendar":           "Calendar",
	"notes":              "Notes",
	"word":               "Microsoft Word",
	"microsoft word":     "Microsoft Word",
	"excel":              "Microsoft Excel",
	"microsoft excel":    "Microsoft Excel",
	"vs code":            "Visual Studio Code",
	"vscode":             "Visual Studio Code",
	"visual studio code": "Visual Studio Code",
	"whatsapp":           "WhatsApp",
	"teams":              "Microsoft Teams",
	"microsoft teams":    "Microsoft Teams",
	"mail":               "Mail",
	"music":              "Music",
	"photos":             "Photos",
	"settings":           "Settings",
	"system settings":    "System Settings",
}

var workflowStates = map[string]bool{
	"selected":   true,
	"unselected": true,
	"checked":    true,
	"unchecked":  true,
	"expanded":   true,
	"collapsed":  true,
}

var allowedKeyTokens = map[string]string{
	"a": "a", "b": "b", "c": "c", "d": "d", "e": "e", "f": "f", "g": "g", "h": "h",
	"i": "i", "j": "j", "k": "k", "l": "l", "m": "m", "n": "n", "o": "o", "p": "p",
	"q": "q", "r": "r", "s": "s", "t": "t", "u": "u", "v": "v", "w": "w", "x": "x",
	"y": "y", "z": "z",
	"0": "0", "1": "1", "2": "2", "3": "3", "4": "4", "5": "5", "6": "6", "7": "7", "8": "8", "9": "9",
	".": ".", ",": ",", "/": "/", ";": ";", "'": "'", "-": "-", "=": "=", "[": "[", "]": "]", "\\": "\\", "`": "`",
	"period": ".", "comma": ",", "slash": "/", "minus": "-", "plus": "+", "equal": "=", "equals": "=",
	"enter": "Enter", "return": "Enter", "tab": "Tab", "space": "Space", "esc": "Escape", "escape": "Escape",
	"backspace": "Backspace", "delete": "Delete", "home": "Home", "end": "End",
	"pageup": "PageUp", "page_up": "PageUp", "pagedown": "PageDown", "page_down": "PageDown",
	"up": "Up", "down": "Down", "left": "Left", "right": "Right",
	"f1": "F1", "f2": "F2", "f3": "F3", "f4": "F4", "f5": "F5", "f6": "F6",
	"f7": "F7", "f8": "F8", "f9": "F9", "f10": "F10", "f11": "F11", "f12": "F12",
}

// ParseOpenskyCommand parses a full-utterance zero-LLM Opensky local command using runtime.GOOS.
func ParseOpenskyCommand(raw string, inputOrigin string, now time.Time, lastScroll *ScrollMemory) (ParsedOpenskyCommand, bool) {
	return ParseOpenskyCommandForOS(raw, inputOrigin, runtime.GOOS, now, lastScroll)
}

// ParseOpenskyCommandForOS parses a full-utterance zero-LLM Opensky local command for a specific OS
// (so "primary" resolves deterministically to "cmd" on darwin and "ctrl" elsewhere).
func ParseOpenskyCommandForOS(raw string, inputOrigin string, goos string, now time.Time, lastScroll *ScrollMemory) (ParsedOpenskyCommand, bool) {
	if strings.TrimSpace(raw) == "" {
		return ParsedOpenskyCommand{}, false
	}
	origin := strings.ToLower(strings.TrimSpace(inputOrigin))
	if origin != "voice" {
		origin = "typing"
	}
	cmd, ok := parseOpenskyCommandInner(raw, origin, goos, now, lastScroll)
	if !ok {
		return ParsedOpenskyCommand{}, false
	}
	cmd.InputOrigin = origin
	return cmd, true
}

func parseOpenskyCommandInner(raw string, origin string, goos string, now time.Time, lastScroll *ScrollMemory) (ParsedOpenskyCommand, bool) {
	isVoice := origin == "voice"
	isDarwin := strings.EqualFold(strings.TrimSpace(goos), "darwin")
	primaryMod := "ctrl"
	if isDarwin {
		primaryMod = "cmd"
	}

	// Preserve leading whitespace only inside literal arguments; strip polite prefixes on trimmed head.
	working := strings.TrimLeftFunc(raw, unicode.IsSpace)
	working = stripPolitePrefixes(working)
	if working == "" {
		return ParsedOpenskyCommand{}, false
	}

	// 1. Literal-preserving commands MUST run before trailing punctuation stripping (CMD-4 / CMD-8).
	if lit, ok := matchLiteralPrefix(working, "type "); ok {
		return ParsedOpenskyCommand{Op: "type_literal", LiteralText: lit}, true
	}
	if lit, ok := matchLiteralPrefix(working, "label "); ok {
		return ParsedOpenskyCommand{Op: "label", LiteralText: lit}, true
	}

	// Strip trailing whitespace and sentence-ending punctuation while protecting literal "." in `press primary+.`.
	norm := strings.TrimRightFunc(working, unicode.IsSpace)
	lowerNorm := strings.ToLower(norm)
	if strings.HasPrefix(lowerNorm, "press ") {
		return parsePressCommand(norm[len("press "):], primaryMod)
	}
	norm = stripTrailingSentencePunctuation(norm)
	if norm == "" {
		return ParsedOpenskyCommand{}, false
	}
	lower := strings.ToLower(norm)

	// 2. Voice approval words (ASK-5..ASK-7). Strictly voice-only: typing "allow"/"no"/"stop"
	// into the text box must NEVER produce voice_approval (Codex P1-7 / Pi P1-14).
	if isVoice {
		if dec, ok := parseApprovalUtterance(lower); ok {
			return ParsedOpenskyCommand{Op: "voice_approval", ApprovalDecision: dec}, true
		}
	}

	// 3. Workflows (FLOW-1..FLOW-9).
	if cmd, ok := parseWorkflowCommand(norm, isVoice); ok {
		return cmd, true
	}

	// 4. Single-window lock & self-check.
	switch lower {
	case "use this window", "只看这个窗口", "只看這個視窗":
		return ParsedOpenskyCommand{Op: "use_this_window"}, true
	case "check my computer", "检查我的电脑", "檢查我的電腦":
		return ParsedOpenskyCommand{Op: "check_computer"}, true
	}

	// 5. Numbers overlay (NUM-1..NUM-5).
	if cmd, ok := parseNumberCommand(norm, lower); ok {
		return cmd, true
	}

	// 6. Screenshot, record, and point to.
	if lower == "screenshot" || lower == "take a screenshot" || lower == "截屏" || lower == "截图" || lower == "截圖" {
		return ParsedOpenskyCommand{Op: "screenshot"}, true
	}
	if strings.HasPrefix(lower, "record ") {
		secText := strings.TrimSpace(lower[len("record "):])
		secText = strings.TrimPrefix(secText, "for ")
		secText = strings.TrimSuffix(secText, " seconds")
		secText = strings.TrimSuffix(secText, " second")
		secText = strings.TrimSuffix(secText, "s")
		secText = strings.TrimSpace(secText)
		n, err := strconv.Atoi(secText)
		if err != nil || n < 1 || n > MaxRecordSeconds {
			return ParsedOpenskyCommand{}, false
		}
		return ParsedOpenskyCommand{Op: "record", Amount: n}, true
	}
	if target, ok := matchLiteralPrefix(norm, "point to "); ok {
		t := strings.TrimSpace(target)
		t = trimLeadingCaseInsensitive(t, "the ")
		if t == "" {
			return ParsedOpenskyCommand{}, false
		}
		return ParsedOpenskyCommand{Op: "point_to", Target: t, Arg: t}, true
	}
	if strings.HasPrefix(norm, "指出") {
		t := strings.TrimSpace(strings.TrimPrefix(norm, "指出"))
		if t == "" {
			return ParsedOpenskyCommand{}, false
		}
		return ParsedOpenskyCommand{Op: "point_to", Target: t, Arg: t}, true
	}

	// 7. Scroll & paging (including 15s "a little more" memory CMD-5).
	if cmd, ok := parseScrollCommand(lower, now, lastScroll); ok {
		return cmd, true
	}

	// 8. Browser shortcuts.
	if cmd, ok := parseBrowserCommand(lower, primaryMod); ok {
		return cmd, true
	}

	// 9. Window & click shortcuts.
	switch lower {
	case "switch apps":
		if isDarwin {
			return ParsedOpenskyCommand{Op: "press", Keys: []string{"cmd", "Tab"}}, true
		}
		return ParsedOpenskyCommand{Op: "press", Keys: []string{"alt", "Tab"}}, true
	case "click":
		return ParsedOpenskyCommand{Op: "click"}, true
	case "double click":
		return ParsedOpenskyCommand{Op: "double_click"}, true
	case "right click":
		return ParsedOpenskyCommand{Op: "right_click"}, true
	}

	// 10. Text editing shortcuts.
	if cmd, ok := parseEditingCommand(lower, isDarwin, primaryMod); ok {
		return cmd, true
	}

	// 11. Whitelisted apps & 5 standard folders.
	if cmd, ok := parseOpenCommand(lower); ok {
		return cmd, true
	}

	return ParsedOpenskyCommand{}, false
}

// IsValidWorkflowName enforces ^[A-Za-z][A-Za-z0-9-]{0,47}$.
func IsValidWorkflowName(name string) bool {
	if len(name) == 0 || len(name) > MaxWorkflowNameLen {
		return false
	}
	c0 := name[0]
	if !((c0 >= 'a' && c0 <= 'z') || (c0 >= 'A' && c0 <= 'Z')) {
		return false
	}
	for i := 1; i < len(name); i++ {
		c := name[i]
		ok := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-'
		if !ok {
			return false
		}
	}
	return true
}

// ParseWorkflowStep parses one template step inside a local workflow.
func ParseWorkflowStep(step string) (WorkflowStepSpec, error) {
	if step == "" || strings.TrimSpace(step) == "" {
		return WorkflowStepSpec{}, errors.New("control: workflow step cannot be empty")
	}
	raw := step
	trimmed := strings.TrimLeftFunc(step, unicode.IsSpace)
	lower := strings.ToLower(strings.TrimRightFunc(trimmed, unicode.IsSpace))

	if lower == "wait" {
		return WorkflowStepSpec{Raw: raw, Kind: "wait"}, nil
	}
	if lit, ok := matchLiteralPrefix(trimmed, "type "); ok {
		return WorkflowStepSpec{Raw: raw, Kind: "type", LiteralText: lit}, nil
	}
	if target, ok := matchLiteralPrefix(trimmed, "click "); ok {
		t := strings.TrimSpace(target)
		if t == "" || utf8.RuneCountInString(t) > MaxWorkflowTarget {
			return WorkflowStepSpec{}, fmt.Errorf("control: invalid workflow click target %q", target)
		}
		return WorkflowStepSpec{Raw: raw, Kind: "click", Target: t}, nil
	}
	if rest, ok := matchLiteralPrefix(trimmed, "wait for "); ok {
		state, target, exactNamed, err := parsePredicateTarget(rest)
		if err != nil {
			return WorkflowStepSpec{}, err
		}
		return WorkflowStepSpec{Raw: raw, Kind: "wait_for", State: state, Target: target, ExactNamed: exactNamed}, nil
	}
	if rest, ok := matchLiteralPrefix(trimmed, "expect "); ok {
		state, target, exactNamed, err := parsePredicateTarget(rest)
		if err != nil {
			return WorkflowStepSpec{}, err
		}
		return WorkflowStepSpec{Raw: raw, Kind: "expect", State: state, Target: target, ExactNamed: exactNamed}, nil
	}
	return WorkflowStepSpec{Raw: raw, Kind: "builtin", Target: strings.TrimSpace(trimmed)}, nil
}

func parsePredicateTarget(rest string) (state, target string, exactNamed bool, err error) {
	s := strings.TrimSpace(rest)
	if s == "" {
		return "", "", false, errors.New("control: workflow predicate target is empty")
	}
	if namedRest, ok := matchLiteralPrefix(s, "named "); ok {
		t := strings.TrimSpace(namedRest)
		if t == "" || utf8.RuneCountInString(t) > MaxWorkflowTarget {
			return "", "", false, fmt.Errorf("control: invalid workflow named target %q", namedRest)
		}
		return "", t, true, nil
	}
	if sp := strings.IndexByte(s, ' '); sp > 0 {
		first := strings.ToLower(s[:sp])
		if workflowStates[first] {
			after := strings.TrimSpace(s[sp+1:])
			if namedRest, ok := matchLiteralPrefix(after, "named "); ok {
				after = strings.TrimSpace(namedRest)
				exactNamed = true
			}
			if after == "" || utf8.RuneCountInString(after) > MaxWorkflowTarget {
				return "", "", false, fmt.Errorf("control: invalid workflow predicate target %q", after)
			}
			return first, after, exactNamed, nil
		}
	}
	if utf8.RuneCountInString(s) > MaxWorkflowTarget {
		return "", "", false, fmt.Errorf("control: workflow target exceeds %d characters", MaxWorkflowTarget)
	}
	return "", s, false, nil
}

func parseWorkflowCommand(norm string, isVoice bool) (ParsedOpenskyCommand, bool) {
	lower := strings.ToLower(norm)
	switch lower {
	case "list workflows":
		return ParsedOpenskyCommand{Op: "workflow_list"}, true
	case "review workflow":
		return ParsedOpenskyCommand{Op: "workflow_review"}, true
	case "cancel workflow":
		return ParsedOpenskyCommand{Op: "workflow_cancel"}, true
	}

	if rest, ok := matchLiteralPrefix(norm, "save workflow "); ok {
		cmd := ParsedOpenskyCommand{Op: "workflow_save", RequiresTyping: true}
		if isVoice {
			cmd.RejectedVoice = true
			return cmd, true
		}
		sp := strings.IndexAny(rest, " \t")
		if sp <= 0 {
			return ParsedOpenskyCommand{}, false
		}
		name := strings.TrimSpace(rest[:sp])
		if !IsValidWorkflowName(name) {
			return ParsedOpenskyCommand{}, false
		}
		jsonPart := strings.TrimSpace(rest[sp+1:])
		var steps []string
		if err := json.Unmarshal([]byte(jsonPart), &steps); err != nil {
			return ParsedOpenskyCommand{}, false
		}
		if len(steps) < 1 || len(steps) > MaxWorkflowSteps {
			return ParsedOpenskyCommand{}, false
		}
		specs := make([]WorkflowStepSpec, 0, len(steps))
		for _, st := range steps {
			spec, err := ParseWorkflowStep(st)
			if err != nil {
				return ParsedOpenskyCommand{}, false
			}
			specs = append(specs, spec)
		}
		cmd.WorkflowName = name
		cmd.Arg = name
		cmd.WorkflowSteps = steps
		cmd.WorkflowSpecs = specs
		return cmd, true
	}

	if rest, ok := matchLiteralPrefix(norm, "delete workflow "); ok {
		name := strings.TrimSpace(rest)
		if !IsValidWorkflowName(name) {
			return ParsedOpenskyCommand{}, false
		}
		return ParsedOpenskyCommand{
			Op:             "workflow_delete",
			Arg:            name,
			WorkflowName:   name,
			RequiresTyping: true,
			RejectedVoice:  isVoice,
		}, true
	}

	if rest, ok := matchLiteralPrefix(norm, "learn workflow "); ok {
		name := strings.TrimSpace(rest)
		if !IsValidWorkflowName(name) {
			return ParsedOpenskyCommand{}, false
		}
		return ParsedOpenskyCommand{
			Op:             "workflow_learn",
			Arg:            name,
			WorkflowName:   name,
			RequiresTyping: true,
			RejectedVoice:  isVoice,
		}, true
	}

	if rest, ok := matchLiteralPrefix(norm, "run workflow "); ok {
		cmd := ParsedOpenskyCommand{Op: "workflow_run"}
		// Case 1: run workflow <name> {"k":"v"}
		if brace := strings.IndexByte(rest, '{'); brace > 0 {
			name := strings.TrimSpace(rest[:brace])
			if !IsValidWorkflowName(name) {
				return ParsedOpenskyCommand{}, false
			}
			var vars map[string]string
			if err := json.Unmarshal([]byte(strings.TrimSpace(rest[brace:])), &vars); err != nil {
				return ParsedOpenskyCommand{}, false
			}
			cmd.WorkflowName = name
			cmd.Arg = name
			cmd.WorkflowVars = vars
			return cmd, true
		}
		// Case 2: run workflow <name> with <value>
		if idx := indexCaseInsensitive(rest, " with "); idx > 0 {
			name := strings.TrimSpace(rest[:idx])
			if !IsValidWorkflowName(name) {
				return ParsedOpenskyCommand{}, false
			}
			val := rest[idx+len(" with "):]
			cmd.WorkflowName = name
			cmd.Arg = name
			cmd.LiteralText = val
			cmd.WorkflowVars = map[string]string{"value": val}
			return cmd, true
		}
		// Case 3: run workflow <name>
		name := strings.TrimSpace(rest)
		if !IsValidWorkflowName(name) {
			return ParsedOpenskyCommand{}, false
		}
		cmd.WorkflowName = name
		cmd.Arg = name
		return cmd, true
	}

	return ParsedOpenskyCommand{}, false
}

func parseNumberCommand(norm, lower string) (ParsedOpenskyCommand, bool) {
	switch lower {
	case "show numbers", "显示编号", "顯示編號":
		return ParsedOpenskyCommand{Op: "show_numbers"}, true
	case "hide numbers", "隐藏编号", "隱藏編號":
		return ParsedOpenskyCommand{Op: "hide_numbers"}, true
	}

	// Chinese requires explicit "编号" / "編號".
	for _, prefix := range []string{"点击编号", "點擊編號"} {
		if strings.HasPrefix(norm, prefix) {
			numPart := strings.TrimSpace(strings.TrimPrefix(norm, prefix))
			n, ok := parseNumberToken(numPart)
			if !ok {
				return ParsedOpenskyCommand{}, false
			}
			return buildNumberClickCmd(n), true
		}
	}

	// English: "click number <N|words>" or "click <N>".
	if strings.HasPrefix(lower, "click number ") {
		numPart := strings.TrimSpace(lower[len("click number "):])
		n, ok := parseNumberToken(numPart)
		if !ok {
			return ParsedOpenskyCommand{}, false
		}
		return buildNumberClickCmd(n), true
	}
	if strings.HasPrefix(lower, "click ") {
		numPart := strings.TrimSpace(lower[len("click "):])
		if n, err := strconv.Atoi(numPart); err == nil {
			return buildNumberClickCmd(n), true
		}
	}
	return ParsedOpenskyCommand{}, false
}

func buildNumberClickCmd(n int) ParsedOpenskyCommand {
	invalid := n < 1 || n > MaxNumberBadges
	return ParsedOpenskyCommand{
		Op:            "number_click",
		Arg:           strconv.Itoa(n),
		Amount:        n,
		Number:        n,
		InvalidNumber: invalid,
	}
}

func parseNumberToken(s string) (int, bool) {
	t := strings.TrimSpace(strings.ToLower(s))
	if t == "" {
		return 0, false
	}
	if n, err := strconv.Atoi(t); err == nil {
		return n, true
	}
	if n, ok := parseEnglishNumber(t); ok {
		return n, true
	}
	if n, ok := parseChineseNumber(t); ok {
		return n, true
	}
	return 0, false
}

var engOnes = map[string]int{
	"zero": 0, "one": 1, "two": 2, "three": 3, "four": 4, "five": 5, "six": 6, "seven": 7, "eight": 8, "nine": 9,
	"ten": 10, "eleven": 11, "twelve": 12, "thirteen": 13, "fourteen": 14, "fifteen": 15, "sixteen": 16,
	"seventeen": 17, "eighteen": 18, "nineteen": 19,
}

var engTens = map[string]int{
	"twenty": 20, "thirty": 30, "forty": 40, "fifty": 50, "sixty": 60, "seventy": 70, "eighty": 80, "ninety": 90,
}

func parseEnglishNumber(s string) (int, bool) {
	if v, ok := engOnes[s]; ok {
		return v, true
	}
	if v, ok := engTens[s]; ok {
		return v, true
	}
	sep := strings.ReplaceAll(s, "-", " ")
	parts := strings.Fields(sep)
	if len(parts) == 2 {
		if tens, ok1 := engTens[parts[0]]; ok1 {
			if ones, ok2 := engOnes[parts[1]]; ok2 && ones >= 1 && ones <= 9 {
				return tens + ones, true
			}
		}
	}
	return 0, false
}

var zhDigits = map[rune]int{
	'零': 0, '一': 1, '二': 2, '两': 2, '兩': 2, '三': 3, '四': 4, '五': 5, '六': 6, '七': 7, '八': 8, '九': 9,
}

func parseChineseNumber(s string) (int, bool) {
	runes := []rune(strings.TrimSpace(s))
	if len(runes) == 0 {
		return 0, false
	}
	if len(runes) == 1 {
		if runes[0] == '十' {
			return 10, true
		}
		if d, ok := zhDigits[runes[0]]; ok {
			return d, true
		}
		return 0, false
	}
	idx := -1
	for i, r := range runes {
		if r == '十' {
			idx = i
			break
		}
	}
	if idx < 0 {
		return 0, false
	}
	tens := 1
	if idx > 0 {
		if idx != 1 {
			return 0, false
		}
		d, ok := zhDigits[runes[0]]
		if !ok || d == 0 {
			return 0, false
		}
		tens = d
	}
	ones := 0
	if idx < len(runes)-1 {
		if idx != len(runes)-2 {
			return 0, false
		}
		d, ok := zhDigits[runes[len(runes)-1]]
		if !ok {
			return 0, false
		}
		ones = d
	}
	return tens*10 + ones, true
}

func parseScrollCommand(lower string, now time.Time, lastScroll *ScrollMemory) (ParsedOpenskyCommand, bool) {
	// CMD-5: repeat last scroll direction only within 15s.
	switch lower {
	case "a little more", "a bit more", "再滚动一点", "再滾動一點", "再捲動一點":
		if lastScroll == nil || (lastScroll.Direction != "down" && lastScroll.Direction != "up") || lastScroll.At.IsZero() {
			return ParsedOpenskyCommand{}, false
		}
		age := now.Sub(lastScroll.At)
		if age < 0 || age > ScrollRepeatWindow {
			return ParsedOpenskyCommand{}, false
		}
		return ParsedOpenskyCommand{Op: "scroll", Arg: lastScroll.Direction, Amount: SmallScrollAmount}, true
	case "scroll to the top", "scroll to top":
		return ParsedOpenskyCommand{Op: "scroll", Arg: "top"}, true
	case "scroll to the bottom", "scroll to bottom":
		return ParsedOpenskyCommand{Op: "scroll", Arg: "bottom"}, true
	case "page up":
		return ParsedOpenskyCommand{Op: "press", Keys: []string{"PageUp"}}, true
	case "page down":
		return ParsedOpenskyCommand{Op: "press", Keys: []string{"PageDown"}}, true
	case "往下滑", "向下滚动", "向下滾動", "向下捲動", "desplazate abajo", "desplásate abajo":
		return ParsedOpenskyCommand{Op: "scroll", Arg: "down", Amount: DefaultScrollAmount}, true
	case "往上滑", "向上滚动", "向上滾動", "向上捲動", "desplazate arriba", "desplásate arriba":
		return ParsedOpenskyCommand{Op: "scroll", Arg: "up", Amount: DefaultScrollAmount}, true
	case "按向左键", "按下向左键", "按向左鍵", "按下向左鍵":
		return ParsedOpenskyCommand{Op: "press", Keys: []string{"Left"}}, true
	case "按向右键", "按下向右键", "按向右鍵", "按下向右鍵":
		return ParsedOpenskyCommand{Op: "press", Keys: []string{"Right"}}, true
	case "按向上键", "按下向上键", "按向上鍵", "按下向上鍵":
		return ParsedOpenskyCommand{Op: "press", Keys: []string{"Up"}}, true
	case "按向下键", "按下向下键", "按向下鍵", "按下向下鍵":
		return ParsedOpenskyCommand{Op: "press", Keys: []string{"Down"}}, true
	}

	for _, dir := range []string{"down", "up"} {
		prefix := "scroll " + dir
		if lower == prefix {
			return ParsedOpenskyCommand{Op: "scroll", Arg: dir, Amount: DefaultScrollAmount}, true
		}
		if strings.HasPrefix(lower, prefix+" ") {
			rest := strings.TrimSpace(lower[len(prefix)+1:])
			if rest == "a bit" || rest == "a little" {
				return ParsedOpenskyCommand{Op: "scroll", Arg: dir, Amount: SmallScrollAmount}, true
			}
			n, err := strconv.Atoi(rest)
			if err != nil || n <= 0 || n > MaxScrollAmount {
				return ParsedOpenskyCommand{}, false
			}
			return ParsedOpenskyCommand{Op: "scroll", Arg: dir, Amount: n}, true
		}
	}

	// "press the left arrow key" / "press right arrow"
	if strings.HasPrefix(lower, "press ") {
		rest := strings.TrimPrefix(lower, "press ")
		rest = strings.TrimPrefix(rest, "the ")
		rest = strings.TrimSuffix(rest, " key")
		rest = strings.TrimSuffix(rest, " arrow")
		switch rest {
		case "left":
			return ParsedOpenskyCommand{Op: "press", Keys: []string{"Left"}}, true
		case "right":
			return ParsedOpenskyCommand{Op: "press", Keys: []string{"Right"}}, true
		case "up":
			return ParsedOpenskyCommand{Op: "press", Keys: []string{"Up"}}, true
		case "down":
			return ParsedOpenskyCommand{Op: "press", Keys: []string{"Down"}}, true
		}
	}
	return ParsedOpenskyCommand{}, false
}

func parseBrowserCommand(lower, primaryMod string) (ParsedOpenskyCommand, bool) {
	switch lower {
	case "new tab":
		return ParsedOpenskyCommand{Op: "press", Arg: "new_tab", Keys: []string{primaryMod, "t"}}, true
	case "reopen closed tab":
		return ParsedOpenskyCommand{Op: "press", Arg: "reopen_closed_tab", Keys: []string{primaryMod, "shift", "t"}}, true
	case "next tab":
		return ParsedOpenskyCommand{Op: "press", Arg: "next_tab", Keys: []string{"ctrl", "Tab"}}, true
	case "previous tab":
		return ParsedOpenskyCommand{Op: "press", Arg: "previous_tab", Keys: []string{"ctrl", "shift", "Tab"}}, true
	case "last tab":
		return ParsedOpenskyCommand{Op: "press", Arg: "last_tab", Keys: []string{primaryMod, "9"}}, true
	case "go back":
		if primaryMod == "cmd" {
			return ParsedOpenskyCommand{Op: "press", Arg: "go_back", Keys: []string{"cmd", "["}}, true
		}
		return ParsedOpenskyCommand{Op: "press", Arg: "go_back", Keys: []string{"alt", "Left"}}, true
	case "go forward":
		if primaryMod == "cmd" {
			return ParsedOpenskyCommand{Op: "press", Arg: "go_forward", Keys: []string{"cmd", "]"}}, true
		}
		return ParsedOpenskyCommand{Op: "press", Arg: "go_forward", Keys: []string{"alt", "Right"}}, true
	case "address bar":
		return ParsedOpenskyCommand{Op: "press", Arg: "address_bar", Keys: []string{primaryMod, "l"}}, true
	case "find on page":
		return ParsedOpenskyCommand{Op: "press", Arg: "find_on_page", Keys: []string{primaryMod, "f"}}, true
	case "zoom in":
		return ParsedOpenskyCommand{Op: "press", Arg: "zoom_in", Keys: []string{primaryMod, "+"}}, true
	case "zoom out":
		return ParsedOpenskyCommand{Op: "press", Arg: "zoom_out", Keys: []string{primaryMod, "-"}}, true
	case "reset zoom":
		return ParsedOpenskyCommand{Op: "press", Arg: "reset_zoom", Keys: []string{primaryMod, "0"}}, true
	}
	if strings.HasPrefix(lower, "switch to tab ") {
		n, err := strconv.Atoi(strings.TrimSpace(lower[len("switch to tab "):]))
		if err != nil || n < 1 || n > 9 {
			return ParsedOpenskyCommand{}, false
		}
		return ParsedOpenskyCommand{Op: "press", Arg: "switch_tab", Amount: n, Keys: []string{primaryMod, strconv.Itoa(n)}}, true
	}
	return ParsedOpenskyCommand{}, false
}

func parseEditingCommand(lower string, isDarwin bool, primaryMod string) (ParsedOpenskyCommand, bool) {
	switch lower {
	case "start of line":
		if isDarwin {
			return ParsedOpenskyCommand{Op: "press", Keys: []string{"cmd", "Left"}}, true
		}
		return ParsedOpenskyCommand{Op: "press", Keys: []string{"Home"}}, true
	case "end of line":
		if isDarwin {
			return ParsedOpenskyCommand{Op: "press", Keys: []string{"cmd", "Right"}}, true
		}
		return ParsedOpenskyCommand{Op: "press", Keys: []string{"End"}}, true
	case "select previous word":
		if isDarwin {
			return ParsedOpenskyCommand{Op: "press", Keys: []string{"alt", "shift", "Left"}}, true
		}
		return ParsedOpenskyCommand{Op: "press", Keys: []string{"ctrl", "shift", "Left"}}, true
	case "select next word":
		if isDarwin {
			return ParsedOpenskyCommand{Op: "press", Keys: []string{"alt", "shift", "Right"}}, true
		}
		return ParsedOpenskyCommand{Op: "press", Keys: []string{"ctrl", "shift", "Right"}}, true
	case "select to the start of the line":
		if isDarwin {
			return ParsedOpenskyCommand{Op: "press", Keys: []string{"cmd", "shift", "Left"}}, true
		}
		return ParsedOpenskyCommand{Op: "press", Keys: []string{"shift", "Home"}}, true
	case "select to the end of the line":
		if isDarwin {
			return ParsedOpenskyCommand{Op: "press", Keys: []string{"cmd", "shift", "Right"}}, true
		}
		return ParsedOpenskyCommand{Op: "press", Keys: []string{"shift", "End"}}, true
	case "select all":
		return ParsedOpenskyCommand{Op: "press", Keys: []string{primaryMod, "a"}}, true
	case "copy selection":
		return ParsedOpenskyCommand{Op: "press", Keys: []string{primaryMod, "c"}}, true
	case "bold the selection":
		return ParsedOpenskyCommand{Op: "press", Keys: []string{primaryMod, "b"}}, true
	case "italicize the selection":
		return ParsedOpenskyCommand{Op: "press", Keys: []string{primaryMod, "i"}}, true
	case "underline the selection":
		return ParsedOpenskyCommand{Op: "press", Keys: []string{primaryMod, "u"}}, true
	}
	return ParsedOpenskyCommand{}, false
}

func parsePressCommand(rawCombo, primaryMod string) (ParsedOpenskyCommand, bool) {
	s := strings.TrimSpace(rawCombo)
	if s == "" {
		return ParsedOpenskyCommand{}, false
	}
	// Natural arrow phrases ("press the left arrow key").
	lowerS := strings.ToLower(stripTrailingSentencePunctuation(s))
	if lowerS == "the left arrow key" || lowerS == "left arrow key" || lowerS == "left arrow" {
		return ParsedOpenskyCommand{Op: "press", Keys: []string{"Left"}}, true
	}
	if lowerS == "the right arrow key" || lowerS == "right arrow key" || lowerS == "right arrow" {
		return ParsedOpenskyCommand{Op: "press", Keys: []string{"Right"}}, true
	}
	if lowerS == "the up arrow key" || lowerS == "up arrow key" || lowerS == "up arrow" {
		return ParsedOpenskyCommand{Op: "press", Keys: []string{"Up"}}, true
	}
	if lowerS == "the down arrow key" || lowerS == "down arrow key" || lowerS == "down arrow" {
		return ParsedOpenskyCommand{Op: "press", Keys: []string{"Down"}}, true
	}

	// Preserve literal "." in `press primary+.` (CMD-8) while stripping trailing `!`, `?`, `。`, `！`, `？`.
	s = strings.TrimRight(s, "!?。！？ \t\r\n")
	if s == "" {
		return ParsedOpenskyCommand{}, false
	}
	// Only strip trailing '.' if it is NOT immediately preceded by '+' (i.e. not literal period key).
	if strings.HasSuffix(s, ".") && !strings.HasSuffix(s, "+.") {
		s = strings.TrimRight(s, ".")
	}
	parts := strings.Split(s, "+")
	if len(parts) == 0 || len(parts) > 5 {
		return ParsedOpenskyCommand{}, false
	}
	keys := make([]string, 0, len(parts))
	for _, p := range parts {
		tok := strings.ToLower(strings.TrimSpace(p))
		if tok == "" {
			return ParsedOpenskyCommand{}, false
		}
		switch tok {
		case "primary":
			keys = append(keys, primaryMod)
		case "cmd", "command", "meta", "super":
			keys = append(keys, "cmd")
		case "ctrl", "control":
			keys = append(keys, "ctrl")
		case "alt", "option":
			keys = append(keys, "alt")
		case "shift":
			keys = append(keys, "shift")
		default:
			canon, ok := allowedKeyTokens[tok]
			if !ok {
				return ParsedOpenskyCommand{}, false
			}
			keys = append(keys, canon)
		}
	}
	return ParsedOpenskyCommand{Op: "press", Arg: strings.Join(keys, "+"), Keys: keys}, true
}

func parseOpenCommand(lower string) (ParsedOpenskyCommand, bool) {
	rest := ""
	switch {
	case strings.HasPrefix(lower, "open up "):
		rest = lower[len("open up "):]
	case strings.HasPrefix(lower, "open "):
		rest = lower[len("open "):]
	default:
		return ParsedOpenskyCommand{}, false
	}
	rest = strings.TrimSpace(rest)
	rest = strings.TrimPrefix(rest, "the ")
	rest = strings.TrimPrefix(rest, "my ")
	rest = strings.TrimSuffix(rest, " folder")
	rest = strings.TrimSuffix(rest, " app")
	rest = strings.TrimSpace(rest)

	if folder, ok := whitelistedFolders[rest]; ok {
		return ParsedOpenskyCommand{Op: "open", Arg: folder, Target: folder}, true
	}
	if app, ok := whitelistedApps[rest]; ok {
		return ParsedOpenskyCommand{Op: "open", Arg: app, Target: app}, true
	}
	return ParsedOpenskyCommand{}, false
}

func parseApprovalUtterance(lower string) (string, bool) {
	switch lower {
	case "allow", "允许", "允許":
		return "allow", true
	case "no", "cancel", "stop", "stop listening",
		"don't send", "dont send", "don’t send",
		"don't pay", "dont pay", "don’t pay",
		"don't run", "dont run", "don’t run",
		"keep it",
		"不要", "取消", "停止", "不发送", "不發送", "别发", "不付款", "保留":
		return "deny", true
	default:
		return "", false
	}
}

func stripPolitePrefixes(s string) string {
	cur := s
	for {
		matched := false
		for _, p := range politePrefixes {
			if len(cur) >= len(p) && strings.EqualFold(cur[:len(p)], p) {
				after := cur[len(p):]
				if after == "" {
					continue
				}
				r, _ := utf8.DecodeRuneInString(after)
				// Chinese prefixes don't require a space boundary.
				isCJK := unicode.Is(unicode.Han, rune(p[0])) || len(p) >= 3 && unicode.Is(unicode.Han, []rune(p)[0])
				if isCJK || r == ' ' || r == '\t' || r == ',' || r == '，' {
					cur = strings.TrimLeft(after, " \t,，")
					matched = true
					break
				}
			}
		}
		if !matched {
			break
		}
	}
	return cur
}

func stripTrailingSentencePunctuation(s string) string {
	return strings.TrimRight(s, ".!?。！？ \t\r\n")
}

func matchLiteralPrefix(s, prefix string) (string, bool) {
	if len(s) < len(prefix) {
		return "", false
	}
	if !strings.EqualFold(s[:len(prefix)], prefix) {
		return "", false
	}
	return s[len(prefix):], true
}

func trimLeadingCaseInsensitive(s, prefix string) string {
	if len(s) >= len(prefix) && strings.EqualFold(s[:len(prefix)], prefix) {
		return strings.TrimSpace(s[len(prefix):])
	}
	return s
}

func indexCaseInsensitive(s, sub string) int {
	return strings.Index(strings.ToLower(s), strings.ToLower(sub))
}
