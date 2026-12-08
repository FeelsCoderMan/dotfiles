package app

import (
	"os"
	"syscall"
	"unsafe"
)

// isTerminal reports whether f is a terminal. Checking for a character
// device isn't enough: /dev/null is one too.
func isTerminal(f *os.File) bool {
	var t syscall.Termios
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), syscall.TCGETS, uintptr(unsafe.Pointer(&t)))
	return errno == 0
}
