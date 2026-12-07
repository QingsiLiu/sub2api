package middleware

import "strings"

// isAdminAPIKeyForbiddenPathGeili unconditionally blocks machine admin API keys
// (both legacy global admin_api_key and full-access scoped keys) from invoking
// plaintext credential export, database backup exfiltration/restore, and service
// restart endpoints—even when optional step_up_enabled is disabled.
func isAdminAPIKeyForbiddenPathGeili(method, fullPath string) bool {
	if strings.Contains(fullPath, "/settings/admin-api-key") {
		return true
	}
	switch method + " " + fullPath {
	case "GET /api/v1/admin/accounts/data",
		"GET /api/v1/admin/proxies/data",
		"GET /api/v1/admin/backups/:id/download-url",
		"POST /api/v1/admin/backups/:id/restore",
		"POST /api/v1/admin/system/restart":
		return true
	default:
		return false
	}
}
