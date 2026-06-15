package middleware

import (
	"net"
	"strings"

	"github.com/gofiber/fiber/v2"
)

// ClientIP returns the best-effort public client IP from proxy headers.
// Priority: CDN headers → X-Real-IP (public) → first public IP in X-Forwarded-For → fallbacks.
func ClientIP(c *fiber.Ctx) string {
	for _, header := range []string{"CF-Connecting-IP", "True-Client-IP"} {
		if ip := parseIP(c.Get(header)); ip != "" && isPublicIP(ip) {
			return ip
		}
	}

	if ip := parseIP(c.Get("X-Real-IP")); ip != "" {
		if isPublicIP(ip) {
			return ip
		}
	}

	if xff := c.Get("X-Forwarded-For"); xff != "" {
		if ip := firstPublicInXFF(xff); ip != "" {
			return ip
		}
		// leftmost = original client per RFC 7239
		for _, part := range strings.Split(xff, ",") {
			if ip := parseIP(part); ip != "" {
				return ip
			}
		}
	}

	if ip := parseIP(c.Get("X-Real-IP")); ip != "" {
		return ip
	}

	return c.IP()
}

func firstPublicInXFF(xff string) string {
	for _, part := range strings.Split(xff, ",") {
		if ip := parseIP(part); ip != "" && isPublicIP(ip) {
			return ip
		}
	}
	return ""
}

func parseIP(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	// strip port from IPv4 "1.2.3.4:12345"
	if host, _, err := net.SplitHostPort(s); err == nil {
		s = host
	}
	ip := net.ParseIP(s)
	if ip == nil {
		return ""
	}
	return ip.String()
}

func isPublicIP(ipStr string) bool {
	ip := net.ParseIP(ipStr)
	if ip == nil {
		return false
	}
	if ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified() {
		return false
	}
	privateRanges := []string{
		"10.0.0.0/8",
		"172.16.0.0/12",
		"192.168.0.0/16",
		"fc00::/7",
		"fe80::/10",
	}
	for _, cidr := range privateRanges {
		_, network, _ := net.ParseCIDR(cidr)
		if network != nil && network.Contains(ip) {
			return false
		}
	}
	return true
}
