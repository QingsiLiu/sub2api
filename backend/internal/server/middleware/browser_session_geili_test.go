//go:build unit

package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/repository"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/alicebob/miniredis/v2"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

// Use only locally generated fixtures, an in-process HTTP router and ephemeral Redis.
func TestBrowserSessionGeili(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, tc := range []struct {
		name, role, variant string
		allowed             bool
	}{
		{"same browser after network change", service.RoleUser, "move", true},
		{"HTTPS terminated at proxy", service.RoleUser, "proxy", true},
		{"no enrollment over HTTP", service.RoleUser, "http", false},
		{"no enrollment on cross-site form", service.RoleUser, "cross", false},
		{"binding disabled", service.RoleUser, "disabled", true},
		{"other browser", service.RoleUser, "other", false},
		{"browser not verified", service.RoleUser, "missing", false},
		{"original network without cookies", service.RoleUser, "original", true},
		{"changed browser identifier", service.RoleUser, "ua", false},
		{"legacy client", service.RoleUser, "legacy", false},
		{"admin remains strict", service.RoleAdmin, "move", false},
		{"supplier remains strict", service.RoleSupplier, "move", false},
		{"promotion remains strict", service.RoleUser, "promote", false},
		{"password changed", service.RoleUser, "password", false},
		{"account disabled", service.RoleUser, "inactive", false},
		{"session expired", service.RoleUser, "expired", false},
		{"legacy upgrade on original network", service.RoleUser, "upgrade", true},
		{"direct renewal with different browser", service.RoleUser, "refresh-other", false},
		{"explicit logout", service.RoleUser, "logout", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := &config.Config{JWT: config.JWTConfig{Secret: "local-only-browser-session-fixture", AccessTokenExpireMinutes: 60, RefreshTokenExpireDays: 30}}
			if tc.variant == "expired" {
				cfg.JWT.ExpireHour = -1
				cfg.JWT.AccessTokenExpireMinutes = 0
			}
			user := &service.User{ID: 42, Role: tc.role, TokenVersionResolved: true, Status: service.StatusActive}
			repo := &stubJWTUserRepo{users: map[int64]*service.User{42: user}}
			db := miniredis.RunT(t)
			client := redis.NewClient(&redis.Options{Addr: db.Addr()})
			t.Cleanup(func() { require.NoError(t, client.Close()) })
			enabled := "true"
			if tc.variant == "disabled" {
				enabled = "false"
			}
			settings := service.NewSettingService(fakeSettingRepo{values: map[string]string{service.SettingKeySessionBindingEnabled: enabled}}, cfg)
			auth := service.NewAuthService(nil, repo, nil, repository.NewRefreshTokenCache(client), cfg, settings, nil, nil, nil, nil, nil, nil, nil)
			engine := gin.New()
			require.NoError(t, engine.SetTrustedProxies(nil))
			engine.Use(SessionBindingContext(cfg))
			var pair *service.TokenPair
			var renewErr error
			engine.POST("/api/v1/auth/login", func(c *gin.Context) {
				var err error
				pair, err = auth.GenerateTokenPair(c.Request.Context(), user, "")
				require.NoError(t, err)
				c.Status(200)
			})
			engine.POST("/api/v1/auth/refresh", func(c *gin.Context) {
				p, err := auth.RefreshTokenPair(c.Request.Context(), pair.RefreshToken)
				renewErr = err
				if err != nil {
					c.Status(401)
					return
				}
				pair = &p.TokenPair
				c.Status(200)
			})
			engine.POST("/api/v1/auth/logout", func(c *gin.Context) {
				require.NoError(t, auth.RevokeRefreshToken(c.Request.Context(), pair.RefreshToken))
				c.Status(200)
			})
			engine.GET("/api/v1/auth/me", jwtAuth(auth, repo, nil, settings, nil), func(c *gin.Context) { c.Status(200) })
			var cookie *http.Cookie
			call := func(action, ip, ua string) *httptest.ResponseRecorder {
				method := "POST"
				if action == "me" {
					method = "GET"
				}
				req := httptest.NewRequest(method, "https://example.test/api/v1/auth/"+action, nil)
				req.RemoteAddr = ip + ":443"
				if action != "login" || (tc.variant != "legacy" && tc.variant != "upgrade") {
					req.Header.Set("Sec-Fetch-Site", "same-origin")
				}
				switch tc.variant {
				case "proxy":
					req.TLS = nil
					req.Header.Set("X-Forwarded-Proto", "https")
				case "http":
					req.TLS = nil
				case "cross":
					req.Header.Set("Sec-Fetch-Site", "cross-site")
				}
				req.Header.Set("User-Agent", ua)
				if cookie != nil {
					req.AddCookie(cookie)
				}
				if action == "me" {
					req.Header.Set("Authorization", "Bearer "+pair.AccessToken)
				}
				rec := httptest.NewRecorder()
				engine.ServeHTTP(rec, req)
				return rec
			}
			const initial = "192.0.2.21"
			ip, ua := "198.51.100.23", "browser-A"
			login := call("login", initial, ua)
			checkCookie := func(w *httptest.ResponseRecorder) {
				require.Equal(t, "no-store", w.Header().Get("Cache-Control"))
				jar := w.Result().Cookies()
				require.Len(t, jar, 1)
				cookie = jar[0]
				require.True(t, cookie.Secure && cookie.HttpOnly && cookie.SameSite == http.SameSiteLaxMode)
				require.Equal(t, browserCookieGeili, cookie.Name)
				require.Equal(t, "/", cookie.Path)
				require.Empty(t, cookie.Domain)
				require.Equal(t, 30*86400, cookie.MaxAge)
				require.NotEmpty(t, browserDigestGeili(cookie.Value))
			}
			switch tc.variant {
			case "legacy", "upgrade", "disabled", "cross", "http":
				require.Empty(t, login.Result().Cookies())
			default:
				if tc.role == service.RoleUser {
					checkCookie(login)
				} else {
					require.Empty(t, login.Result().Cookies())
				}
			}
			switch tc.variant {
			case "upgrade":
				checkCookie(call("refresh", initial, ua))
			case "missing":
				cookie = nil
			case "original":
				cookie = nil
				ip = initial
			case "other":
				cookie.Value = "malformed"
			case "ua":
				ua = "browser-B"
			case "promote":
				user.Role = service.RoleAdmin
			case "password":
				user.TokenVersion++
			case "inactive":
				user.Status = "disabled"
			case "logout":
				out := call("logout", initial, ua)
				require.Less(t, out.Result().Cookies()[0].MaxAge, 0)
				require.Equal(t, 401, call("refresh", ip, ua).Code)
				return
			case "refresh-other":
				cookie = nil
				require.Equal(t, 401, call("refresh", ip, ua).Code)
				require.ErrorIs(t, renewErr, service.ErrSessionBindingMismatch)
				return
			}
			result := call("me", ip, ua)
			if !tc.allowed {
				require.Equal(t, 401, result.Code)
				if tc.variant != "expired" {
					require.Equal(t, 401, call("refresh", ip, ua).Code)
				}
				return
			}
			require.Equal(t, 200, result.Code)
			original := pair.RefreshToken
			renew := call("refresh", ip, ua)
			require.NoError(t, renewErr)
			require.Equal(t, 200, renew.Code)
			if cookie != nil {
				checkCookie(renew)
			} else {
				require.Empty(t, renew.Result().Cookies())
			}
			require.NotEqual(t, original, pair.RefreshToken)
			require.Equal(t, 200, call("me", ip, ua).Code)
			if cookie != nil {
				require.Equal(t, 200, call("me", "203.0.113.12", ua).Code)
			}
			_, err := auth.RefreshTokenPair(t.Context(), original)
			require.ErrorIs(t, err, service.ErrRefreshTokenInvalid)
		})
	}
}
