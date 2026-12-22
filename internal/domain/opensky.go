package domain

import "strings"

// ActionEffect declares the monotonic side-effect category of a desktop action (Opensky 0.9.9).
// Declared effects may ONLY escalate approval requirements — never reduce them (ASK-8).
type ActionEffect string

const (
	EffectNothing ActionEffect = "nothing"
	EffectAgree   ActionEffect = "agree"
	EffectMove    ActionEffect = "move"
	EffectSend    ActionEffect = "send"
	EffectRecord  ActionEffect = "record"
	EffectRun     ActionEffect = "run"
	EffectDelete  ActionEffect = "delete"
	EffectPay     ActionEffect = "pay"
)

// NormalizeActionEffect canonicalizes raw into a valid ActionEffect.
// Returns (effect, true) for recognized effects, or ("", false) when empty or unknown.
func NormalizeActionEffect(raw string) (ActionEffect, bool) {
	switch ActionEffect(strings.ToLower(strings.TrimSpace(raw))) {
	case EffectNothing:
		return EffectNothing, true
	case EffectAgree:
		return EffectAgree, true
	case EffectMove:
		return EffectMove, true
	case EffectSend:
		return EffectSend, true
	case EffectRecord:
		return EffectRecord, true
	case EffectRun:
		return EffectRun, true
	case EffectDelete:
		return EffectDelete, true
	case EffectPay:
		return EffectPay, true
	default:
		return "", false
	}
}

// IsValid reports whether e is one of the 8 canonical ActionEffect values.
func (e ActionEffect) IsValid() bool {
	_, ok := NormalizeActionEffect(string(e))
	return ok
}

// Rank returns the monotonic severity ordering:
// nothing(0) < agree(1) < move(2) < send(3) < record(4) < run(5) < delete(6) < pay(7).
// Unknown/empty effects return -1.
func (e ActionEffect) Rank() int {
	norm, ok := NormalizeActionEffect(string(e))
	if !ok {
		return -1
	}
	switch norm {
	case EffectNothing:
		return 0
	case EffectAgree:
		return 1
	case EffectMove:
		return 2
	case EffectSend:
		return 3
	case EffectRecord:
		return 4
	case EffectRun:
		return 5
	case EffectDelete:
		return 6
	case EffectPay:
		return 7
	default:
		return -1
	}
}

// EscalateEffect returns the strictly higher-severity effect between a and b.
// Invalid effects never downgrade a valid effect.
func EscalateEffect(a, b ActionEffect) ActionEffect {
	ra, rb := a.Rank(), b.Rank()
	if rb > ra {
		if norm, ok := NormalizeActionEffect(string(b)); ok {
			return norm
		}
	}
	if ra >= 0 {
		if norm, ok := NormalizeActionEffect(string(a)); ok {
			return norm
		}
	}
	return EffectNothing
}

// VoiceAllowPermitted reports whether a local offline "Allow" utterance is permitted
// for this effect class (ASK-6: run, delete, pay, and unknown effects strictly forbid voice approval).
func (e ActionEffect) VoiceAllowPermitted() bool {
	norm, ok := NormalizeActionEffect(string(e))
	if !ok {
		return false
	}
	switch norm {
	case EffectNothing, EffectAgree, EffectMove, EffectSend, EffectRecord:
		return true
	case EffectRun, EffectDelete, EffectPay:
		return false
	default:
		return false
	}
}

// ApprovalOrigin identifies how an approval confirmation was obtained.
type ApprovalOrigin string

const (
	OriginPhysicalPointer ApprovalOrigin = "physical_pointer"
	OriginKeyboard        ApprovalOrigin = "keyboard"
	OriginVoice           ApprovalOrigin = "voice"
)

// IsValid reports whether o is a recognized approval origin.
func (o ApprovalOrigin) IsValid() bool {
	switch o {
	case OriginPhysicalPointer, OriginKeyboard, OriginVoice:
		return true
	default:
		return false
	}
}

// NumberClickSpec describes one numbered accessibility overlay target (NUM-1..NUM-5).
type NumberClickSpec struct {
	Number   int    `json:"number"`
	Label    string `json:"label"`
	Role     string `json:"role,omitempty"`
	Bounds   Rect   `json:"bounds"`
	WindowID string `json:"window_id,omitempty"`
	AppID    string `json:"app_id,omitempty"`
	PID      int    `json:"pid,omitempty"`
}
