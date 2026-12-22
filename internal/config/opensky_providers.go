package config

import (
	"fmt"
	"net/netip"
	"net/url"
	"strings"
)

// Additional Opensky 0.9.9 API-key provider identifiers recognized during Setup 4A
// without changing the 11-item PlatformCatalog() registry length.
const (
	PlatformVercel        PlatformID = "vercel"
	PlatformTrustedRouter PlatformID = "trustedrouter"
)

// APIKeyDetection describes the purely local (zero-network) result of inspecting a pasted API key.
// Never echoes secret material beyond public prefix categories.
type APIKeyDetection struct {
	Recognized          bool
	Provider            PlatformID
	DisplayName         string
	DefaultModel        string
	LiveModel           string
	DataRecipient       string
	Ambiguous           bool
	AmbiguousCandidates []PlatformID
	PrivacyNotice       string
}

// ValidateCustomServerURL implements Opensky AI-8 custom OpenAI-compatible server URL policy:
//   - https:// is permitted for any valid host (isInsecurePrivateHTTP=false).
//   - http:// is permitted ONLY for loopback (localhost, 127.0.0.0/8, ::1 -> isInsecurePrivateHTTP=false),
//     RFC1918 / RFC4193 private LAN IP literals (10/8, 172.16/12, 192.168/16, fc00::/7 excluding
//     cloud IMDS fd00:ec2::/32 and link-local fe80::/10), and .local mDNS hostnames
//     (returning isInsecurePrivateHTTP=true so the UI displays an amber warning).
//   - Public-domain / public-IP plaintext http:// is rejected fail-closed.
func ValidateCustomServerURL(raw string) (normalized string, isInsecurePrivateHTTP bool, err error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", false, fmt.Errorf("%w: server URL is required", ErrDisallowedEndpoint)
	}
	if len(trimmed) > maxCustomURLLen {
		return "", false, fmt.Errorf("%w: server URL exceeds %d bytes", ErrDisallowedEndpoint, maxCustomURLLen)
	}
	for _, r := range trimmed {
		if r < 0x20 || r == 0x7f || r == '\n' || r == '\r' || r == '\t' {
			return "", false, fmt.Errorf("%w: server URL contains control characters", ErrDisallowedEndpoint)
		}
	}
	u, err := url.Parse(trimmed)
	if err != nil {
		return "", false, fmt.Errorf("%w: malformed server URL", ErrDisallowedEndpoint)
	}
	if u.User != nil {
		return "", false, fmt.Errorf("%w: server URL userinfo credentials forbidden", ErrDisallowedEndpoint)
	}
	if u.ForceQuery || u.RawQuery != "" || u.Fragment != "" {
		return "", false, fmt.Errorf("%w: server URL must not contain query or fragment", ErrDisallowedEndpoint)
	}
	host := strings.ToLower(strings.TrimSpace(u.Hostname()))
	if host == "" {
		return "", false, fmt.Errorf("%w: server URL host is required", ErrDisallowedEndpoint)
	}
	u.Scheme = strings.ToLower(u.Scheme)
	u.Path = strings.TrimRight(u.Path, "/")

	switch u.Scheme {
	case "https":
		return u.String(), false, nil
	case "http":
		if IsLoopbackHost(host) {
			return u.String(), false, nil
		}
		if isPrivateLANIP(host) || isLocalMDNSHost(host) {
			return u.String(), true, nil
		}
		return "", false, fmt.Errorf("%w: plain http:// is allowed only for loopback, private LAN IPs, or .local hosts; use https:// for public endpoints", ErrDisallowedEndpoint)
	default:
		return "", false, fmt.Errorf("%w: server URL scheme must be https (or http for local/private hosts)", ErrDisallowedEndpoint)
	}
}

func isPrivateLANIP(host string) bool {
	addr, err := netip.ParseAddr(host)
	if err != nil || addr.Zone() != "" || addr.Is4In6() {
		return false
	}
	if ipv6AWSIMDSNet.Contains(addr) || ipv6LinkLocalNet.Contains(addr) || addr.IsLinkLocalUnicast() || addr.IsLinkLocalMulticast() {
		return false
	}
	return rfc1918Net10.Contains(addr) ||
		rfc1918Net172.Contains(addr) ||
		rfc1918Net192.Contains(addr) ||
		ipv6ULANet.Contains(addr)
}

