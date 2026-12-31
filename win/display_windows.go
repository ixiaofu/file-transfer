package main

import (
	"gioui.org/gpu/headless"
	"gioui.org/op"
	"golang.org/x/sys/windows"
	"image"
	"os"
	"unsafe"
)

// A non-interactive Windows session has no DXGI swap chain. Keep the
// same Gio operations and use a DIB to present the offscreen rendering.
func needsDIB() bool {
	var id uint32
	return windows.ProcessIdToSessionId(uint32(os.Getpid()), &id) == nil && id == 0
}

type dib struct {
	window *headless.Window
	img    *image.RGBA
}

func (d *dib) release() {
	if d.window != nil {
		d.window.Release()
		d.window = nil
	}
}
func (d *dib) draw(hwnd uintptr, size image.Point, ops *op.Ops) error {
	if d.window == nil || size != d.img.Bounds().Size() {
		d.release()
		win, err := headless.NewWindow(size.X, size.Y)
		if err != nil {
			return err
		}
		d.window = win
		d.img = image.NewRGBA(image.Rectangle{Max: size})
	}
	if err := d.window.Frame(ops); err != nil {
		return err
	}
	if err := d.window.Screenshot(d.img); err != nil {
		return err
	}
	pixels := d.img.Pix
	for i := 0; i < len(pixels); i += 4 {
		pixels[i], pixels[i+2] = pixels[i+2], pixels[i]
	}
	hdr := [10]int32{40, int32(size.X), -int32(size.Y), 32<<16 | 1}
	dc := uiCall("GetDC", hwnd)
	defer uiCall("ReleaseDC", hwnd, dc)
	call(windows.NewLazySystemDLL("gdi32.dll"), "SetDIBitsToDevice", dc, 0, 0, uintptr(size.X), uintptr(size.Y), 0, 0, 0, uintptr(size.Y), uintptr(unsafe.Pointer(&pixels[0])), uintptr(unsafe.Pointer(&hdr)), 0)
	return nil
}
