package service

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"strings"
)

// BrowserSessionGeili contains a one-way digest of a host-only browser cookie.
// Only an authenticated token-pair issuance can commit a new cookie to the response.
type BrowserSessionGeili struct {
	Presented string
	Prepare   func(renew bool) (digest string, commit func())
}

type browserContextKeyGeili struct{}

func WithBrowserSessionGeili(ctx context.Context, browser BrowserSessionGeili) context.Context {
	return context.WithValue(ctx, browserContextKeyGeili{}, browser)
}

func browserHashGeili(ctx context.Context, family, digest string) string {
	b := SessionBindingFromContext(ctx)
	if family == "" || b == nil || strings.TrimSpace(b.UserAgent) == "" || b.IP == "" || len(digest) != 64 {
		return ""
	}
	h := sha256.Sum256([]byte("geili-browser-v1\x00" + family + "\x00" + digest + "\x00" + b.UserAgent))
	return hex.EncodeToString(h[:])
}

// MatchesBrowserGeili is considered only after normal authentication. A network
// change requires the same browser, session family and ordinary account role.
func MatchesBrowserGeili(ctx context.Context, role, family, expected string) bool {
	if role != RoleUser || expected == "" || ctx == nil {
		return false
	}
	browser, _ := ctx.Value(browserContextKeyGeili{}).(BrowserSessionGeili)
	got := browserHashGeili(ctx, family, browser.Presented)
	return got != "" && subtle.ConstantTimeCompare([]byte(got), []byte(expected)) == 1
}

func (s *AuthService) prepareBrowserGeili(ctx context.Context, role, family, previous string) (string, func()) {
	if role != RoleUser || ctx == nil {
		return "", nil
	}
	browser, _ := ctx.Value(browserContextKeyGeili{}).(BrowserSessionGeili)
	// A refresh from the original network without the browser cookie may use
	// the previous strict IP/UA policy. It must never register a different cookie.
	if browser.Prepare == nil || (previous != "" && !MatchesBrowserGeili(ctx, role, family, previous)) {
		return previous, nil
	}
	if previous == "" && (s.settingService == nil || !s.settingService.IsSessionBindingEnabled(ctx)) {
		return "", nil
	}
	digest, commit := browser.Prepare(previous != "")
	bound := browserHashGeili(ctx, family, digest)
	if bound == "" || commit == nil {
		return previous, nil
	}
	return bound, commit
}
