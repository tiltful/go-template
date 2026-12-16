package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadPrecedence(t *testing.T) {
	configPath := filepath.Join(t.TempDir(), "config.yaml")
	data := []byte(`name: from-yaml
environment: test
http:
  host: 127.0.0.1
  port: 4000
logging:
  level: info
  encoding: json
{% if database != "none" %}database:
  dsn: postgres://user:pass@localhost:5432/test?sslmode=disable
{% endif %}`)
	if err := os.WriteFile(configPath, data, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("APP_CONFIG", configPath)
	t.Setenv("APP_NAME", "from-env")
	t.Setenv("APP_HTTP_PORT", "8081")
{% if database != "none" %}	t.Setenv("APP_DATABASE_DSN", "postgres://user:pass@localhost:5432/from-env?sslmode=disable")
{% endif %}
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Name != "from-env" {
		t.Errorf("Name = %q, want from-env", cfg.Name)
	}
	if cfg.HTTP.Port != 8081 {
		t.Errorf("HTTP.Port = %d, want 8081", cfg.HTTP.Port)
	}
	if cfg.HTTP.Host != "127.0.0.1" {
		t.Errorf("HTTP.Host = %q, want 127.0.0.1", cfg.HTTP.Host)
	}
	if cfg.Logging.Encoding != "json" {
		t.Errorf("Logging.Encoding = %q, want json", cfg.Logging.Encoding)
	}
}

func TestConfigValidateRejectsInvalidPort(t *testing.T) {
	cfg := Config{
		Name: "test", Environment: "test",
		HTTP: HTTPConfig{Host: "127.0.0.1", Port: 70000, ReadTimeout: 1, WriteTimeout: 1, IdleTimeout: 1},
		Logging: LoggingConfig{Level: "info", Encoding: "json"},
{% if database != "none" %}		Database: DatabaseConfig{DSN: "postgres://user:pass@localhost/test"},
{% endif %}	}
	if err := cfg.Validate(); err == nil {
		t.Fatal("Validate() error = nil, want validation error")
	}
}
{% if database != "none" %}
func TestConfigValidateRequiresDatabaseDSN(t *testing.T) {
	cfg := Config{
		Name: "test", Environment: "test",
		HTTP: HTTPConfig{Host: "127.0.0.1", Port: 8080, ReadTimeout: 1, WriteTimeout: 1, IdleTimeout: 1},
		Logging: LoggingConfig{Level: "info", Encoding: "json"},
	}
	if err := cfg.Validate(); err == nil {
		t.Fatal("Validate() error = nil, want missing database DSN error")
	}
}
{% endif %}