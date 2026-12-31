package main

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"gioui.org/app"
	"gioui.org/f32"
	"gioui.org/gpu/headless"
	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

// Input goes through Gio in physical pixels. Exercise the same controls across
// changes of scale and aspect ratio without changing global display settings.
func TestDisplayScale(t *testing.T) {
	e := testEngine(t)
	u := newUI(new(app.Window), e)
	var router input.Router
	for _, cfg := range []struct {
		name string
		w, h int
		dpi  float32
	}{
		{"standard", 1586, 992, 1}, {"compact", 1163, 728, 1}, {"wide", 1920, 992, 1},
		{"125", 1983, 1240, 1.25}, {"150", 2379, 1488, 1.5}, {"175", 2560, 1392, 1.75},
		{"200", 3172, 1984, 2}, {"4k", 3840, 2080, 2}, {"250", 3840, 2080, 2.5},
		{"tall", 1720, 1800, 1.5}, {"back-to-standard", 1586, 992, 1},
	} {
		t.Run(cfg.name, func(t *testing.T) {
			u.goTo("devices")
			u.ip.SetText("")
			u.reduced = true
			frame := func() {
				var ops op.Ops
				u.draw(layout.Context{Ops: &ops, Now: time.Now(), Source: router.Source(), Constraints: layout.Exact(image.Pt(cfg.w, cfg.h)), Metric: unit.Metric{PxPerDp: cfg.dpi, PxPerSp: cfg.dpi}})
				router.Frame(&ops)
			}
			frame()
			frame()
			scale := min(cfg.dpi, float32(cfg.w)/1586, float32(cfg.h)/992)
			click := func(x, y int) {
				t.Helper()
				p := f32.Pt(float32(cfg.w)*.5+scale*float32(x-793), float32(y)*scale)
				router.Queue(pointer.Event{Kind: pointer.Move, Position: p}, pointer.Event{Kind: pointer.Press, Position: p, Buttons: pointer.ButtonPrimary}, pointer.Event{Kind: pointer.Release, Position: p})
				frame()
				frame()
				if u.mouse != image.Pt(x, y) {
					t.Fatalf("logical (%d,%d), physical %v, delivered %v", x, y, p, u.mouse)
				}
			}
			click(1335+u.extra, 28)
			if u.page != "settings" {
				t.Fatal("settings", u.page)
			}
			before := u.tray
			click(1451, 772)
			if u.tray == before {
				t.Fatal("tray switch")
			}
			click(1464, 346)
			if !u.showKey {
				t.Fatal("password visibility")
			}
			click(59, 98)
			if u.page != "home" {
				t.Fatal("back", u.page)
			}
			click(1462+u.extra, 695)
			if u.page != "history" {
				t.Fatal("history")
			}
			click(59, 98)
			click(1350+u.extra, 315)
			if u.dialog != "picker" {
				t.Fatal("picker", u.page)
			}
			click(1100+u.extra, 884)
			if u.page != "devices" {
				t.Fatal("devices")
			}
			click(1024, 338)
			router.Queue(key.EditEvent{Text: "127.0.0.1"})
			frame()
			frame()
			if u.ip.Text() != "127.0.0.1" {
				t.Fatal("editor", u.ip.Text())
			}
		})
	}
}

