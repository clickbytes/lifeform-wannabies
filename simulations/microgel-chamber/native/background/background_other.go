//go:build !windows

// Package background lowers the scheduling priority of the current process so
// that a long computation leaves the machine usable. See background_windows.go
// for why this cannot change a result.
//
// On every other platform it does nothing and says so, rather than reaching for
// setpriority through cgo. A caller that wants the same effect there can run the
// command under nice(1).
package background

// Lower does nothing on this platform.
func Lower() error { return nil }

// Supported reports whether Lower does anything on this platform.
func Supported() bool { return false }
