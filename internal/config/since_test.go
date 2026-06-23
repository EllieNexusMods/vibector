package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoad_Since(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "c.yaml")
	content := "thresholds:\n  suspicious_additions: 1\nsince: 6m\n"
	if err := os.WriteFile(f, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(f)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Since != "6m" {
		t.Errorf("Since = %q, want 6m", cfg.Since)
	}
}

func TestGenerateSampleConfig_IncludesSince(t *testing.T) {
	f := filepath.Join(t.TempDir(), ".vibector.yaml")
	if err := GenerateSampleConfig(f); err != nil {
		t.Fatalf("GenerateSampleConfig() error = %v", err)
	}
	data, err := os.ReadFile(f)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "since:") {
		t.Errorf("sample config should mention the since option:\n%s", data)
	}
}
