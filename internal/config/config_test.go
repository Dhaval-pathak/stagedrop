package config

import (
	"testing"
)

func TestLoad_HerokuDefaults(t *testing.T) {
	t.Setenv("DYNO", "web.1")
	t.Setenv("PORT", "41920")
	t.Setenv("BIND_HOST", "")
	t.Setenv("DB_MAX_CONNS", "")
	t.Setenv("DB_MIN_CONNS", "")
	t.Setenv("REDIS_URL", "rediss://:secret@ec2-example.compute-1.amazonaws.com:12345")
	t.Setenv("REDIS_TLS_INSECURE", "")
	t.Setenv("EMBED_WORKER", "true")
	t.Setenv("STATIC_DIR", "/app/ui/dist")

	cfg := Load()

	if cfg.APIPort != "41920" {
		t.Fatalf("expected PORT=41920 to override API_PORT, got %q", cfg.APIPort)
	}
	if cfg.BindHost != "0.0.0.0" {
		t.Fatalf("expected BindHost 0.0.0.0 on Heroku dyno, got %q", cfg.BindHost)
	}
	if cfg.DBMaxConns != 12 || cfg.DBMinConns != 2 {
		t.Fatalf("expected Heroku pool defaults 12/2, got %d/%d", cfg.DBMaxConns, cfg.DBMinConns)
	}
	if !cfg.RedisTLSInsecure {
		t.Fatalf("expected rediss:// URL to enable RedisTLSInsecure by default")
	}
	if !cfg.EmbedWorker {
		t.Fatalf("expected EMBED_WORKER=true to set EmbedWorker")
	}
	if cfg.StaticDir != "/app/ui/dist" {
		t.Fatalf("expected StaticDir /app/ui/dist, got %q", cfg.StaticDir)
	}
}

func TestLoad_LocalWindowsSafeDefaults(t *testing.T) {
	t.Setenv("DYNO", "")
	t.Setenv("PORT", "")
	t.Setenv("API_PORT", "")
	t.Setenv("BIND_HOST", "")
	t.Setenv("DB_MAX_CONNS", "")
	t.Setenv("DB_MIN_CONNS", "")
	t.Setenv("REDIS_URL", "redis://localhost:6379")
	t.Setenv("REDIS_TLS_INSECURE", "")
	t.Setenv("EMBED_WORKER", "")

	cfg := Load()

	if cfg.BindHost != "127.0.0.1" {
		t.Fatalf("expected local default BindHost 127.0.0.1, got %q", cfg.BindHost)
	}
	if cfg.APIPort != "3000" {
		t.Fatalf("expected default APIPort 3000, got %q", cfg.APIPort)
	}
	if cfg.DBMaxConns != 40 || cfg.DBMinConns != 4 {
		t.Fatalf("expected local pool defaults 40/4, got %d/%d", cfg.DBMaxConns, cfg.DBMinConns)
	}
	if cfg.RedisTLSInsecure {
		t.Fatalf("expected local redis:// URL to keep RedisTLSInsecure=false")
	}
}
