package domain

import "testing"

func TestActionEffectOrderingAndVoicePolicy(t *testing.T) {
	order := []ActionEffect{
		EffectNothing, EffectAgree, EffectMove, EffectSend, EffectRecord, EffectRun, EffectDelete, EffectPay,
	}
	for i, eff := range order {
		if !eff.IsValid() || eff.Rank() != i {
			t.Fatalf("effect %q: valid=%v rank=%d want %d", eff, eff.IsValid(), eff.Rank(), i)
		}
		if got, ok := NormalizeActionEffect("  " + string(eff) + "  "); !ok || got != eff {
			t.Fatalf("NormalizeActionEffect(%q) = (%q, %v)", eff, got, ok)
		}
	}
	if EscalateEffect(EffectSend, EffectPay) != EffectPay || EscalateEffect(EffectDelete, EffectMove) != EffectDelete {
		t.Fatal("EscalateEffect must be monotonic")
	}
	if !EffectSend.VoiceAllowPermitted() || !EffectRecord.VoiceAllowPermitted() || !EffectMove.VoiceAllowPermitted() || !EffectAgree.VoiceAllowPermitted() {
		t.Fatal("low/medium effects should permit local voice Allow")
	}
	if EffectRun.VoiceAllowPermitted() || EffectDelete.VoiceAllowPermitted() || EffectPay.VoiceAllowPermitted() || ActionEffect("unknown").VoiceAllowPermitted() {
		t.Fatal("high-risk and unknown effects must forbid voice Allow")
	}
	if !OriginPhysicalPointer.IsValid() || !OriginKeyboard.IsValid() || !OriginVoice.IsValid() || ApprovalOrigin("auto").IsValid() {
		t.Fatal("ApprovalOrigin.IsValid mismatch")
	}
}
