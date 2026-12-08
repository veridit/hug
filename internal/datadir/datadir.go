// Package datadir is hug's data folder, the one place hug mem and hug
// task keep per-machine state: HUG_HOME/data when HUG_HOME is set, else
// $XDG_DATA_HOME/muninn, else the platform's (macOS: ~/Library/Application
// Support/muninn; Windows: %LOCALAPPDATA%\muninn; else
// ~/.local/share/muninn). muninn's config.DataDir is this.
package datadir

import (
	"os"
	"path/filepath"
	"runtime"

	"github.com/veridit/hug/internal/env"
)

// Dir is hug's data folder, as getenv sees the environment (os.Getenv
// when nil).
func Dir(getenv func(string) string) string {
	if getenv == nil {
		getenv = os.Getenv
	}
	if h := getenv(env.Home); h != "" {
		return filepath.Join(h, "data")
	}
	if x := getenv("XDG_DATA_HOME"); x != "" {
		return filepath.Join(x, "muninn")
	}
	home := getenv("HOME")
	if home == "" {
		home, _ = os.UserHomeDir()
	}
	switch runtime.GOOS {
	case "darwin":
		return filepath.Join(home, "Library", "Application Support", "muninn")
	case "windows":
		if a := getenv("LOCALAPPDATA"); a != "" {
			return filepath.Join(a, "muninn")
		}
	}
	return filepath.Join(home, ".local", "share", "muninn")
}
