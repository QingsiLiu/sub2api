package service

import (
	"net/netip"
	"net/url"
	"strconv"
	"strings"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/proxyutil"
	"github.com/Wei-Shaw/sub2api/internal/util/urlvalidator"
)

// validateS3EndpointGeili blocks SSRF targets (loopback, link-local / cloud metadata,
// private RFC1918/Docker bridges, CGNAT, and unspecified addresses) on backup S3 and
// image storage endpoint configuration and connectivity probes.
func validateS3EndpointGeili(endpoint string) error {
	trimmed := strings.TrimSpace(endpoint)
	if trimmed == "" {
		return nil
	}
	parsed, err := url.Parse(trimmed)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return infraerrors.BadRequest("INVALID_S3_ENDPOINT", "invalid S3 endpoint URL")
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "https" && scheme != "http" {
		return infraerrors.BadRequest("INVALID_S3_ENDPOINT", "S3 endpoint must use http or https")
	}
	host := strings.ToLower(strings.TrimSpace(parsed.Hostname()))
	if host == "" {
		return infraerrors.BadRequest("INVALID_S3_ENDPOINT", "invalid S3 endpoint host")
	}
	if port := parsed.Port(); port != "" {
		n, convErr := strconv.Atoi(port)
		if convErr != nil || n <= 0 || n > 65535 {
			return infraerrors.BadRequest("INVALID_S3_ENDPOINT", "invalid S3 endpoint port")
		}
	}
	if urlvalidator.IsBlockedHost(host) {
		return infraerrors.BadRequest("INVALID_S3_ENDPOINT", "S3 endpoint host is not allowed")
	}
	if addr, err := netip.ParseAddr(host); err == nil && !proxyutil.IsPublicProxyIP(addr) {
		return infraerrors.BadRequest("INVALID_S3_ENDPOINT", "S3 endpoint IP must be a public address")
	}
	return nil
}

// validateAdminProxyHostGeili prevents using admin proxy creation/updates/probes to
// scan loopback, link-local / cloud metadata, or unspecified host services.
func validateAdminProxyHostGeili(host string) error {
	trimmed := strings.ToLower(strings.TrimSpace(host))
	trimmed = strings.TrimPrefix(trimmed, "[")
	trimmed = strings.TrimSuffix(trimmed, "]")
	if trimmed == "" {
		return infraerrors.BadRequest("INVALID_PROXY_HOST", "proxy host is required")
	}
	if trimmed == "localhost" || strings.HasSuffix(trimmed, ".localhost") {
		return infraerrors.BadRequest("INVALID_PROXY_HOST", "proxy host cannot target loopback, link-local, or metadata addresses")
	}
	if addr, err := netip.ParseAddr(trimmed); err == nil {
		addr = addr.Unmap()
		if addr.IsLoopback() || addr.IsLinkLocalUnicast() || addr.IsLinkLocalMulticast() ||
			addr.IsUnspecified() || netip.MustParsePrefix("0.0.0.0/8").Contains(addr) {
			return infraerrors.BadRequest("INVALID_PROXY_HOST", "proxy host cannot target loopback, link-local, or metadata addresses")
		}
	}
	return nil
}