func TestMonitorWorkArea(t *testing.T) {
	for _, test := range []struct {
		name string
		work image.Rectangle
		dpi  float32
		want image.Point
	}{
		{"720p", image.Rect(0, 0, 1280, 680), 1, image.Pt(1087, 680)},
		{"1080p", image.Rect(0, 0, 1920, 1040), 1, image.Pt(1586, 992)},
		{"fractional", image.Rect(-2560, 0, 0, 1390), 1.25, image.Pt(1983, 1240)},
		{"4k", image.Rect(1920, -80, 5760, 2000), 2, image.Pt(3172, 1984)},
		{"4k-250", image.Rect(0, 0, 3840, 2080), 2.5, image.Pt(3325, 2080)},
		{"portrait", image.Rect(-1080, -440, 0, 1440), 1.5, image.Pt(1080, 676)},
	} {
		t.Run(test.name, func(t *testing.T) {
			minSize := minimumWindow(test.work.Size(), test.dpi)
			if minSize != test.want {
				t.Fatalf("min size %v want %v", minSize, test.want)
			}
			for _, r := range []image.Rectangle{image.Rect(-300, 20, 100, 600), image.Rect(0, 0, 4200, 2800), test.work} {
				fit := fitWindow(r, test.work, minSize)
				if !fit.In(test.work) || fit.Dx() < minSize.X || fit.Dy() < minSize.Y {
					t.Fatalf("out of bounds %v", fit)
				}
			}
		})
	}
}

func TestDisplayRender(t *testing.T) {
	dir := os.Getenv("FT_RENDER")
	if dir == "" {
		t.Skip("set FT_RENDER to capture DPI frames")
	}
	e := testEngine(t)
	u := newUI(new(app.Window), e)
	u.reduced = true
	u.goTo("home")
	u.draft.SetText("多行文本输入\nFileTransfer")
	for _, cfg := range []struct {
		label string
		w, h  int
		dpi   float32
	}{
		{"compact", 1087, 680, 1}, {"standard", 1586, 992, 1}, {"125", 1983, 1240, 1.25}, {"150", 2379, 1488, 1.5}, {"200", 3172, 1984, 2}, {"wide", 3840, 2080, 2}, {"250", 3840, 2080, 2.5},
	} {
		t.Run(cfg.label, func(t *testing.T) {
			var router input.Router
			var ops op.Ops
			u.draw(layout.Context{Ops: &ops, Now: time.Now(), Source: router.Source(), Constraints: layout.Exact(image.Pt(cfg.w, cfg.h)), Metric: unit.Metric{PxPerDp: cfg.dpi, PxPerSp: cfg.dpi}})
			window, err := headless.NewWindow(cfg.w, cfg.h)
			if err != nil {
				t.Fatal(err)
			}
			defer window.Release()
			if err = window.Frame(&ops); err != nil {
				t.Fatal(err)
			}
			img := image.NewRGBA(image.Rect(0, 0, cfg.w, cfg.h))
			if err = window.Screenshot(img); err != nil {
				t.Fatal(err)
			}
			// Title-bar icon, device picker and history arrow must remain at
			// their projected centres, even when the wide margins are non-zero.
			scale := min(cfg.dpi, float32(cfg.w)/1586, float32(cfg.h)/992)
			for _, pt := range []image.Point{image.Pt(1335+u.extra, 28), image.Pt(1469+u.extra, 314), image.Pt(1527+u.extra, 695)} {
				x := int(float32(cfg.w)/2 + float32(pt.X-793)*scale)
				y := int(float32(pt.Y) * scale)
				r := scaled(14, scale)
				found := false
				for j := y - r; j <= y+r; j++ {
					for i := x - r; i <= x+r; i++ {
						if img.RGBAAt(i, j).G > 140 {
							found = true
						}
					}
				}
				if !found {
					t.Errorf("missing icon at %v (physical %d,%d)", pt, x, y)
				}
			}
			writeFrame(t, filepath.Join(dir, cfg.label+".png"), img)
		})
	}
	for _, s := range []float32{1, 1.25, 2} {
		m, err := renderTrayAt(e.View(), u.address(), s)
		if err != nil {
			t.Fatal(err)
		}
		if m.edges[8] != m.normal.Rect.Dy() || m.normal.Rect.Dx() != scaled(trayWidth, s) || m.normal.Rect != m.hover.Rect {
			t.Fatal("tray bounds")
		}
		if s == 2 {
			writeFrame(t, filepath.Join(dir, "tray200.png"), m.normal)
		}
	}
}
func writeFrame(t *testing.T, path string, img image.Image) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err = png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}
