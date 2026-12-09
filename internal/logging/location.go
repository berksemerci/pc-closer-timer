package logging

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"

	"go.codnect.io/logy"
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

// Rotation keeps the log folder small: the file rolls over at MaxLogSize and
// the newest LogBackups old files are kept.
const (
	MaxLogSize = "1MB"
	LogBackups = 3
)

// ConfigureFile sends log output to FileName in dir as well as the console,
// rotating the file by size.
func ConfigureFile(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	cfg := logy.DefaultConfig()
	cfg.Level = logy.LevelInfo
	file := logy.DefaultFileOptions()
	file.Enabled = true
	file.FileName = FileName
	file.FilePath = dir
	file.Level = logy.LevelInfo
	file.Rotation = logy.Rotation{Enabled: true, MaxFileSize: MaxLogSize, MaxBackupIndex: LogBackups}
	cfg.Handlers[logy.FileHandlerName] = file
	return logy.LoadConfig(cfg)
}
