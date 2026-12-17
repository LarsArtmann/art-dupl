//go:build unix

package cmd

import (
	"runtime"
	"syscall"
)

// peakResidentBytes returns the process's peak resident set size, the
// high-water mark the kernel keeps for the whole process, or 0 when the
// kernel reports none. ru_maxrss counts bytes on darwin and kilobytes on every
// other unix.
func peakResidentBytes() uint64 {
	var usage syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &usage); err != nil {
		return 0
	}

	peak := uint64(usage.Maxrss) // #nosec G115 -- a resource count is never negative
	if runtime.GOOS == "darwin" {
		return peak
	}

	return peak * 1024
}
