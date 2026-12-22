package config

import (
	"errors"
	"slices"
	"testing"
)

func TestValidateCustomServerURL(t *testing.T) {
	cases := []struct {
		raw      string
		wantWarn bool
		wantErr  bool
	}{
		{"https://api.example.com/v1/", false, false},
		{"http://localhost:11434/v1", false, false},
		{"http://127.0.0.1:8080/v1", false, false},
		{"http://[::1]:8000/v1", false, false},
		{"http://192.168.1.25:11434/v1", true, false},
		{"http://10.0.0.5:8080/v1", true, false},
		{"http://172.16.10.2:1234/v1", true, false},
		{"http://[fd12:3456::1]:8080/v1", true, false},
		{"http://studio.local:8080/v1", true, false},
		{"http://example.com/v1", false, true},
		{"http://8.8.8.8:8080/v1", false, true},
		{"http://169.254.169.254/latest/meta-data", false, true},
		{"http://[fd00:ec2::254]/latest/meta-data", false, true},
		{"ftp://localhost:21/v1", false, true},
		{"https://user:pass@example.com/v1", false, true},
		{"https://example.com/v1?key=1", false, true},
	}

	for _, tc := range cases {
		got, warn, err := ValidateCustomServerURL(tc.raw)
		if tc.wantErr {
			if err == nil || !errors.Is(err, ErrDisallowedEndpoint) {
				t.Fatalf("ValidateCustomServerURL(%q) expected ErrDisallowedEndpoint, got url=%q warn=%v err=%v", tc.raw, got, warn, err)
			}
			continue
		}
		if err != nil {
			t.Fatalf("ValidateCustomServerURL(%q) unexpected err=%v", tc.raw, err)
		}
		if warn != tc.wantWarn {
			t.Fatalf("ValidateCustomServerURL(%q) warn=%v want=%v", tc.raw, warn, tc.wantWarn)
		}
	}
}

func TestDetectAPIKeyProvider(t *testing.T) {
	if d := DetectAPIKeyProvider("  AIzaSyTestKey\n"); !d.Recognized || d.Provider != PlatformGemini || d.Ambiguous {
		t.Fatalf("AIza detection mismatch: %+v", d)
	}
	if d := DetectAPIKeyProvider("sk-or-v1-test"); !d.Recognized || d.Provider != PlatformOpenRouter {
		t.Fatalf("sk-or-v1 detection mismatch: %+v", d)
	}
	if d := DetectAPIKeyProvider("vck_test123"); !d.Recognized || d.Provider != PlatformVercel {
		t.Fatalf("vck_ detection mismatch: %+v", d)
	}
	if d := DetectAPIKeyProvider("sk-proj-test123"); !d.Recognized || d.Provider != PlatformOpenAI {
		t.Fatalf("sk-proj detection mismatch: %+v", d)
	}
	if d := DetectAPIKeyProvider("ark-test123"); !d.Recognized || d.Provider != PlatformDoubao {
		t.Fatalf("ark- detection mismatch: %+v", d)
	}
	d := DetectAPIKeyProvider("sk-generic-123456")
	if d.Recognized || !d.Ambiguous {
		t.Fatalf("generic sk- should be ambiguous: %+v", d)
	}
	for _, want := range []PlatformID{PlatformOpenAI, PlatformDeepSeek, PlatformBailian, PlatformSiliconFlow, PlatformOpenCodeGo, PlatformTrustedRouter} {
		if !slices.Contains(d.AmbiguousCandidates, want) {
			t.Fatalf("generic sk- missing candidate %q in %v", want, d.AmbiguousCandidates)
		}
	}
}

func TestApplyAISwitchSafetyResets(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Execution.ApprovalTier = ApprovalPolicyFullAuto
	cfg.UI.ShareButtonNames = true

	ApplyAISwitchSafetyResets(&cfg)
	if cfg.Execution.ApprovalTier != ApprovalPolicyRelaxedSafe {
		t.Fatalf("expected ApprovalTier reset to relaxed_safe, got %q", cfg.Execution.ApprovalTier)
	}
	if cfg.UI.ShareButtonNames {
		t.Fatal("expected ShareButtonNames reset to false")
	}

	// Standard/Strict must not be downgraded.
	cfg.Execution.ApprovalTier = ApprovalPolicyStrict
	ApplyAISwitchSafetyResets(&cfg)
	if cfg.Execution.ApprovalTier != ApprovalPolicyStrict {
		t.Fatalf("strict tier must be preserved, got %q", cfg.Execution.ApprovalTier)
	}
}

func TestMaxCustomInstructionsRaisedTo3000(t *testing.T) {
	if MaxCustomInstructionsRunes != 3000 {
		t.Fatalf("MaxCustomInstructionsRunes = %d, want 3000", MaxCustomInstructionsRunes)
	}
}
