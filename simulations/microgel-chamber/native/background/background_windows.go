// Package background lowers the scheduling priority of the current process so
// that a long computation leaves the machine usable.
//
// It changes no result. An ensemble's runs are independent, each carries its own
// seed, and the tables are written in grid order whatever the scheduling, so the
// priority a run is computed at cannot reach its numbers. The measured cost is
// nothing while the machine is otherwise idle: a lower priority yields the core
// when something else wants it, instead of taking fewer cores all the time.
package background

import "syscall"

// belowNormalPriorityClass is BELOW_NORMAL_PRIORITY_CLASS from the Windows API.
// Only the CPU priority is lowered. PROCESS_MODE_BACKGROUND_BEGIN would also
// lower the I/O priority, which would slow writing the tables for no gain.
const belowNormalPriorityClass = 0x00004000

// Lower puts the process below the priority of ordinary interactive work.
func Lower() error {
	proc, err := syscall.GetCurrentProcess()
	if err != nil {
		return err
	}
	set := syscall.NewLazyDLL("kernel32.dll").NewProc("SetPriorityClass")
	if err := set.Find(); err != nil {
		return err
	}
	if ok, _, errno := set.Call(uintptr(proc), belowNormalPriorityClass); ok == 0 {
		return errno
	}
	return nil
}

// Supported reports whether Lower does anything on this platform.
func Supported() bool { return true }
