package devseed

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"

	"github.com/huyle-gradion/turbo-12f/internal/db"
	"github.com/huyle-gradion/turbo-12f/internal/feedbackdb"
)

func CheckLocalEnv(getenv func(string) string) error {
	if strings.TrimSpace(getenv(db.EnvBroker)) != "" {
		return fmt.Errorf("devseed: refusing to run while %s is set (broker sockets may proxy to a remote database)", db.EnvBroker)
	}
	if strings.TrimSpace(getenv(feedbackdb.EnvURL)) != "" {
		return fmt.Errorf("devseed: refusing to run while %s is set (unset it so feedback seeds into the local dev database)", feedbackdb.EnvURL)
	}
	if strings.TrimSpace(getenv(db.EnvR2Secret)) != "" || strings.TrimSpace(getenv(db.EnvR2Bucket)) != "" {
		return fmt.Errorf("devseed: refusing to run while %s or %s is set (dev seeding must not write to R2)", db.EnvR2Secret, db.EnvR2Bucket)
	}
	return CheckLocalSafe(getenv(db.EnvURL), getenv(db.EnvEndpoint))
}

func CheckLocalSafe(databaseURL, endpoint string) error {
	ep := strings.TrimSpace(endpoint)
	if ep == "" {
		return errors.New("devseed: T12_DB_ENDPOINT must be set to a loopback http:// shim endpoint (refusing to target Neon)")
	}
	eu, err := url.Parse(ep)
	if err != nil || eu.Host == "" {
		return fmt.Errorf("devseed: T12_DB_ENDPOINT %q is not a valid URL", ep)
	}
	if eu.Scheme != "http" || !isLoopbackHost(eu.Hostname()) {
		return fmt.Errorf("devseed: refusing T12_DB_ENDPOINT %q: must be http:// to a loopback host", ep)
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
