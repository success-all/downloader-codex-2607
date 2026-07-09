package urlguard

import (
	"errors"
	"fmt"
	"net"
	"net/netip"
	"net/url"
	"strings"
)

func Validate(raw string) error {
	if strings.TrimSpace(raw) == "" {
		return errors.New("url is required")
	}

	parsed, err := url.ParseRequestURI(raw)
	if err != nil {
		return fmt.Errorf("invalid url: %w", err)
	}

	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return errors.New("url scheme must be http or https")
	}

	host := parsed.Hostname()
	if host == "" {
		return errors.New("url host is required")
	}

	normalizedHost := strings.ToLower(strings.TrimSuffix(host, "."))
	if normalizedHost == "localhost" || strings.HasSuffix(normalizedHost, ".localhost") {
		return errors.New("localhost URLs are not allowed")
	}

	if ip, err := netip.ParseAddr(normalizedHost); err == nil {
		if !isPublicIP(ip) {
			return errors.New("private or local IP URLs are not allowed")
		}
		return nil
	}

	if ip := net.ParseIP(normalizedHost); ip != nil {
		addr, ok := netip.AddrFromSlice(ip)
		if ok && !isPublicIP(addr) {
			return errors.New("private or local IP URLs are not allowed")
		}
	}

	return nil
}

func isPublicIP(ip netip.Addr) bool {
	return ip.IsGlobalUnicast() &&
		!ip.IsPrivate() &&
		!ip.IsLoopback() &&
		!ip.IsLinkLocalUnicast() &&
		!ip.IsLinkLocalMulticast() &&
		!ip.IsMulticast() &&
		!ip.IsUnspecified()
}
