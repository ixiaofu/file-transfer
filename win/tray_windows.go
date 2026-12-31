package main

import (
	"filetransfer/win/transfer"
	"gioui.org/f32"
	"gioui.org/gpu/headless"
	"gioui.org/io/input"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"golang.org/x/sys/windows"
	"image"
	"time"
	"unsafe"
)

// Draw the menu with the same resources as the main window. TrackPopupMenu
// retains native keyboard navigation, positioning and dismissal.
const trayWidth, trayHeight = 474, 604

type trayMenu struct {
	edges         [9]int
	normal, hover *image.RGBA
}

var menuY = [9]int{0, 185, 206, 273, 340, 407, 473, 493, 604}

func renderTray(v transfer.View, addr string) (*trayMenu, error) {
	return renderTrayAt(v, addr, 1)
}
func renderTrayAt(v transfer.View, addr string, scale float32) (*trayMenu, error) {
	width, height := scaled(trayWidth, scale), scaled(trayHeight, scale)
	win, err := headless.NewWindow(width, height)
	if err != nil {
		return nil, err
	}
	defer win.Release()
	var ops op.Ops
	var router input.Router
	var up, down int64
	for _, t := range v.Tasks {
		if t.Sent {
			up += t.Rate
		} else {
			down += t.Rate
		}
	}
	c := canvas{th: theme()}
	draw := func(active bool) (*image.RGBA, error) {
		ops.Reset()
		c.g = layout.Context{Ops: &ops, Now: time.Now(), Source: router.Source(), Constraints: layout.Exact(image.Pt(trayWidth, trayHeight)), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}}
		tr := op.Affine(f32.Affine2D{}.Scale(f32.Point{}, f32.Pt(float32(width)/trayWidth, float32(height)/trayHeight))).Push(&ops)
		c.grad(0, 0, trayWidth, trayHeight, 0, 0x192c44, 0x0f1d32)
		c.picture("brand/mark", 33, 40, 42, 19)
		c.bold(88, 49, 215, 24, "FileTransfer", fg)
		col := accent(v.Ready, green, gold)
		c.dot(347, 49, 5, col)
		c.txt(362, 49, 110, 19, either(v.Ready, "在线", "未就绪"), col)
		c.txt(32, 106, 416, 21, addr, sub)
		c.ic("arrow-up-cyan-180", 44, 156, 23)
		c.bold(69, 156, 164, 21, rate(up), fg)
		c.ic("arrow-down-violet-180", 257, 156, 23)
		c.bold(280, 156, 185, 21, rate(down), fg)
		c.line(27, 196, 419)
		c.line(27, 482, 419)
		for i, name := range []string{"打开主界面", "打开接收目录", "复制本机地址", "本机设置", "退出应用"} {
			y := 240 + 67*i
			if i == 4 {
				y += 20
			}
			if active {
				c.fill(16, y-29, 442, 58, 9, 0x25455c)
			}
			c.ic([]string{"app-window-secondary-180", "folder-open-secondary-180", "copy-secondary-180", "settings-secondary-180", "power-error-180"}[i], 48, y, 24)
			c.txt(82, y, 362, 21, name, accent(i == 4, red, fg))
		}
		tr.Pop()
		if err := win.Frame(&ops); err != nil {
			return nil, err
		}
		im := image.NewRGBA(image.Rect(0, 0, width, height))
		if err := win.Screenshot(im); err != nil {
			return nil, err
		}
		return im, nil
	}
	a, err := draw(false)
	if err != nil {
		return nil, err
	}
	b, err := draw(true)
	if err != nil {
		return nil, err
	}
	m := &trayMenu{normal: a, hover: b}
	for i, y := range menuY {
		m.edges[i] = scaled(y, scale)
	}
	return m, nil
}
func (m *trayMenu) prepare() {
	for _, img := range []*image.RGBA{m.normal, m.hover} {
		for i := 0; i < len(img.Pix); i += 4 {
			img.Pix[i], img.Pix[i+2] = img.Pix[i+2], img.Pix[i]
		}
	}
}
func (m *trayMenu) dispatch(msg, l uintptr) bool {
	if l == 0 {
		return false
	}
	switch msg {
	case 0x2c:
		var d struct{ Type, Control, ID, Width, Height uint32 }
		moveMemory.Call(uintptr(unsafe.Pointer(&d)), l, unsafe.Sizeof(d))
		if d.Type != 1 || d.ID < 1 || d.ID > 8 {
			return false
		}
		d.Width = uint32(m.normal.Rect.Dx())
		d.Height = uint32(m.edges[d.ID] - m.edges[d.ID-1])
		moveMemory.Call(l, uintptr(unsafe.Pointer(&d)), unsafe.Sizeof(d))
		return true
	case 0x2b:
		var d struct {
			Type, Control, ID, Action, State uint32
			Window, DC                       uintptr
			Left, Top, Right, Bottom         int32
		}
		moveMemory.Call(uintptr(unsafe.Pointer(&d)), l, unsafe.Sizeof(d))
		if d.Type != 1 || d.ID < 1 || d.ID > 8 {
			return false
		}
		img := m.normal
		if d.State&1 != 0 {
			img = m.hover
		}
		start := m.edges[d.ID-1]
		height := m.edges[d.ID] - start
		width := img.Rect.Dx()
		hdr := [10]int32{40, int32(width), -int32(height), 32<<16 | 1}
		call(windows.NewLazySystemDLL("gdi32.dll"), "StretchDIBits", d.DC, uintptr(d.Left), uintptr(d.Top), uintptr(d.Right-d.Left), uintptr(d.Bottom-d.Top), 0, 0, uintptr(width), uintptr(height), uintptr(unsafe.Pointer(&img.Pix[start*img.Stride])), uintptr(unsafe.Pointer(&hdr)), 0, 0x00CC0020)
		return true
	}
	return false
}
