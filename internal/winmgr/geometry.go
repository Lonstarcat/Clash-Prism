package winmgr

import (
	"math"

	"github.com/Lonstarcat/Clash-Prism/internal/config"
)

type Rect struct {
	X      int
	Y      int
	Width  int
	Height int
}

type DisplayInfo struct {
	ID          int64
	WorkArea    Rect
	Bounds      Rect
	ScaleFactor float64
	Primary     bool
}

const (
	DefaultEdgeMargin    = 20
	DefaultSnapThreshold = config.DefaultSnapThreshold
)

// BaseDimensions returns logical DIP dimensions for each monitor mode.
// Minimal Bar is intentionally compact (~448x40) to avoid excessive blank space.
func BaseDimensions(mode config.MonitorMode) (int, int) {
	switch mode {
	case config.ModeMinimal:
		return 448, 40
	case config.ModeFull:
		return 356, 524
	case config.ModeCompact:
		fallthrough
	default:
		return 320, 272
	}
}

func ScaledDimensions(mode config.MonitorMode, scale float64) (int, int) {
	if scale < 0.75 || scale > 1.5 {
		scale = 1.0
	}
	bw, bh := BaseDimensions(mode)
	return int(math.Round(float64(bw) * scale)), int(math.Round(float64(bh) * scale))
}

// DefaultTopRightPosition places the monitor window in the top-right corner
// of the primary display's usable work area with comfortable margin.
func DefaultTopRightPosition(workArea Rect, width, height int) (int, int) {
	x := workArea.X + workArea.Width - width - DefaultEdgeMargin
	y := workArea.Y + DefaultEdgeMargin
	return ClampToRect(x, y, width, height, workArea)
}

// ClampToRect ensures a window rectangle stays fully inside the work area.
func ClampToRect(x, y, width, height int, area Rect) (int, int) {
	if area.Width <= 0 || area.Height <= 0 {
		return x, y
	}
	minX := area.X
	maxX := area.X + area.Width - width
	if maxX < minX {
		maxX = minX
	}
	if x < minX {
		x = minX
	} else if x > maxX {
		x = maxX
	}

	minY := area.Y
	maxY := area.Y + area.Height - height
	if maxY < minY {
		maxY = minY
	}
	if y < minY {
		y = minY
	} else if y > maxY {
		y = maxY
	}
	return x, y
}

// ClampToDisplays ensures a window position is visible on at least one connected display.
// If the previous display was unplugged or coordinates are out of range, it recovers
// cleanly onto the matching/nearest or primary display's work area.
func ClampToDisplays(x, y, width, height int, preferredDisplayID int64, displays []DisplayInfo) (int, int, int64) {
	if len(displays) == 0 {
		return x, y, preferredDisplayID
	}

	cx := x + width/2
	cy := y + height/2

	// 1. Check if window center falls inside any connected display's work area.
	for _, d := range displays {
		if pointInRect(cx, cy, d.WorkArea) || pointInRect(cx, cy, d.Bounds) {
			nx, ny := ClampToRect(x, y, width, height, d.WorkArea)
			return nx, ny, d.ID
		}
	}

	// 2. If preferred display still exists, clamp inside it.
	if preferredDisplayID != 0 {
		for _, d := range displays {
			if d.ID == preferredDisplayID {
				nx, ny := ClampToRect(x, y, width, height, d.WorkArea)
				return nx, ny, d.ID
			}
		}
	}

	// 3. Fallback to primary display top-right if completely off-screen.
	primary := displays[0]
	for _, d := range displays {
		if d.Primary {
			primary = d
			break
		}
	}
	nx, ny := DefaultTopRightPosition(primary.WorkArea, width, height)
	return nx, ny, primary.ID
}

// AnchoredResizePosition calculates the new (x, y) when switching monitor modes.
// If the window sits on the right half of its display, keep the top-right corner anchored;
// otherwise keep the top-left corner anchored. Always clamps inside the display work area.
func AnchoredResizePosition(curX, curY, curW, curH, newW, newH int, displays []DisplayInfo) (int, int, int64) {
	if len(displays) == 0 {
		return curX, curY, 0
	}

	target := displays[0]
	cx := curX + curW/2
	cy := curY + curH/2
	found := false
	for _, d := range displays {
		if pointInRect(cx, cy, d.WorkArea) || pointInRect(cx, cy, d.Bounds) {
			target = d
			found = true
			break
		}
	}
	if !found {
		for _, d := range displays {
			if d.Primary {
				target = d
				break
			}
		}
	}

	newX := curX
	newY := curY
	displayMidX := target.WorkArea.X + target.WorkArea.Width/2
	if cx >= displayMidX {
		// Anchor top-right edge so mode switches hug the right side gracefully.
		rightEdge := curX + curW
		newX = rightEdge - newW
	}
	newX, newY = ClampToRect(newX, newY, newW, newH, target.WorkArea)
	return newX, newY, target.ID
}

// SnapToRectEdges magnetically snaps a window rectangle to the edges of area
// whenever either axis lies within threshold DIPs of a work-area boundary.
func SnapToRectEdges(x, y, width, height int, area Rect, threshold int) (int, int, bool) {
	if threshold <= 0 || area.Width <= 0 || area.Height <= 0 {
		return x, y, false
	}

	nx, ny := x, y

	left := area.X
	right := area.X + area.Width - width
	if right < left {
		right = left
	}
	distLeft := absInt(x - left)
	distRight := absInt(x - right)
	if distLeft <= threshold || distRight <= threshold {
		if distLeft <= distRight {
			nx = left
		} else {
			nx = right
		}
	}

	top := area.Y
	bottom := area.Y + area.Height - height
	if bottom < top {
		bottom = top
	}
	distTop := absInt(y - top)
	distBottom := absInt(y - bottom)
	if distTop <= threshold || distBottom <= threshold {
		if distTop <= distBottom {
			ny = top
		} else {
			ny = bottom
		}
	}

	return nx, ny, nx != x || ny != y
}

// SnapToDisplays snaps a window to the work-area edges of the display containing
// its center point (falling back to the primary display).
func SnapToDisplays(x, y, width, height int, displays []DisplayInfo, threshold int) (int, int, int64, bool) {
	if len(displays) == 0 {
		return x, y, 0, false
	}
	target := displays[0]
	cx := x + width/2
	cy := y + height/2
	found := false
	for _, d := range displays {
		if pointInRect(cx, cy, d.WorkArea) || pointInRect(cx, cy, d.Bounds) {
			target = d
			found = true
			break
		}
	}
	if !found {
		for _, d := range displays {
			if d.Primary {
				target = d
				break
			}
		}
	}
	nx, ny, snapped := SnapToRectEdges(x, y, width, height, target.WorkArea, threshold)
	return nx, ny, target.ID, snapped
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func pointInRect(x, y int, r Rect) bool {
	return x >= r.X && x < r.X+r.Width && y >= r.Y && y < r.Y+r.Height
}
