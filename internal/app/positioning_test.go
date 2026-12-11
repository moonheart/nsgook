package app

import (
	"math"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
)

func TestResizeNewAndNineZones(t *testing.T) {
	displays := []core.DisplayInfo{
		{
			ID:           "main",
			Main:         true,
			Frame:        core.Bounds{Size: core.Size{Width: 1800, Height: 1200}},
			VisibleFrame: core.Bounds{Size: core.Size{Width: 1800, Height: 1140}},
		},
	}

	// New centered window
	f := ResizeAndCentreNewWindow(core.Size{Width: 800, Height: 600}, displays)
	if !f.Move || f.Width != 800 || f.Height != 600 {
		t.Fatalf("unexpected new size: %+v", f)
	}
	if math.Abs(float64(f.X-500)) > 1 || math.Abs(float64(f.Y-270)) > 1 {
		t.Fatalf("expected centered at (500, 270), got %+v", f)
	}

	// Tiny preferred sizes are raised to the minimum window width/height.
	tiny := ResizeAndCentreNewWindow(core.Size{Width: 200, Height: 200}, displays)
	if tiny.Width != MinWindowWidth || tiny.Height != MinWindowHeight {
		t.Fatalf("expected minimum frame %vx%v, got %+v", MinWindowWidth, MinWindowHeight, tiny)
	}

	// Huge preferred size clamps inside 0.85 * VisibleFrame.
	huge := ResizeAndCentreNewWindow(core.Size{Width: 4000, Height: 2000}, displays)
	if huge.Width > 1800*0.85+1 || huge.Height > 1140*0.85+1 {
		t.Fatalf("expected clamped frame, got %+v", huge)
	}

	// Zone tests (Top-Left, Center, Bottom-Right)
	tl := ResizeAndCentreExistingWindow(desktop.WindowFrame{X: 40, Y: 50, Width: 360, Height: 260}, core.Size{Width: 600, Height: 400}, displays)
	if math.Abs(float64(tl.X-40)) > 1 || math.Abs(float64(tl.Y-50)) > 1 {
		t.Fatalf("top-left zone should preserve top-left corner: %+v", tl)
	}

	centerCur := desktop.WindowFrame{X: 700, Y: 420, Width: 400, Height: 300}
	mid := ResizeAndCentreExistingWindow(centerCur, core.Size{Width: 600, Height: 400}, displays)
	if math.Abs(float64((mid.X+mid.Width/2)-900)) > 1 || math.Abs(float64((mid.Y+mid.Height/2)-570)) > 1 {
		t.Fatalf("center zone should preserve center: %+v", mid)
	}

	brCur := desktop.WindowFrame{X: 1300, Y: 800, Width: 400, Height: 300}
	br := ResizeAndCentreExistingWindow(brCur, core.Size{Width: 600, Height: 400}, displays)
	if math.Abs(float64((br.X+br.Width)-1700)) > 1 || math.Abs(float64((br.Y+br.Height)-1100)) > 1 {
		t.Fatalf("bottom-right zone should preserve bottom-right corner: %+v", br)
	}
}

func TestNewWindowAndCentringOnChosenDisplay(t *testing.T) {
	displays := []core.DisplayInfo{
		{
			ID:           "main",
			Main:         true,
			Frame:        core.Bounds{Size: core.Size{Width: 1920, Height: 1080}},
			VisibleFrame: core.Bounds{Size: core.Size{Width: 1920, Height: 1040}},
		},
		{
			ID:           "second",
			Frame:        core.Bounds{Origin: core.Point{X: 1920}, Size: core.Size{Width: 1920, Height: 1080}},
			VisibleFrame: core.Bounds{Origin: core.Point{X: 1920}, Size: core.Size{Width: 1920, Height: 1040}},
		},
	}
	second := displays[1]

	f := ResizeAndCentreNewWindowOnDisplay(core.Size{Width: 800, Height: 600}, second, displays)
	if math.Abs(float64(f.X-2480)) > 1 || math.Abs(float64(f.Y-220)) > 1 {
		t.Fatalf("expected the new window centered on the second display, got %+v", f)
	}

	moved := CentreFrameOnDisplay(desktop.WindowFrame{X: 100, Y: 100, Width: 600, Height: 400}, second, displays)
	if math.Abs(float64(moved.X-2580)) > 1 || math.Abs(float64(moved.Y-320)) > 1 {
		t.Fatalf("expected the window centered on the second display, got %+v", moved)
	}
	if moved.Width != 600 || moved.Height != 400 {
		t.Fatalf("expected the window's size kept, got %+v", moved)
	}
}

