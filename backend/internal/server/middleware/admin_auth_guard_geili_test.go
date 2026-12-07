//go:build unit

package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/adminaccess"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestAdminAPIKeyBlockedOnHighRiskEndpointsGeili(t *testing.T) {
	gin.SetMode(gin.TestMode)

	cfg := &config.Config{JWT: config.JWTConfig{Secret: "test-secret", ExpireHour: 1}}
	authService := service.NewAuthService(nil, nil, nil, nil, cfg, nil, nil, nil, nil, nil, nil, nil, nil)
	admin := &service.User{
		ID:           1,
		Email:        "admin@example.com",
		Role:         service.RoleAdmin,
		Status:       service.StatusActive,
		TokenVersion: 1,
		Concurrency:  1,
	}
	userService := service.NewUserService(&guardStubUserRepo{
		stubUserRepo: stubUserRepo{
			getByID: func(ctx context.Context, id int64) (*service.User, error) {
				clone := *admin
				return &clone, nil
			},
		},
		firstAdmin: admin,
	}, nil, nil, nil)

	settingRepo := &guardStubSettingRepo{values: map[string]string{"admin_api_key": "admin-secret-key"}}
	settingService := service.NewSettingService(settingRepo, cfg)
	scopedRepo := &guardStubScopedRepo{}
	settingService.SetScopedAdminKeyRepository(scopedRepo)
	scopedFullKey, _, err := settingService.CreateScopedAdminKey(context.Background(), service.ScopedAdminKeyInput{
		Name:              "full-machine",
		Enabled:           true,
		ConfirmFullAccess: true,
		Policy:            adminaccess.Policy{FullAccess: true},
	}, 1)
	require.NoError(t, err)

	jwtToken, err := authService.GenerateToken(context.Background(), admin)
	require.NoError(t, err)

	router := gin.New()
	router.Use(gin.HandlerFunc(NewAdminAuthMiddleware(authService, userService, settingService, nil)))
	okHandler := func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"ok": true}) }
	router.GET("/api/v1/admin/accounts/data", okHandler)
	router.GET("/api/v1/admin/proxies/data", okHandler)
	router.GET("/api/v1/admin/backups/:id/download-url", okHandler)
	router.POST("/api/v1/admin/backups/:id/restore", okHandler)
	router.POST("/api/v1/admin/system/restart", okHandler)
	router.POST("/api/v1/admin/plugins/upload", okHandler)
	router.POST("/api/v1/admin/plugins/:id/enable", okHandler)
	router.POST("/api/v1/admin/plugins/:id/disable", okHandler)
	router.DELETE("/api/v1/admin/plugins/:id", okHandler)
	router.PUT("/api/v1/admin/plugins/:id/config", okHandler)
	router.POST("/api/v1/admin/plugins/:id/test", okHandler)
	router.GET("/api/v1/admin/dashboard/stats", okHandler)

	blockedCases := []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/v1/admin/accounts/data"},
		{http.MethodGet, "/api/v1/admin/proxies/data"},
		{http.MethodGet, "/api/v1/admin/backups/b1/download-url"},
		{http.MethodPost, "/api/v1/admin/backups/b1/restore"},
		{http.MethodPost, "/api/v1/admin/system/restart"},
		{http.MethodPost, "/api/v1/admin/plugins/upload"},
		{http.MethodPost, "/api/v1/admin/plugins/p1/enable"},
		{http.MethodPost, "/api/v1/admin/plugins/p1/disable"},
		{http.MethodDelete, "/api/v1/admin/plugins/p1"},
		{http.MethodPut, "/api/v1/admin/plugins/p1/config"},
		{http.MethodPost, "/api/v1/admin/plugins/p1/test"},
	}

	for _, tc := range blockedCases {
		t.Run("legacy_admin_key_blocked_"+tc.method+"_"+tc.path, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, nil)
			req.Header.Set("x-api-key", "admin-secret-key")
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			require.Equal(t, http.StatusForbidden, w.Code)
		})
		t.Run("scoped_full_key_blocked_"+tc.method+"_"+tc.path, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, nil)
			req.Header.Set("x-api-key", scopedFullKey)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			require.Equal(t, http.StatusForbidden, w.Code)
		})
		t.Run("jwt_admin_allowed_"+tc.method+"_"+tc.path, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, nil)
			req.Header.Set("Authorization", "Bearer "+jwtToken)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			require.Equal(t, http.StatusOK, w.Code)
		})
	}

	// Regular admin endpoint continues working for both legacy and scoped keys.
	for name, key := range map[string]string{"legacy": "admin-secret-key", "scoped": scopedFullKey} {
		t.Run("regular_endpoint_allowed_"+name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/dashboard/stats", nil)
			req.Header.Set("x-api-key", key)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			require.Equal(t, http.StatusOK, w.Code)
		})
	}
}

