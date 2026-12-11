package tui

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/joyearnaud/automations/internal/state"
)

func TestClockInstalled(t *testing.T) {
	t.Run("missing", func(t *testing.T) {
		t.Setenv("HOME", t.TempDir())
		if clockInstalled() {
			t.Fatal("clockInstalled() = true, want false when LaunchAgents is absent")
		}
	})

	t.Run("unrelated_plist_only", func(t *testing.T) {
		home := t.TempDir()
		t.Setenv("HOME", home)
		dir := filepath.Join(home, "Library", "LaunchAgents")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "com.example.other.plist"), []byte("<plist/>"), 0o644); err != nil {
			t.Fatal(err)
		}
		if clockInstalled() {
			t.Fatal("clockInstalled() = true, want false when only an unrelated plist is present")
		}
	})

	t.Run("new_label_present", func(t *testing.T) {
		home := t.TempDir()
		t.Setenv("HOME", home)
		dir := filepath.Join(home, "Library", "LaunchAgents")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, state.LaunchdPlistName), []byte("<plist/>"), 0o644); err != nil {
			t.Fatal(err)
		}
		if !clockInstalled() {
			t.Fatalf("clockInstalled() = false, want true when %s is present", state.LaunchdPlistName)
		}
	})
}
