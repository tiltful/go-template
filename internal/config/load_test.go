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
`)
	if err := os.WriteFile(configPath, data, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("APP_CONFIG", configPath)
	t.Setenv("APP_NAME", "from-env")
	t.Setenv("APP_HTTP_PORT", "8081")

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
		HTTP:    HTTPConfig{Host: "127.0.0.1", Port: 70000, ReadTimeout: 1, WriteTimeout: 1, IdleTimeout: 1},
		Logging: LoggingConfig{Level: "info", Encoding: "json"},
	}
	if err := cfg.Validate(); err == nil {
		t.Fatal("Validate() error = nil, want validation error")
	}
}
