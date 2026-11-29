package winmgr

import (
	"testing"

	"github.com/Lonstarcat/Clash-Prism/internal/config"
)

func TestBaseAndScaledDimensions(t *testing.T) {
	mw, mh := BaseDimensions(config.ModeMinimal)
	if mw < 420 || mw > 560 || mh < 36 || mh > 44 {
		t.Fatalf("minimal dimensions out of spec: %dx%d", mw, mh)
	}
	cw, ch := BaseDimensions(config.ModeCompact)
	if cw < 300 || cw > 340 || ch < 200 || ch > 280 {
		t.Fatalf("compact dimensions out of spec: %dx%d", cw, ch)
	}
	fw, fh := BaseDimensions(config.ModeFull)
	if fw < 340 || fw > 380 || fh < 430 || fh > 530 {
		t.Fatalf("full dimensions out of spec: %dx%d", fw, fh)
	}

	sw, sh := ScaledDimensions(config.ModeCompact, 1.25)
	if sw != 400 || sh != 340 {
		t.Fatalf("expected scaled 400x340, got %dx%d", sw, sh)
	}
}

func TestDefaultTopRightPlacement(t *testing.T) {
	wa := Rect{X: 0, Y: 25, Width: 1440, Height: 875}
	x, y := DefaultTopRightPosition(wa, 320, 272)
	if x != 1440-320-DefaultEdgeMargin || y != 25+DefaultEdgeMargin {
		t.Fatalf("unexpected top-right placement: (%d,%d)", x, y)
	}
}

func TestMultiDisplayClampAndUnpluggedRecovery(t *testing.T) {
	primary := DisplayInfo{
		ID:       1,
		Bounds:   Rect{X: 0, Y: 0, Width: 1920, Height: 1080},
		WorkArea: Rect{X: 0, Y: 25, Width: 1920, Height: 1015},
		Primary:  true,
	}
	secondary := DisplayInfo{
		ID:       2,
		Bounds:   Rect{X: 1920, Y: 0, Width: 2560, Height: 1440},
		WorkArea: Rect{X: 1920, Y: 25, Width: 2560, Height: 1375},
		Primary:  false,
	}

	// Valid position on secondary display
	x, y, id := ClampToDisplays(2200, 100, 320, 272, 2, []DisplayInfo{primary, secondary})
	if id != 2 || x != 2200 || y != 100 {
		t.Fatalf("expected unchanged secondary pos, got (%d,%d) id=%d", x, y, id)
	}

	// Secondary display unplugged -> must recover cleanly inside primary work area!
	rx, ry, rid := ClampToDisplays(2200, 100, 320, 272, 2, []DisplayInfo{primary})
	if rid != 1 {
		t.Fatalf("expected recovery to primary id=1, got %d", rid)
	}
	if rx < primary.WorkArea.X || rx+320 > primary.WorkArea.X+primary.WorkArea.Width {
		t.Fatalf("recovered X out of bounds: %d", rx)
	}
	if ry < primary.WorkArea.Y || ry+272 > primary.WorkArea.Y+primary.WorkArea.Height {
		t.Fatalf("recovered Y out of bounds: %d", ry)
	}
}

func TestAnchoredModeSwitchPreservesRightEdgeAndBounds(t *testing.T) {
	primary := DisplayInfo{
		ID:       1,
		Bounds:   Rect{X: 0, Y: 0, Width: 1440, Height: 900},
		WorkArea: Rect{X: 0, Y: 25, Width: 1440, Height: 835},
		Primary:  true,
	}
	// Right-side compact window switching to wider Minimal bar must keep right edge intact
	nx, ny, _ := AnchoredResizePosition(1100, 45, 320, 272, 448, 40, []DisplayInfo{primary})
	if nx+448 != 1100+320 {
		t.Fatalf("expected right edge preserved at 1420, got %d", nx+448)
	}
	if ny != 45 {
		t.Fatalf("expected Y preserved at 45, got %d", ny)
	}

	// Near bottom switching to taller Full monitor must clamp inside work area height
	_, fy, _ := AnchoredResizePosition(1100, 650, 320, 272, 356, 524, []DisplayInfo{primary})
	if fy+524 > primary.WorkArea.Y+primary.WorkArea.Height {
		t.Fatalf("expected clamped Y for full monitor, got fy=%d", fy)
	}
}

func TestSnapToDisplayEdges(t *testing.T) {
	primary := DisplayInfo{
		ID:       1,
		Bounds:   Rect{X: 0, Y: 0, Width: 1440, Height: 900},
		WorkArea: Rect{X: 0, Y: 25, Width: 1440, Height: 835},
		Primary:  true,
	}
	secondary := DisplayInfo{
		ID:       2,
		Bounds:   Rect{X: 1440, Y: 0, Width: 1920, Height: 1080},
		WorkArea: Rect{X: 1440, Y: 0, Width: 1920, Height: 1040},
		Primary:  false,
	}
	displays := []DisplayInfo{primary, secondary}

	// Top-right corner within 18px threshold snaps both X and Y flush to WorkArea
	sx, sy, id, snapped := SnapToDisplays(1440-320-12, 25+15, 320, 272, displays, 18)
	if !snapped || id != 1 || sx != 1440-320 || sy != 25 {
		t.Fatalf("expected top-right snap (1120,25) id=1, got (%d,%d) id=%d snapped=%v", sx, sy, id, snapped)
	}

	// Bottom-left edge on secondary monitor
	sx, sy, id, snapped = SnapToDisplays(1440+10, 1040-272-14, 320, 272, displays, 18)
	if !snapped || id != 2 || sx != 1440 || sy != 1040-272 {
		t.Fatalf("expected secondary bottom-left snap (1440,768) id=2, got (%d,%d) id=%d snapped=%v", sx, sy, id, snapped)
	}

	// Center of screen well outside threshold -> no snap
	sx, sy, _, snapped = SnapToDisplays(500, 300, 320, 272, displays, 18)
	if snapped || sx != 500 || sy != 300 {
		t.Fatalf("expected no snap in screen center, got (%d,%d) snapped=%v", sx, sy, snapped)
	}

	// Disabled threshold -> no snap
	sx, sy, _, snapped = SnapToDisplays(5, 30, 320, 272, displays, 0)
	if snapped || sx != 5 || sy != 30 {
		t.Fatalf("expected no snap when threshold=0, got (%d,%d) snapped=%v", sx, sy, snapped)
	}
}
