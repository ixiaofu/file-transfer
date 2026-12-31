package main

import (
	"image"
	"math"
	"unsafe"

	"gioui.org/app"
	"gioui.org/unit"
	"golang.org/x/sys/windows"
)

const (
	designWidth  = 1586
	designHeight = 992
	standardDPI  = 96
)

var (
	setProcessDPI = user.NewProc("SetProcessDpiAwarenessContext")
	getWindowDPI  = user.NewProc("GetDpiForWindow")
	getMonitorDPI = windows.NewLazySystemDLL("shcore.dll").NewProc("GetDpiForMonitor")
)

// Gio opts its message thread into per-monitor V2. Make the same choice before
// the first HWND so that dialogs and initial work-area queries use real pixels.
func enableDisplayScaling() {
	if setProcessDPI.Find() == nil {
		setProcessDPI.Call(^uintptr(3)) // DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2
	} else {
		uiCall("SetProcessDPIAware")
	}
}

func monitorWork(monitor uintptr) image.Rectangle {
	var mi struct {
		Size         uint32
		Bounds, Work windows.Rect
		Flags        uint32
	}
	mi.Size = uint32(unsafe.Sizeof(mi))
	if monitor == 0 || uiCall("GetMonitorInfoW", monitor, uintptr(unsafe.Pointer(&mi))) == 0 {
		return image.Rectangle{}
	}
	a := mi.Work
	return image.Rect(int(a.Left), int(a.Top), int(a.Right), int(a.Bottom))
}

func windowScale(hwnd uintptr) float32 {
	if getWindowDPI.Find() == nil {
		if dpi, _, _ := getWindowDPI.Call(hwnd); dpi > 0 {
			return float32(dpi) / standardDPI
		}
	}
	return 1
}

// Work areas and MINMAXINFO are physical pixels, including on a secondary
// monitor whose origin is negative. No second Dp conversion is needed.
func fitScale(work image.Point, scale float32, width, height int) float32 {
	if scale <= 0 {
		scale = 1
	}
	if work.X > 0 && work.Y > 0 {
		scale = min(scale, float32(work.X)/float32(width), float32(work.Y)/float32(height))
	}
	return scale
}
func scaled(px int, scale float32) int { return int(math.Round(float64(scale) * float64(px))) }
func minimumWindow(work image.Point, scale float32) image.Point {
	s := fitScale(work, scale, designWidth, designHeight)
	return image.Pt(scaled(designWidth, s), scaled(designHeight, s))
}

func initialWindowSize(metric unit.Metric, cfg *app.Config) {
	// The default top-level window is created on the primary monitor.
	primary := uiCall("MonitorFromPoint", 0, 1)
	cfg.Size = minimumWindow(monitorWork(primary).Size(), metric.PxPerDp)
	cfg.MinSize = cfg.Size
}

func fitWindow(r, work image.Rectangle, minimum image.Point) image.Rectangle {
	if work.Empty() {
		return r
	}
	w := min(work.Dx(), max(r.Dx(), minimum.X))
	h := min(work.Dy(), max(r.Dy(), minimum.Y))
	x := max(work.Min.X, min(r.Min.X, work.Max.X-w))
	y := max(work.Min.Y, min(r.Min.Y, work.Max.Y-h))
	return image.Rect(x, y, x+w, y+h)
}

// During WM_DPICHANGED Windows can query tracking limits before it has
// updated the HWND's monitor. Use the target monitor for that nested query.
func (b *bridge) dpiChanged(hwnd, msg, w, l uintptr) uintptr {
	var suggested windows.Rect
	moveMemory.Call(uintptr(unsafe.Pointer(&suggested)), l, unsafe.Sizeof(suggested))
	work := monitorWork(uiCall("MonitorFromRect", l, 2))
	b.pendingMinimum = minimumWindow(work.Size(), float32(w&0xffff)/standardDPI)
	defer func() { b.pendingMinimum = image.Point{} }()
	if !work.Empty() && uiCall("IsZoomed", hwnd) == 0 && uiCall("IsIconic", hwnd) == 0 {
		r := image.Rect(int(suggested.Left), int(suggested.Top), int(suggested.Right), int(suggested.Bottom))
		r = fitWindow(r, work, b.pendingMinimum)
		suggested = windows.Rect{Left: int32(r.Min.X), Top: int32(r.Min.Y), Right: int32(r.Max.X), Bottom: int32(r.Max.Y)}
	}
	// Preserve Gio's normal SetWindowPos and frame invalidation path.
	return call(comctl, "DefSubclassProc", hwnd, msg, w, uintptr(unsafe.Pointer(&suggested)))
}
func (b *bridge) trackSize(hwnd, l uintptr) {
	minimum := b.pendingMinimum
	if minimum == (image.Point{}) {
		work := monitorWork(uiCall("MonitorFromWindow", hwnd, 2))
		if work.Empty() {
			return
		}
		minimum = minimumWindow(work.Size(), windowScale(hwnd))
	}
	var limits struct {
		Reserved, MaxSize, MaxPosition, MinTrack, MaxTrack [2]int32
	}
	moveMemory.Call(uintptr(unsafe.Pointer(&limits)), l, unsafe.Sizeof(limits))
	limits.MinTrack = [2]int32{int32(minimum.X), int32(minimum.Y)}
	moveMemory.Call(l, uintptr(unsafe.Pointer(&limits)), unsafe.Sizeof(limits))
}

func trayScale(hwnd uintptr) float32 {
	var p [2]int32
	if uiCall("GetCursorPos", uintptr(unsafe.Pointer(&p))) == 0 {
		return windowScale(hwnd)
	}
	point := uintptr(uint32(p[0])) | uintptr(uint32(p[1]))<<32
	monitor := uiCall("MonitorFromPoint", point, 2)
	scale := windowScale(hwnd)
	if monitor != 0 && getMonitorDPI.Find() == nil {
		var x, y uint32
		if hr, _, _ := getMonitorDPI.Call(monitor, 0, uintptr(unsafe.Pointer(&x)), uintptr(unsafe.Pointer(&y))); hr == 0 && x > 0 {
			scale = float32(x) / standardDPI
		}
	}
	return fitScale(monitorWork(monitor).Size(), scale, trayWidth+32, trayHeight+16)
}

// A resolution change or move between equal-DPI displays need not emit
// WM_DPICHANGED. Respect the user's position unless the size no longer fits.
func (b *bridge) fitMonitor() {
	h := b.hwnd
	if uiCall("IsZoomed", h) != 0 || uiCall("IsIconic", h) != 0 {
		return
	}
	work := monitorWork(uiCall("MonitorFromWindow", h, 2))
	var rect windows.Rect
	if work.Empty() || uiCall("GetWindowRect", h, uintptr(unsafe.Pointer(&rect))) == 0 {
		return
	}
	r := image.Rect(int(rect.Left), int(rect.Top), int(rect.Right), int(rect.Bottom))
	fit := fitWindow(r, work, minimumWindow(work.Size(), windowScale(h)))
	if fit.Size() != r.Size() {
		uiCall("SetWindowPos", h, 0, uintptr(fit.Min.X), uintptr(fit.Min.Y), uintptr(fit.Dx()), uintptr(fit.Dy()), 0x14)
	}
}
