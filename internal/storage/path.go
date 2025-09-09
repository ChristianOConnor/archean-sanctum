package storage

import (
	"os"
	"path/filepath"
	"runtime"
)

func AppDataDir(appName string) (string, error) {
	// Optional override for debugging/portable installs:
	if v := os.Getenv("SANCTUM_DATA_DIR"); v != "" {
		if err := os.MkdirAll(v, 0o755); err != nil {
			return "", err
		}
		return v, nil
	}

	switch runtime.GOOS {
	case "darwin":
		dir := filepath.Join(os.Getenv("HOME"), "Library", "Application Support", appName)
		return dir, os.MkdirAll(dir, 0o755)
	case "windows":
		base := os.Getenv("APPDATA")
		if base == "" {
			base = os.Getenv("LocalAppData")
		}
		dir := filepath.Join(base, appName)
		return dir, os.MkdirAll(dir, 0o755)
	default: // linux & others
		base := os.Getenv("XDG_DATA_HOME")
		if base == "" {
			home, _ := os.UserHomeDir()
			base = filepath.Join(home, ".local", "share")
		}
		dir := filepath.Join(base, appName)
		return dir, os.MkdirAll(dir, 0o755)
	}
}
