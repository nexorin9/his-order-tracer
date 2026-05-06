// Package utils provides utility functions
package utils

import (
	"os"

	"github.com/mattn/go-isatty"
)

const (
	ColorReset  = "\033[0m"
	ColorGreen  = "\033[32m"
	ColorRed    = "\033[31m"
	ColorYellow = "\033[33m"
	ColorBlue   = "\033[34m"
	ColorBold   = "\033[1m"
)

// forceNoColor is a global flag to force disable color output
var forceNoColor = false

// IsTerminal returns true if output is a terminal
func IsTerminal() bool {
	return isatty.IsTerminal(os.Stdout.Fd()) || isatty.IsCygwinTerminal(os.Stdout.Fd())
}

// ForceNoColor forces color output to be disabled
func ForceNoColor() {
	forceNoColor = true
}

// IsColorEnabled returns true if color output should be used
func IsColorEnabled() bool {
	if forceNoColor {
		return false
	}
	return IsTerminal()
}

// Colored returns colored string if terminal supports it
func Colored(s, color string) string {
	if IsColorEnabled() {
		return color + s + ColorReset
	}
	return s
}

// Green returns green colored string
func Green(s string) string {
	return Colored(s, ColorGreen)
}

// Red returns red colored string
func Red(s string) string {
	return Colored(s, ColorRed)
}

// Yellow returns yellow colored string
func Yellow(s string) string {
	return Colored(s, ColorYellow)
}

// Blue returns blue colored string
func Blue(s string) string {
	return Colored(s, ColorBlue)
}