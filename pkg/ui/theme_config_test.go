package ui

import (
	"os"
	"path/filepath"
	"testing"
)

func TestThemeConfigUsesXPUTUIAndFallsBackToLegacy(t *testing.T) {
	cfgRoot := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", cfgRoot)

	legacyDir := filepath.Join(cfgRoot, "xpu-smi-tui")
	if err := os.MkdirAll(legacyDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(legacyDir, "theme"), []byte("nord\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if got := SavedTheme(); got != "nord" {
		t.Errorf("legacy fallback SavedTheme() = %q, want %q", got, "nord")
	}

	if err := saveTheme("dracula"); err != nil {
		t.Fatal(err)
	}
	if got := SavedTheme(); got != "dracula" {
		t.Errorf("SavedTheme() after save = %q, want %q", got, "dracula")
	}
	newFile := filepath.Join(cfgRoot, "xpu-tui", "theme")
	data, err := os.ReadFile(newFile)
	if err != nil {
		t.Fatalf("expected saved file at %s: %v", newFile, err)
	}
	if string(data) != "dracula\n" {
		t.Errorf("saved content = %q, want %q", string(data), "dracula\n")
	}
}
