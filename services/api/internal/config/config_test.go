package config

import "testing"

func TestProductionConfiguration(t *testing.T) {
	t.Setenv("DEMO_MODE", "false")
	t.Setenv("APP_ENV", "production")
	t.Setenv("DATABASE_URL", "postgres://wellora@db:5432/wellora")
	t.Setenv("APP_BASE_URL", "https://demo.example.org")
	for _, key := range []string{"change-me-in-production", "dev-only-change-me-in-production", "short"} {
		t.Setenv("JWT_SECRET", key)
		if _, err := Load(); err == nil {
			t.Error("production accepted an example or short signing key")
		}
	}
	t.Setenv("JWT_SECRET", "test-signing-key-with-at-least-32-bytes")
	for _, origin := range []string{"http://demo.example.org", "demo.example.org", "https://demo.example.org/path"} {
		t.Setenv("APP_BASE_URL", origin)
		if _, err := Load(); err == nil {
			t.Errorf("production accepted %q as its HTTPS origin", origin)
		}
	}
	t.Setenv("APP_BASE_URL", "https://demo.example.org")
	cfg, err := Load()
	if err != nil || !cfg.CookieSecure {
		t.Fatalf("expected a valid production config with secure cookies: %v", err)
	}
	t.Setenv("DEMO_MODE", "true")
	if _, err := Load(); err == nil {
		t.Fatal("production allowed passwordless demo login")
	}
}

func TestInvalidSettingsReturnErrors(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("DATABASE_URL", "postgres://localhost/test")
	t.Setenv("JWT_SECRET", "test")
	for key, value := range map[string]string{
		"MIN_COHORT_SIZE": "small", "COOKIE_SECURE": "sometimes",
		"ACCESS_TOKEN_TTL_MINUTES": "1000000000", "REFRESH_TOKEN_TTL_HOURS": "0",
	} {
		t.Run(key, func(t *testing.T) {
			t.Setenv(key, value)
			if _, err := Load(); err == nil {
				t.Fatal("accepted invalid setting")
			}
		})
	}
}
