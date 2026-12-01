package logging

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"

	"codnect.io/logy"
)

// FileName is the log file written inside Dir.
const FileName = "pc-closer.log"

// Dir returns the per-user folder for log files, so logs stay in place when
// the program is moved:
//
//	Windows: %LOCALAPPDATA%\PC Closer\logs
//	macOS:   ~/Library/Logs/PC Closer
//	Linux:   $XDG_STATE_HOME/pc-closer/logs (default ~/.local/state/pc-closer/logs)
func Dir() (string, error) {
	home, homeErr := os.UserHomeDir()
	switch runtime.GOOS {
	case "windows":
		if base := os.Getenv("LOCALAPPDATA"); base != "" {
			return filepath.Join(base, "PC Closer", "logs"), nil
		}
		if cache, err := os.UserCacheDir(); err == nil {
			return filepath.Join(cache, "PC Closer", "logs"), nil
		}
	case "darwin":
		if homeErr == nil {
			return filepath.Join(home, "Library", "Logs", "PC Closer"), nil
		}
	default:
		if state := os.Getenv("XDG_STATE_HOME"); state != "" {
			return filepath.Join(state, "pc-closer", "logs"), nil
		}
		if homeErr == nil {
			return filepath.Join(home, ".local", "state", "pc-closer", "logs"), nil
		}
	}
	if homeErr != nil {
		return "", homeErr
	}
	return "", errors.New("no user folder for logs")
}

// ConfigureFile sends log output to FileName in dir as well as the console.
func ConfigureFile(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return logy.LoadConfig(&logy.Config{
		Level:    logy.LevelInfo,
		Handlers: logy.Handlers{logy.ConsoleHandlerName, logy.FileHandlerName},
		Console: &logy.ConsoleConfig{
			Enabled: true,
			Target:  logy.TargetStdout,
			Format:  logy.DefaultTextFormat,
			Level:   logy.LevelInfo,
			Json:    &logy.JsonConfig{},
		},
		File: &logy.FileConfig{
			Enabled: true,
			Name:    FileName,
			Path:    dir,
			Format:  logy.DefaultTextFormat,
			Level:   logy.LevelInfo,
			Json:    &logy.JsonConfig{},
		},
	})
}
