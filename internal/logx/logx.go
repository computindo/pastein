// Package logx menyediakan logging konsol berwarna dengan format
// [timestamp] [LEVEL] [context] message.
package logx

import (
	"fmt"
	"time"
)

const (
	colorReset  = "\033[0m"
	colorGray   = "\033[90m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorRed    = "\033[31m"
	colorCyan   = "\033[36m"
)

// timestamp mengembalikan waktu lokal format log.
func timestamp() string {
	return time.Now().Format("2006-01-02 15:04:05")
}

// Info mencatat pesan level INFO.
func Info(context, message string) {
	fmt.Printf("%s[%s]%s %s[INFO]%s  %s[%-8s]%s %s\n",
		colorGray, timestamp(), colorReset,
		colorGreen, colorReset,
		colorCyan, context, colorReset,
		message,
	)
}

// Error mencatat pesan level ERROR.
func Error(context, message string) {
	fmt.Printf("%s[%s]%s %s[ERROR]%s %s[%-8s]%s %s\n",
		colorGray, timestamp(), colorReset,
		colorRed, colorReset,
		colorCyan, context, colorReset,
		message,
	)
}

// Warn mencatat pesan level WARN.
func Warn(context, message string) {
	fmt.Printf("%s[%s]%s %s[WARN]%s  %s[%-8s]%s %s\n",
		colorGray, timestamp(), colorReset,
		colorYellow, colorReset,
		colorCyan, context, colorReset,
		message,
	)
}
