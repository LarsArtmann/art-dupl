//go:build windows

package cmd

// peakResidentBytes returns 0: the standard library exposes no portable
// high-water mark on Windows, so the --timing report omits the row instead of
// printing a number that means something else.
func peakResidentBytes() uint64 {
	return 0
}
