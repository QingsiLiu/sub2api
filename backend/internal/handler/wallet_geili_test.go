//go:build unit

package handler

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestGeiliPeerRejectsStaleOrUnsignedCommands(t *testing.T) {
	key := strings.Repeat("x", 32)
	t.Setenv("GEILI_MIGRATION_SECRET", key)
	t.Setenv("GEILI_OLD_ORIGIN", "https://old.example.org")
	t.Setenv("GEILI_NEW_ORIGIN", "https://new.example.org")
	require.True(t, WalletEnabledGeili())
	r := gin.New()
	h := new(AuthHandler)
	r.POST("/peer", h.WalletPeerGeili)
	r.POST("/consent", h.WalletConsentGeili)
	for _, tc := range []struct {
		path   string
		skew   int64
		key    string
		status int
	}{
		{"/peer", 0, "", 403}, {"/peer", 0, "invalid", 403}, {"/peer", -120, key, 403}, {"/peer", 120, key, 403},
		{"/peer", 0, key, 400},    // browser-only approval cannot be submitted by the peer
		{"/consent", 0, key, 403}, // peer credentials do not substitute for a signed-in user
	} {
		stamp := strconv.FormatInt(time.Now().Unix()+tc.skew, 10)
		body := `{"Action":"approve","Flow":"` + strings.Repeat("a", 64) + `"}`
		req := httptest.NewRequest("POST", tc.path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", "https://old.example.org")
		req.Header.Set("X-Geili-Time", stamp)
		if tc.key != "" {
			mac := hmac.New(sha256.New, []byte(tc.key))
			mac.Write([]byte("geili-wallet-v1:" + stamp + ":" + body))
			req.Header.Set("X-Geili-Signature", hex.EncodeToString(mac.Sum(nil)))
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		require.Equal(t, tc.status, w.Code)
		require.Equal(t, "no-store", w.Header().Get("Cache-Control"))
	}
	for _, bad := range []string{"http://old.example.org", "https://new.example.org", "https://old.example.org/path", "https://old.example.org?redirect=x", ""} {
		t.Setenv("GEILI_OLD_ORIGIN", bad)
		require.False(t, WalletEnabledGeili())
	}
}
