package devseed

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"
)

func CheckLocalSafe(databaseURL, endpoint string) error {
	ep := strings.TrimSpace(endpoint)
	if ep == "" {
		return errors.New("devseed: T12_DB_ENDPOINT must be set to a loopback HTTP or unix:// shim endpoint (refusing to target Neon)")
	}
	if p, ok := strings.CutPrefix(ep, "unix://"); ok {
		if strings.TrimSpace(p) == "" {
			return errors.New("devseed: T12_DB_ENDPOINT unix:// socket path is empty")
		}
	} else {
		eu, err := url.Parse(ep)
		if err != nil || eu.Host == "" {
			return fmt.Errorf("devseed: T12_DB_ENDPOINT %q is not a valid URL", ep)
		}
		if eu.Scheme != "http" || !isLoopbackHost(eu.Hostname()) {
			return fmt.Errorf("devseed: refusing T12_DB_ENDPOINT %q: must be http:// to loopback or unix://", ep)
		}
	}

	raw := strings.TrimSpace(databaseURL)
	if raw == "" {
		return errors.New("devseed: DATABASE_URL is empty")
	}
	du, err := url.Parse(raw)
	if err != nil || du.Host == "" || (du.Scheme != "postgres" && du.Scheme != "postgresql") {
		return errors.New("devseed: DATABASE_URL must be a postgres:// or postgresql:// URL")
	}
	if !isLoopbackHost(du.Hostname()) {
		return fmt.Errorf("devseed: refusing DATABASE_URL host %q: must be loopback (127.0.0.1, localhost, or ::1)", du.Hostname())
	}
	dbName := strings.Trim(strings.TrimPrefix(du.Path, "/"), "/")
	if dbName == "" {
		return errors.New("devseed: DATABASE_URL must name a local database (for example t12_dev)")
	}
	lower := strings.ToLower(dbName)
	if lower == "neondb" || lower == "t12_test" {
		return fmt.Errorf("devseed: refusing database %q: use a dedicated local dev database such as t12_dev", dbName)
	}
	return nil
}

func isLoopbackHost(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
