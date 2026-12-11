//go:build !windows

package sys

// CursorMonitorID is unavailable where the app has no Windows monitors.
func CursorMonitorID() (string, bool) { return "", false }
