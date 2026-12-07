package admin

import (
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/handler/dto"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

// redactAdminAPIKeyForMachineGeili masks plaintext user API keys when an admin
// endpoint is called with a machine admin API key (admin_api_key or adm_sc_*),
// preventing mass user-key harvesting if a machine key ever leaks, while leaving
// interactive browser JWT admin sessions unaffected.
func redactAdminAPIKeyForMachineGeili(c *gin.Context, item *dto.APIKey) {
	if c == nil || item == nil || item.Key == "" {
		return
	}
	if !service.IsMachineAdminAuthGeili(c.Request.Context()) {
		return
	}
	item.Key = maskUserAPIKeyForMachineAdminGeili(item.Key)
}

func maskUserAPIKeyForMachineAdminGeili(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if len(trimmed) <= 12 {
		return "***"
	}
	return trimmed[:6] + "..." + trimmed[len(trimmed)-4:]
}

// rejectMachineAdminCreateRoleGeili blocks machine admin keys from creating admin users
// even when step_up_enabled is disabled.
func rejectMachineAdminCreateRoleGeili(c *gin.Context, role string) bool {
	if role != service.RoleAdmin || !service.IsMachineAdminAuthGeili(c.Request.Context()) {
		return false
	}
	response.Forbidden(c, "仅 JWT 管理员可创建管理员账号")
	return true
}

// rejectMachineAdminPrivilegeChangeGeili blocks machine admin keys from promoting
// users to admin or mutating security-critical attributes of existing admin users
// even when step_up_enabled is disabled.
func rejectMachineAdminPrivilegeChangeGeili(c *gin.Context, h *UserHandler, targetID int64, req *UpdateUserRequest) bool {
	if !service.IsMachineAdminAuthGeili(c.Request.Context()) {
		return false
	}
	if req.Role == service.RoleAdmin {
		response.Forbidden(c, "仅 JWT 管理员可赋予或变更管理员角色")
		return true
	}
	if strings.TrimSpace(req.Password) != "" || strings.TrimSpace(req.Email) != "" || req.Role != "" || req.Status != "" {
		target, err := h.adminService.GetUser(c.Request.Context(), targetID)
		if err != nil {
			response.ErrorFrom(c, err)
			return true
		}
		if target != nil && target.Role == service.RoleAdmin {
			response.Forbidden(c, "仅 JWT 管理员可修改管理员账号安全属性")
			return true
		}
	}
	return false
}