func TestDisplayByID(t *testing.T) {
	displays := []core.DisplayInfo{
		{ID: `\\.\DISPLAY1`, Main: true},
		{ID: `\\.\DISPLAY2`},
		{ID: "1a2b3c"}, // nsgo's hex-handle fallback when a device name is empty
	}

	if d, ok := DisplayByID(displays, `\\.\DISPLAY2`); !ok || d.ID != `\\.\DISPLAY2` {
		t.Fatalf("expected DISPLAY2, got %+v ok=%v", d, ok)
	}
	if d, ok := DisplayByID(displays, `\\.\display1`); !ok || !d.Main {
		t.Fatalf("expected case-insensitive DISPLAY1 match, got %+v ok=%v", d, ok)
	}
	if d, ok := DisplayByID(displays, "1A2B3C"); !ok || d.ID != "1a2b3c" {
		t.Fatalf("expected hex-handle fallback match, got %+v ok=%v", d, ok)
	}
	if _, ok := DisplayByID(displays, `\\.\DISPLAY9`); ok {
		t.Fatal("expected no match for an unknown display")
	}
	if _, ok := DisplayByID(nil, `\\.\DISPLAY1`); ok {
		t.Fatal("expected no match with no displays")
	}
}

func TestRetargetFrameForDisplay(t *testing.T) {
	displays := []core.DisplayInfo{
		{
			ID:           "main",
			Main:         true,
			Frame:        core.Bounds{Size: core.Size{Width: 2560, Height: 1440}},
			VisibleFrame: core.Bounds{Size: core.Size{Width: 2560, Height: 1400}},
		},
		{
			ID:           "second",
			Frame:        core.Bounds{Origin: core.Point{X: 2560, Y: -720}, Size: core.Size{Width: 1440, Height: 2560}},
			VisibleFrame: core.Bounds{Origin: core.Point{X: 2560, Y: -720}, Size: core.Size{Width: 1440, Height: 2520}},
		},
	}
	second := displays[1]
	preferred := core.Size{Width: 860, Height: 640}

	// On the main display, reopening under a pointer on the second display
	// retargets to the second display, keeping the resized size.
	onMain := desktop.WindowFrame{X: 850, Y: 380, Width: 860, Height: 640}
	f, move := RetargetFrameForDisplay(onMain, preferred, second, displays)
	if !move {
		t.Fatal("expected a move to the pointer's display")
	}
	if f.Width != 860 || f.Height != 640 {
		t.Fatalf("expected the resized size kept, got %+v", f)
	}
	// Centred on the second display's visible frame: (2560+(1440-860)/2, -720+(2520-640)/2).
	if math.Abs(float64(f.X-2850)) > 1 || math.Abs(float64(f.Y-220)) > 1 {
		t.Fatalf("expected centred on the second display at (2850, 220), got %+v", f)
	}

	// Already on the target display: no move.
	onSecond := desktop.WindowFrame{X: 2850, Y: 220, Width: 860, Height: 640}
	if _, move := RetargetFrameForDisplay(onSecond, preferred, second, displays); move {
		t.Fatal("expected no move when already on the target display")
	}

	// No current frame yet: still retargets, centred on the target.
	f, move = RetargetFrameForDisplay(desktop.WindowFrame{}, preferred, second, displays)
	if !move || math.Abs(float64(f.X-2850)) > 1 {
		t.Fatalf("expected a centred retarget with no current frame, got %+v move=%v", f, move)
	}

	// An unusable target never moves.
	if _, move := RetargetFrameForDisplay(onMain, preferred, core.DisplayInfo{}, displays); move {
		t.Fatal("expected no move for an empty target display")
	}
}
