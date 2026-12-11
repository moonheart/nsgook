//go:build windows

package sys

import (
	"fmt"
	"syscall"
	"unsafe"
)

var (
	procGetCursorPos    = user32.NewProc("GetCursorPos")
	procMonitorFromRect = user32.NewProc("MonitorFromRect")
	procGetMonitorInfoW = user32.NewProc("GetMonitorInfoW")
)

type cursorPoint struct{ X, Y int32 }

type cursorRect struct{ Left, Top, Right, Bottom int32 }

type monitorInfoEx struct {
	Size    uint32
	Monitor cursorRect
	Work    cursorRect
	Flags   uint32
	Device  [32]uint16
}

// CursorMonitorID returns the ID of the monitor under the pointer, exactly
// as nsgo names it in DisplayInfo.ID: the monitor device name, or the hex
// monitor handle when the device name is empty. It returns false when the
// monitor cannot be read.
func CursorMonitorID() (string, bool) {
	var p cursorPoint
	if ok, _, _ := procGetCursorPos.Call(uintptr(unsafe.Pointer(&p))); ok == 0 {
		return "", false
	}
	r := cursorRect{Left: p.X, Top: p.Y, Right: p.X + 1, Bottom: p.Y + 1}
	const monitorDefaultToNearest = 2
	h, _, _ := procMonitorFromRect.Call(uintptr(unsafe.Pointer(&r)), monitorDefaultToNearest)
	if h == 0 {
		return "", false
	}
	info := monitorInfoEx{Size: uint32(unsafe.Sizeof(monitorInfoEx{}))}
	if ok, _, _ := procGetMonitorInfoW.Call(h, uintptr(unsafe.Pointer(&info))); ok == 0 {
		return "", false
	}
	if name := syscall.UTF16ToString(info.Device[:]); name != "" {
		return name, true
	}
	return fmt.Sprintf("%x", h), true
}
