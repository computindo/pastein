// Package logx menyediakan logging konsol berwarna dengan format
// [timestamp] [LEVEL] [context] message {k=v, ...}.
//
// Level minimum diatur lewat env PASTEIN_LOG_LEVEL
// (debug|info|warn|error, default info) atau SetLevel.
// pastein-log-fields (16-12-26): varian ber-field meniru gaya 9router —
// setiap event membawa keterangan terstruktur satu baris.
package logx

import (
	"fmt"
	"os"
	"strings"
	"sync/atomic"
	"time"
)

const (
	colorReset  = "\033[0m"
	colorGray   = "\033[90m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorRed    = "\033[31m"
	colorCyan   = "\033[36m"
	colorBlue   = "\033[34m"
)

// Level adalah tingkat keparahan log, terurut naik.
type Level int32

const (
	LevelDebug Level = iota
	LevelInfo
	LevelWarn
	LevelError
)

var currentLevel atomic.Int32

func init() {
	currentLevel.Store(int32(LevelInfo))
	SetLevel(os.Getenv("PASTEIN_LOG_LEVEL"))
}

// ParseLevel memetakan nama level (case-insensitive) ke Level.
func ParseLevel(s string) (Level, bool) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "debug":
		return LevelDebug, true
	case "info", "":
		return LevelInfo, true
	case "warn", "warning":
		return LevelWarn, true
	case "error":
		return LevelError, true
	default:
		return LevelInfo, false
	}
}

// SetLevel memasang level minimum dari nama level. String kosong
// berarti info. Mengembalikan false bila nama tidak dikenal
// (level tidak berubah).
func SetLevel(s string) bool {
	lv, ok := ParseLevel(s)
	if !ok {
		return false
	}
	currentLevel.Store(int32(lv))
	return true
}

// CurrentLevel mengembalikan level minimum yang sedang aktif.
func CurrentLevel() Level {
	return Level(currentLevel.Load())
}

// LevelName mengembalikan nama level untuk startup log dan test.
func (l Level) LevelName() string {
	switch l {
	case LevelDebug:
		return "debug"
	case LevelWarn:
		return "warn"
	case LevelError:
		return "error"
	default:
		return "info"
	}
}

func enabled(l Level) bool {
	return l >= CurrentLevel()
}

// timestamp mengembalikan waktu lokal format log.
func timestamp() string {
	return time.Now().Format("2006-01-02 15:04:05")
}

func formatFields(fields []string) string {
	var kept []string
	for _, f := range fields {
		if strings.TrimSpace(f) != "" {
			kept = append(kept, f)
		}
	}
	if len(kept) == 0 {
		return ""
	}
	return "{" + strings.Join(kept, ", ") + "}"
}

func logLine(l Level, levelName, color, context, message string, fields []string) {
	if !enabled(l) {
		return
	}
	if suffix := formatFields(fields); suffix != "" {
		message = message + " " + suffix
	}
	fmt.Printf("%s[%s]%s %s[%s]%s %s[%-8s]%s %s\n",
		colorGray, timestamp(), colorReset,
		color, levelName, colorReset,
		colorCyan, context, colorReset,
		message,
	)
}

// Debug mencatat pesan level DEBUG (hanya tampil pada level debug).
func Debug(context, message string) {
	logLine(LevelDebug, "DEBUG", colorBlue, context, message, nil)
}

// Info mencatat pesan level INFO.
func Info(context, message string) {
	logLine(LevelInfo, "INFO", colorGreen, context, message, nil)
}

// Warn mencatat pesan level WARN.
func Warn(context, message string) {
	logLine(LevelWarn, "WARN", colorYellow, context, message, nil)
}

// Error mencatat pesan level ERROR.
func Error(context, message string) {
	logLine(LevelError, "ERROR", colorRed, context, message, nil)
}

// DebugF mencatat pesan DEBUG dengan field terstruktur k=v.
func DebugF(context, message string, fields ...string) {
	logLine(LevelDebug, "DEBUG", colorBlue, context, message, fields)
}

// InfoF mencatat pesan INFO dengan field terstruktur k=v.
func InfoF(context, message string, fields ...string) {
	logLine(LevelInfo, "INFO", colorGreen, context, message, fields)
}

// WarnF mencatat pesan WARN dengan field terstruktur k=v.
func WarnF(context, message string, fields ...string) {
	logLine(LevelWarn, "WARN", colorYellow, context, message, fields)
}

// ErrorF mencatat pesan ERROR dengan field terstruktur k=v.
func ErrorF(context, message string, fields ...string) {
	logLine(LevelError, "ERROR", colorRed, context, message, fields)
}
