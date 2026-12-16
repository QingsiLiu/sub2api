package handler

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

var walletFlowID = regexp.MustCompile("^[a-f0-9]{64}$")

func walletOrigin(name string) string {
	raw := os.Getenv(name)
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || raw != u.Scheme+"://"+u.Host {
		return ""
	}
	if u.Scheme == "https" || u.Scheme == "http" && (u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1") {
		return raw
	}
	return ""
}
func WalletEnabledGeili() bool {
	return len(os.Getenv("GEILI_MIGRATION_SECRET")) >= 32 && walletOrigin("GEILI_NEW_ORIGIN") != "" && walletOrigin("GEILI_OLD_ORIGIN") != "" && walletOrigin("GEILI_OLD_ORIGIN") != walletOrigin("GEILI_NEW_ORIGIN")
}

// WalletPeerGeili accepts signed, short-lived requests only from New API.
// Do not expose a bearer API key or user credentials to either browser.
func (h *AuthHandler) WalletPeerGeili(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	stamp := c.GetHeader("X-Geili-Time")
	ts, err := strconv.ParseInt(stamp, 10, 64)
	if err != nil || ts < time.Now().Unix()-60 || ts > time.Now().Unix()+60 || !WalletEnabledGeili() {
		c.AbortWithStatus(403)
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, 4096))
	mac := hmac.New(sha256.New, []byte(os.Getenv("GEILI_MIGRATION_SECRET")))
	mac.Write([]byte("geili-wallet-v1:" + stamp + ":"))
	mac.Write(body)
	sig, _ := hex.DecodeString(c.GetHeader("X-Geili-Signature"))
	if err != nil || !hmac.Equal(sig, mac.Sum(nil)) {
		c.AbortWithStatus(403)
		return
	}
	var cmd service.WalletCommand
	if json.Unmarshal(body, &cmd) != nil || !walletFlowID.MatchString(cmd.Flow) {
		c.AbortWithStatus(400)
		return
	}
	switch cmd.Action {
	case "open", "exchange", "reserve", "commit", "release":
	default:
		c.AbortWithStatus(400)
		return
	}
	data, err := h.userService.WalletHandoff(c.Request.Context(), cmd)
	if errors.Is(err, service.ErrWalletConflict) {
		c.Status(409)
		return
	}
	if err != nil {
		c.Status(503)
		return
	}
	if cmd.Action != "exchange" {
		data = service.WalletResult{}
	}
	c.JSON(200, data)
}

func (h *AuthHandler) WalletConsentGeili(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	subject, ok := middleware2.GetAuthSubjectFromContext(c)
	if !ok || !WalletEnabledGeili() || c.GetHeader("Origin") != walletOrigin("GEILI_OLD_ORIGIN") || c.ContentType() != "application/json" {
		c.AbortWithStatus(403)
		return
	}
	var in struct{ Flow, Proof string }
	if json.NewDecoder(http.MaxBytesReader(c.Writer, c.Request.Body, 2048)).Decode(&in) != nil || !walletFlowID.MatchString(in.Flow) {
		c.Status(400)
		return
	}
	action := c.Param("operation")
	if action != "approve" && action != "preview" {
		c.Status(404)
		return
	}
	out, err := h.userService.WalletHandoff(c.Request.Context(), service.WalletCommand{Action: action, Flow: in.Flow, Proof: in.Proof, UserID: subject.UserID})
	if err != nil {
		c.Status(409)
		return
	}
	if action == "approve" {
		response.Success(c, gin.H{"callback": walletOrigin("GEILI_NEW_ORIGIN") + "/geili-transfer#flow=" + in.Flow + "&code=" + out.Code})
		return
	}
	response.Success(c, gin.H{"email": out.Email, "balance": out.Amount, "target": out.Target, "target_balance": out.TargetBalance, "proof": out.Proof, "cancel": walletOrigin("GEILI_NEW_ORIGIN") + "/"})
}
