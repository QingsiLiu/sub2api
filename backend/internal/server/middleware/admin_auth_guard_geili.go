package middleware

import "strings"

// isAdminAPIKeyForbiddenPathGeili unconditionally blocks machine admin API keys
// (both legacy global admin_api_key and full-access scoped keys) from invoking
// plaintext credential export, database backup exfiltration/restore, local plugin
// execution/mutation, and service restart endpoints—even when optional
// step_up_enabled is disabled.
func isAdminAPIKeyForbiddenPathGeili(method, fullPath string) bool {
	if strings.Contains(fullPath, "/settings/admin-api-key") {
		return true
	}
	switch method + " " + fullPath {
	case "GET /api/v1/admin/accounts/data",
		"GET /api/v1/admin/proxies/data",
		"GET /api/v1/admin/backups/:id/download-url",
		"POST /api/v1/admin/backups/:id/restore",
		"POST /api/v1/admin/system/restart",
		"POST /api/v1/admin/plugins/upload",
		"POST /api/v1/admin/plugins/:id/enable",
		"POST /api/v1/admin/plugins/:id/disable",
		"DELETE /api/v1/admin/plugins/:id",
		"PUT /api/v1/admin/plugins/:id/config",
		"POST /api/v1/admin/plugins/:id/test":
		return true
	default:
		return false
	}
}