func isLocalMDNSHost(host string) bool {
	h := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(host)), ".")
	if !strings.HasSuffix(h, ".local") {
		return false
	}
	prefix := strings.TrimSuffix(h, ".local")
	if prefix == "" || strings.HasPrefix(prefix, ".") || strings.HasSuffix(prefix, ".") {
		return false
	}
	for _, label := range strings.Split(prefix, ".") {
		if ValidateWorkspaceDNSLabel(label) != nil {
			return false
		}
	}
	return true
}

// DetectAPIKeyProvider inspects a pasted API key locally (zero network I/O, never echoing raw key material)
// to auto-identify unambiguous vendor prefixes and flag ambiguous generic "sk-" keys for Setup's
// `key-which` single-click disambiguation (4A).
func DetectAPIKeyProvider(rawKey string) APIKeyDetection {
	k := strings.TrimSpace(rawKey)
	if k == "" {
		return APIKeyDetection{}
	}
	switch {
	case strings.HasPrefix(k, "AIza"):
		return APIKeyDetection{
			Recognized:    true,
			Provider:      PlatformGemini,
			DisplayName:   "Google",
			DefaultModel:  "gemini-4-live",
			LiveModel:     "gemini-4-live",
			DataRecipient: "Google",
			PrivacyNotice: "Your voice and screen go to Google when you ask a question.",
		}
	case strings.HasPrefix(k, "sk-or-v1-"), strings.HasPrefix(k, "sk-or-"):
		return APIKeyDetection{
			Recognized:    true,
			Provider:      PlatformOpenRouter,
			DisplayName:   "OpenRouter",
			DefaultModel:  "gpt-6.1-terra",
			LiveModel:     "gemini-3.8-live",
			DataRecipient: "OpenRouter",
			PrivacyNotice: "Requests go through OpenRouter to the selected model provider.",
		}
	case strings.HasPrefix(k, "vck_"):
		return APIKeyDetection{
			Recognized:    true,
			Provider:      PlatformVercel,
			DisplayName:   "Vercel AI Gateway",
			DefaultModel:  "gpt-6.1-terra",
			DataRecipient: "Vercel AI Gateway",
			PrivacyNotice: "Requests go through Vercel AI Gateway to the selected model provider.",
		}
	case strings.HasPrefix(k, "sk-proj-"), strings.HasPrefix(k, "sk-svcacct-"):
		return APIKeyDetection{
			Recognized:    true,
			Provider:      PlatformOpenAI,
			DisplayName:   "OpenAI",
			DefaultModel:  "gpt-6.1-terra",
			LiveModel:     "gpt-realtime-2.1",
			DataRecipient: "OpenAI",
			PrivacyNotice: "Requests go to OpenAI. Speech stays on this computer unless live conversation is on.",
		}
	case strings.HasPrefix(k, "ark-"):
		return APIKeyDetection{
			Recognized:    true,
			Provider:      PlatformDoubao,
			DisplayName:   "Volcengine Doubao",
			DefaultModel:  DefaultDoubaoModel,
			DataRecipient: "Volcengine",
			PrivacyNotice: "Requests go to Volcengine.",
		}
	case strings.HasPrefix(k, "sk-sp-"):
		return APIKeyDetection{
			Recognized:    true,
			Provider:      PlatformBailian,
			DisplayName:   "Alibaba Cloud Bailian",
			DefaultModel:  DefaultQwenModel,
			DataRecipient: "Alibaba Cloud",
			PrivacyNotice: "Coding Plan key detected (sk-sp-). Standard Bailian keys are required for Realtime.",
		}
	case strings.HasPrefix(k, "sk-"):
		return APIKeyDetection{
			Recognized: false,
			Ambiguous:  true,
			AmbiguousCandidates: []PlatformID{
				PlatformOpenAI,
				PlatformDeepSeek,
				PlatformBailian,
				PlatformSiliconFlow,
				PlatformOpenCodeGo,
				PlatformTrustedRouter,
			},
			PrivacyNotice: "Several services use keys starting with sk-. Choose which service issued this key.",
		}
	default:
		return APIKeyDetection{}
	}
}

// ApplyAISwitchSafetyResets implements Opensky AI-6 + SET rules whenever the user switches AI provider:
//   - Resets Execution.ApprovalTier from ApprovalPolicyFullAuto ("Never") back to ApprovalPolicyRelaxedSafe ("Only when it matters").
//   - Resets UI.ShareButtonNames back to false so button names are never silently sent to a new provider.
func ApplyAISwitchSafetyResets(cfg *Config) {
	if cfg == nil {
		return
	}
	if cfg.Execution.ApprovalTier == ApprovalPolicyFullAuto {
		cfg.Execution.ApprovalTier = ApprovalPolicyRelaxedSafe
	}
	cfg.UI.ShareButtonNames = false
}
