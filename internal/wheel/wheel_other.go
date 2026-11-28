//go:build !windows

package wheel

// systemLines has no portable OS setting outside Windows; 0 selects DefaultLines.
func systemLines() int { return 0 }
