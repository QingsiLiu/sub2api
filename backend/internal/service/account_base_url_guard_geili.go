package service

import (
	"context"
	"net/url"
	"strings"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

// ErrAccountBaseURLRequiresCredential prevents hijacking an account's upstream
// destination (e.g. changing base_url to an attacker-controlled collector) while
// silently reusing stored sensitive credentials via MergePreservingSensitiveCreds.
var ErrAccountBaseURLRequiresCredential = infraerrors.BadRequest(
	"ACCOUNT_BASE_URL_REQUIRES_CREDENTIAL",
	"changing base_url host on an account with stored credentials requires re-entering the credential",
)

type machineAdminAuthContextKeyGeili struct{}

// WithMachineAdminAuthGeili marks requests authenticated via machine admin API keys
// (legacy admin_api_key or scoped adm_sc_* keys) so service-layer guards can enforce
// stricter anti-exfiltration policies than interactive browser JWT sessions.
func WithMachineAdminAuthGeili(ctx context.Context) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, machineAdminAuthContextKeyGeili{}, true)
}

// IsMachineAdminAuthGeili reports whether ctx came from a machine admin API key.
func IsMachineAdminAuthGeili(ctx context.Context) bool {
	if ctx == nil {
		return false
	}
	v, _ := ctx.Value(machineAdminAuthContextKeyGeili{}).(bool)
	return v
}

var accountBaseURLCredentialFieldsGeili = []string{"base_url", "custom_base_url"}

// protectAccountBaseURLChangeGeili enforces that machine admin API keys cannot
// redirect an account's upstream URL origin while reusing stored sensitive
// credentials unless a replacement credential is supplied in the same update.
// Path-only changes on the same scheme/host/port and edits that do not change
// the destination host remain permitted.
func protectAccountBaseURLChangeGeili(ctx context.Context, existing, incoming map[string]any) error {
	if !IsMachineAdminAuthGeili(ctx) {
		return nil
	}
	if len(incoming) == 0 || len(existing) == 0 {
		return nil
	}
	heldSensitiveKeys := nonEmptySensitiveCredentialKeysGeili(existing)
	if len(heldSensitiveKeys) == 0 {
		return nil
	}
	if !hasAccountBaseURLOriginChangeGeili(existing, incoming) {
		return nil
	}
	for _, key := range heldSensitiveKeys {
		if hasNonEmptyCredentialValueGeili(incoming, key) {
			return nil
		}
	}
	return ErrAccountBaseURLRequiresCredential
}

// hasAccountBaseURLOriginChangeGeili reports whether incoming credentials introduce
// a new or different URL origin (scheme://host[:port]) in base_url, custom_base_url,
// or base_urls compared to existing credentials.
func hasAccountBaseURLOriginChangeGeili(existing, incoming map[string]any) bool {
	for _, field := range accountBaseURLCredentialFieldsGeili {
		rawIn, present := incoming[field]
		if !present {
			continue
		}
		inStr, ok := rawIn.(string)
		if !ok {
			return true
		}
		inTrim := strings.TrimSpace(inStr)
		if inTrim == "" {
			// Clearing a custom base_url falls back to the built-in provider default.
			continue
		}
		exStr, _ := existing[field].(string)
		if !sameURLOriginGeili(exStr, inTrim) {
			return true
		}
	}

	if rawInURLs, present := incoming["base_urls"]; present {
		inURLs, ok := extractStringSliceGeili(rawInURLs)
		if !ok {
			return true
		}
		if len(inURLs) > 0 {
			allowedOrigins := collectExistingURLOriginsGeili(existing)
			for _, u := range inURLs {
				trimmed := strings.TrimSpace(u)
				if trimmed == "" {
					continue
				}
				origin, ok := normalizeURLOriginGeili(trimmed)
				if !ok || !allowedOrigins[origin] {
					return true
				}
			}
		}
	}
	return false
}

func nonEmptySensitiveCredentialKeysGeili(creds map[string]any) []string {
	var held []string
	for _, key := range SensitiveCredentialKeys {
		if hasNonEmptyCredentialValueGeili(creds, key) {
			held = append(held, key)
		}
	}
	return held
}

func hasNonEmptyCredentialValueGeili(creds map[string]any, key string) bool {
	val, ok := creds[key]
	if !ok || val == nil {
		return false
	}
	switch v := val.(type) {
	case string:
		return strings.TrimSpace(v) != ""
	case map[string]any:
		return len(v) > 0
	case []any:
		return len(v) > 0
	default:
		return true
	}
}

func normalizeURLOriginGeili(raw string) (string, bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", false
	}
	u, err := url.Parse(trimmed)
	if err != nil || u.Scheme == "" || u.Hostname() == "" {
		return "", false
	}
	scheme := strings.ToLower(u.Scheme)
	host := strings.ToLower(u.Hostname())
	port := u.Port()
	if (scheme == "http" && port == "80") || (scheme == "https" && port == "443") {
		port = ""
	}
	if port != "" {
		return scheme + "://" + host + ":" + port, true
	}
	return scheme + "://" + host, true
}

func sameURLOriginGeili(existingRaw, incomingRaw string) bool {
	exOrigin, exOK := normalizeURLOriginGeili(existingRaw)
	inOrigin, inOK := normalizeURLOriginGeili(incomingRaw)
	if !exOK || !inOK {
		return false
	}
	return exOrigin == inOrigin
}

func extractStringSliceGeili(raw any) ([]string, bool) {
	if raw == nil {
		return nil, true
	}
	switch v := raw.(type) {
	case []string:
		return v, true
	case []any:
		out := make([]string, 0, len(v))
		for _, item := range v {
			s, ok := item.(string)
			if !ok {
				return nil, false
			}
			out = append(out, s)
		}
		return out, true
	default:
		return nil, false
	}
}

func collectExistingURLOriginsGeili(existing map[string]any) map[string]bool {
	origins := make(map[string]bool)
	for _, field := range accountBaseURLCredentialFieldsGeili {
		if s, ok := existing[field].(string); ok {
			if origin, valid := normalizeURLOriginGeili(s); valid {
				origins[origin] = true
			}
		}
	}
	if rawURLs, ok := existing["base_urls"]; ok {
		if urls, valid := extractStringSliceGeili(rawURLs); valid {
			for _, u := range urls {
				if origin, ok := normalizeURLOriginGeili(u); ok {
					origins[origin] = true
				}
			}
		}
	}
	return origins
}
