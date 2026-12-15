//go:build unit

package admin

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestMachineAdminKeyMasksUserAndGroupAPIKeysGeili(t *testing.T) {
	gin.SetMode(gin.TestMode)

	stub := &stubAdminService{
		apiKeys: []service.APIKey{
			{ID: 4713, UserID: 245, Name: "prod-key", Key: "sk-4629abcdef12345678ac8", Status: service.StatusActive},
			{ID: 4714, UserID: 245, Name: "short-key", Key: "sk-short", Status: service.StatusActive},
		},
	}
	userHandler := NewUserHandler(stub, nil, nil, nil, nil, nil, nil)
	groupHandler := NewGroupHandler(stub, nil, nil)

	t.Run("machine_admin_key_gets_masked_user_api_keys", func(t *testing.T) {
		r := gin.New()
		r.Use(func(c *gin.Context) {
			c.Request = c.Request.WithContext(service.WithMachineAdminAuthGeili(c.Request.Context()))
			c.Next()
		})
		r.GET("/api/v1/admin/users/:id/api-keys", userHandler.GetUserAPIKeys)
		r.GET("/api/v1/admin/groups/:id/api-keys", groupHandler.GetGroupAPIKeys)

		for _, path := range []string{"/api/v1/admin/users/245/api-keys", "/api/v1/admin/groups/4/api-keys"} {
			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
			require.Equal(t, http.StatusOK, w.Code, path)
			require.NotContains(t, w.Body.String(), "sk-4629abcdef12345678ac8", path)
			require.Contains(t, w.Body.String(), "sk-***...8ac8", path)
			require.Contains(t, w.Body.String(), `"***"`, path)
		}
	})

	t.Run("interactive_admin_also_gets_only_masked_keys", func(t *testing.T) {
		r := gin.New()
		r.GET("/api/v1/admin/users/:id/api-keys", userHandler.GetUserAPIKeys)

		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/admin/users/245/api-keys", nil))
		require.Equal(t, http.StatusOK, w.Code)
		require.NotContains(t, w.Body.String(), "sk-4629abcdef12345678ac8")
		require.Contains(t, w.Body.String(), "sk-********8ac8")
	})
}

type privilegeTestAdminService struct {
	stubAdminService
	users map[int64]*service.User
}

func (s *privilegeTestAdminService) GetUser(_ context.Context, id int64) (*service.User, error) {
	if u, ok := s.users[id]; ok {
		cp := *u
		return &cp, nil
	}
	return nil, service.ErrUserNotFound
}

func (s *privilegeTestAdminService) CreateUser(_ context.Context, input *service.CreateUserInput) (*service.User, error) {
	return &service.User{ID: 99, Email: input.Email, Role: input.Role, Status: service.StatusActive}, nil
}

func (s *privilegeTestAdminService) UpdateUser(_ context.Context, id int64, input *service.UpdateUserInput) (*service.User, error) {
	u := *s.users[id]
	if input.Notes != nil {
		u.Notes = *input.Notes
	}
	return &u, nil
}

func TestMachineAdminKeyBlockedFromAdminPrivilegeEscalationGeili(t *testing.T) {
	gin.SetMode(gin.TestMode)

	svc := &privilegeTestAdminService{
		users: map[int64]*service.User{
			1:   {ID: 1, Email: "admin@example.com", Role: service.RoleAdmin, Status: service.StatusActive},
			245: {ID: 245, Email: "user@example.com", Role: service.RoleUser, Status: service.StatusActive},
		},
	}
	h := NewUserHandler(svc, nil, nil, nil, nil, nil, nil)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Request = c.Request.WithContext(service.WithMachineAdminAuthGeili(c.Request.Context()))
		c.Next()
	})
	r.POST("/api/v1/admin/users", h.Create)
	r.PUT("/api/v1/admin/users/:id", h.Update)

	postJSON := func(method, path string, body map[string]any) *httptest.ResponseRecorder {
		raw, err := json.Marshal(body)
		require.NoError(t, err)
		req := httptest.NewRequest(method, path, strings.NewReader(string(raw)))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}

	// Cannot create an admin user
	w := postJSON(http.MethodPost, "/api/v1/admin/users", map[string]any{
		"email": "backdoor@example.com", "password": "Password123!", "role": "admin",
	})
	require.Equal(t, http.StatusForbidden, w.Code)

	// Cannot promote regular user to admin
	w = postJSON(http.MethodPut, "/api/v1/admin/users/245", map[string]any{"role": "admin"})
	require.Equal(t, http.StatusForbidden, w.Code)

	// Cannot reset existing admin's password or email
	w = postJSON(http.MethodPut, "/api/v1/admin/users/1", map[string]any{"password": "NewPassword123!"})
	require.Equal(t, http.StatusForbidden, w.Code)
	w = postJSON(http.MethodPut, "/api/v1/admin/users/1", map[string]any{"email": "hijack@example.com"})
	require.Equal(t, http.StatusForbidden, w.Code)

	// Regular user non-admin edits remain allowed
	w = postJSON(http.MethodPut, "/api/v1/admin/users/245", map[string]any{"notes": "ok"})
	require.Equal(t, http.StatusOK, w.Code)
}
