package devseed

import "testing"

func TestCheckLocalSafe(t *testing.T) {
	t.Parallel()
	okCases := []struct {
		name, dbURL, endpoint string
	}{
		{"ipv4", "postgres://t12:t12test@127.0.0.1:54328/t12_dev", "http://127.0.0.1:54329/sql"},
		{"localhost", "postgresql://t12:t12test@localhost:54328/t12_dev?sslmode=disable", "http://localhost:54329/sql"},
		{"ipv6", "postgres://t12:t12test@[::1]:54328/t12_dev", "http://[::1]:54329/sql"},
	}
	for _, tc := range okCases {
		t.Run("ok/"+tc.name, func(t *testing.T) {
			if err := CheckLocalSafe(tc.dbURL, tc.endpoint); err != nil {
				t.Fatalf("expected nil, got %v", err)
			}
		})
	}
	badCases := []struct {
		name, dbURL, endpoint string
	}{
		{"empty-endpoint", "postgres://t12:t12test@127.0.0.1:54328/t12_dev", ""},
		{"https-neon-endpoint", "postgres://t12:t12test@127.0.0.1:54328/t12_dev", "https://ep-cool.aws.neon.tech/sql"},
		{"https-loopback-endpoint", "postgres://t12:t12test@127.0.0.1:54328/t12_dev", "https://127.0.0.1:54329/sql"},
		{"remote-http-endpoint", "postgres://t12:t12test@127.0.0.1:54328/t12_dev", "http://10.0.0.5:54329/sql"},
		{"unix-endpoint-refused", "postgres://t12:t12test@127.0.0.1:54328/t12_dev", "unix:///tmp/t12-dev.sock"},
		{"empty-unix-endpoint", "postgres://t12:t12test@127.0.0.1:54328/t12_dev", "unix://"},
		{"empty-db-url", "", "http://127.0.0.1:54329/sql"},
		{"remote-db-host", "postgres://u:p@ep-cool.aws.neon.tech/t12_dev", "http://127.0.0.1:54329/sql"},
		{"remote-ipv6-db", "postgres://u:p@[2001:db8::1]:5432/t12_dev", "http://127.0.0.1:54329/sql"},
		{"neondb-name", "postgres://t12:t12test@127.0.0.1:54328/neondb", "http://127.0.0.1:54329/sql"},
		{"neondb-upper", "postgres://t12:t12test@127.0.0.1:54328/NEONDB", "http://127.0.0.1:54329/sql"},
		{"test-db-name", "postgres://t12:t12test@127.0.0.1:54328/t12_test", "http://127.0.0.1:54329/sql"},
		{"missing-db-name", "postgres://t12:t12test@127.0.0.1:54328/", "http://127.0.0.1:54329/sql"},
	}
	for _, tc := range badCases {
		t.Run("bad/"+tc.name, func(t *testing.T) {
			if err := CheckLocalSafe(tc.dbURL, tc.endpoint); err == nil {
				t.Fatalf("expected refusal for %s, got nil", tc.name)
			}
		})
	}
}

func TestCheckLocalEnv(t *testing.T) {
	t.Parallel()
	base := map[string]string{
		"DATABASE_URL":    "postgres://t12:t12test@127.0.0.1:54328/t12_dev",
		"T12_DB_ENDPOINT": "http://127.0.0.1:54329/sql",
	}
	getenv := func(extra map[string]string) func(string) string {
		m := make(map[string]string, len(base)+len(extra))
		for k, v := range base {
			m[k] = v
		}
		for k, v := range extra {
			m[k] = v
		}
		return func(k string) string { return m[k] }
	}
	if err := CheckLocalEnv(getenv(nil)); err != nil {
		t.Fatalf("expected clean local env to pass, got %v", err)
	}
	for _, tc := range []struct {
		name string
		env  map[string]string
	}{
		{"broker-set", map[string]string{"T12_DB_BROKER": "/tmp/broker.sock"}},
		{"feedback-url-set", map[string]string{"T12_FEEDBACK_DATABASE_URL": "postgres://u:p@ep-cool.neon.tech/neondb"}},
		{"r2-secret-set", map[string]string{"T12_R2_SECRET_ACCESS_KEY": "secret"}},
		{"r2-bucket-set", map[string]string{"T12_R2_BUCKET": "prod-blobs"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := CheckLocalEnv(getenv(tc.env)); err == nil {
				t.Fatalf("expected refusal for %s, got nil", tc.name)
			}
		})
	}
}