type guardStubSettingRepo struct {
	values map[string]string
}

func (r *guardStubSettingRepo) Get(ctx context.Context, key string) (*service.Setting, error) {
	v, ok := r.values[key]
	if !ok {
		return nil, service.ErrSettingNotFound
	}
	return &service.Setting{Key: key, Value: v}, nil
}
func (r *guardStubSettingRepo) GetValue(ctx context.Context, key string) (string, error) {
	v, ok := r.values[key]
	if !ok {
		return "", service.ErrSettingNotFound
	}
	return v, nil
}
func (r *guardStubSettingRepo) Set(ctx context.Context, key, value string) error {
	r.values[key] = value
	return nil
}
func (r *guardStubSettingRepo) GetMultiple(ctx context.Context, keys []string) (map[string]string, error) {
	out := map[string]string{}
	for _, k := range keys {
		if v, ok := r.values[k]; ok {
			out[k] = v
		}
	}
	return out, nil
}
func (r *guardStubSettingRepo) SetMultiple(ctx context.Context, settings map[string]string) error {
	for k, v := range settings {
		r.values[k] = v
	}
	return nil
}
func (r *guardStubSettingRepo) GetAll(ctx context.Context) (map[string]string, error) {
	return r.values, nil
}
func (r *guardStubSettingRepo) Delete(ctx context.Context, key string) error {
	delete(r.values, key)
	return nil
}

type guardStubScopedRepo struct {
	items map[string]*service.ScopedAdminKey
}

func (r *guardStubScopedRepo) ListScopedAdminKeys(ctx context.Context) ([]*service.ScopedAdminKey, error) {
	return nil, nil
}
func (r *guardStubScopedRepo) GetScopedAdminKey(ctx context.Context, id string) (*service.ScopedAdminKey, error) {
	k, ok := r.items[id]
	if !ok {
		return nil, service.ErrScopedAdminKeyNotFound
	}
	cp := *k
	return &cp, nil
}
func (r *guardStubScopedRepo) InsertScopedAdminKey(ctx context.Context, k *service.ScopedAdminKey) error {
	if r.items == nil {
		r.items = map[string]*service.ScopedAdminKey{}
	}
	cp := *k
	r.items[k.ID] = &cp
	return nil
}
func (r *guardStubScopedRepo) UpdateScopedAdminKey(ctx context.Context, k *service.ScopedAdminKey) error {
	return nil
}
func (r *guardStubScopedRepo) RotateScopedAdminKeyHash(ctx context.Context, id, expectedHash, hash string, at time.Time) error {
	return nil
}
func (r *guardStubScopedRepo) TouchScopedAdminKey(ctx context.Context, id, expectedHash string, expectedUpdatedAt time.Time, ip string, now time.Time) error {
	return nil
}
func (r *guardStubScopedRepo) RevokeScopedAdminKey(ctx context.Context, id string, now time.Time) error {
	return nil
}
func (r *guardStubScopedRepo) DeleteScopedAdminKeyRecord(ctx context.Context, id string, now time.Time) error {
	return nil
}

type guardStubUserRepo struct {
	stubUserRepo
	firstAdmin *service.User
}

func (r *guardStubUserRepo) GetFirstAdmin(ctx context.Context) (*service.User, error) {
	clone := *r.firstAdmin
	return &clone, nil
}
