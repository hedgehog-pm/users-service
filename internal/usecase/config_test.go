package usecase

import (
	"strings"
	"testing"
)

func TestConfigOrigin(t *testing.T) {
	for _, scenario := range []struct {
		origin string
		valid  bool
	}{
		{"http://localhost:8081", true},
		{"http://127.0.0.1:5173", true},
		{"http://[::1]:8081", true},
		{"https://app.example.com", true},
		{"http://app.example.com", false},
		{"http://localhost.evil.example", false},
		{"ftp://localhost", false},
		{"http://localhost:8081/path", false},
		{"https://user:password@app.example.com", false},
	} {
		t.Run(scenario.origin, func(t *testing.T) {
			env := map[string]string{"PUBLIC_ORIGIN": scenario.origin, "DATABASE_URL": "postgres://localhost/test", "JWT_SECRET": strings.Repeat("k", 32)}

			_, err := LoadConfig(func(key string) string { return env[key] })
			if (err == nil) != scenario.valid {
				t.Fatalf("valid = %v, error = %v", scenario.valid, err)
			}
		})
	}
}
