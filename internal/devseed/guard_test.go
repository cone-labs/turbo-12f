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
		{"unix-endpoint", "postgres://t12:t12test@127.0.0.1:54328/t12_dev", "unix:///tmp/t12-dev.sock"},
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
		{"remote-http-endpoint", "postgres://t12:t12test@127.0.0.1:54328/t12_dev", "http://10.0.0.5:54329/sql"},
		{"empty-unix-endpoint", "postgres://t12:t12test@127.0.0.1:54328/t12_dev", "unix://"},
		{"empty-db-url", "", "http://127.0.0.1:54329/sql"},
		{"remote-db-host", "postgres://u:p@ep-cool.aws.neon.tech/t12_dev", "http://127.0.0.1:54329/sql"},
		{"remote-ipv6-db", "postgres://u:p@[2001:db8::1]:5432/t12_dev", "http://127.0.0.1:54329/sql"},
		{"neondb-name", "postgres://t12:t12test@127.0.0.1:54328/neondb", "http://127.0.0.1:54329/sql"},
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
