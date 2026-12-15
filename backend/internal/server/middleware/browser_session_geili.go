package middleware

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	cache "github.com/patrickmn/go-cache"
)

const browserCookieGeili = "__Host-geili-browser"

func browserDigestGeili(value string) string {
	if len(value) != 43 {
		return ""
	}
	raw, err := base64.RawURLEncoding.Strict().DecodeString(value)
	if err != nil || len(raw) != 32 {
		return ""
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func browserSessionGeili(c *gin.Context, days int) service.BrowserSessionGeili {
	r := c.Request
	var browser service.BrowserSessionGeili
	if r.TLS == nil && r.Header.Get("X-Forwarded-Proto") != "https" {
		return browser
	}
	var value string
	if cookie, err := r.Cookie(browserCookieGeili); err == nil {
		value = cookie.Value
		browser.Presented = browserDigestGeili(value)
	}
	if !strings.HasPrefix(r.URL.Path, "/api/v1/auth/") {
		return browser
	}
	setCookie := func(v string, age int) {
		c.Header("Cache-Control", "no-store")
		http.SetCookie(c.Writer, &http.Cookie{
			Name: browserCookieGeili, Value: v, Path: "/", MaxAge: age,
			Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode,
		})
	}
	if r.URL.Path == "/api/v1/auth/logout" && r.Method == http.MethodPost {
		if browser.Presented != "" && r.Header.Get("Sec-Fetch-Site") != "cross-site" {
			setCookie("", -1)
		}
		return browser
	}
	// Only same-site browser auth requests and top-level OAuth callbacks enroll.
	site := r.Header.Get("Sec-Fetch-Site")
	if site != "same-origin" && site != "same-site" && !(r.Header.Get("Sec-Fetch-Mode") == "navigate" && strings.HasPrefix(r.URL.Path, "/api/v1/auth/oauth/")) {
		return browser
	}
	if days <= 0 {
		return browser
	}
	browser.Prepare = func(renew bool) (string, func()) {
		v := value
		if !renew {
			var buf [32]byte
			if _, err := rand.Read(buf[:]); err != nil {
				return "", nil
			}
			v = base64.RawURLEncoding.EncodeToString(buf[:])
		}
		return browserDigestGeili(v), func() { setCookie(v, min(days, 30)*86400) }
	}
	return browser
}

// Bound repeated polling to one audit entry per account and network per 15 min.
var browserAuditGeili = cache.New(15*time.Minute, 5*time.Minute)

func recordBrowserMoveGeili(c *gin.Context, audit *service.AuditLogService, claims *service.JWTClaims, b *service.SessionBinding) {
	if audit == nil || browserAuditGeili.Add(strconv.FormatInt(claims.UserID, 10)+":"+b.IP, true, cache.DefaultExpiration) != nil {
		return
	}
	uid := claims.UserID
	audit.Record(&service.AuditLog{
		ActorUserID: &uid, ActorRole: claims.Role, AuthMethod: service.AuditAuthMethodJWT,
		Action: "auth.session_network.changed", Method: c.Request.Method, Path: c.FullPath(),
		ClientIP: b.IP, UserAgent: b.UserAgent, StatusCode: http.StatusOK,
	})
}
