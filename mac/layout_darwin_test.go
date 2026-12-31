package main

import (
	"image"
	"testing"
	"time"

	"gioui.org/app"
	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

func TestDisplayScale(t *testing.T) {
	e := testEngine(t)

	for _, cfg := range []struct {
		name string
		w, h int
		dpi  float32
	}{
		{"standard", 1586, 992, 1}, {"compact", 1200, 750, 1}, {"retina", 3172, 1984, 2},
		{"laptop", 2752, 1664, 2}, {"wide", 3840, 1984, 2}, {"tall", 2538, 2140, 2},
	} {
		t.Run(cfg.name, func(t *testing.T) {
			u := newUI(new(app.Window), e)
			if u.th.Face != "PingFang SC" {
				t.Fatal("typeface", u.th.Face)
			}
			var router input.Router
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
				pos := f32.Pt(float32(cfg.w)*.5+scale*float32(x-793), float32(y)*scale)
				router.Queue(pointer.Event{Kind: pointer.Move, Position: pos}, pointer.Event{Kind: pointer.Press, Position: pos, Buttons: pointer.ButtonPrimary}, pointer.Event{Kind: pointer.Release, Position: pos})
				frame()
				frame()
				if u.mouse.Sub(image.Pt(x, y)) != (image.Point{}) {
					t.Fatalf("clicked (%d,%d) at physical %v, delivered %v", x, y, pos, u.mouse)
				}
			}
			click(1544+u.extra, 28)
			if u.page != "settings" {
				t.Fatal("settings", u.page)
			}
			before := u.tray
			click(1450, 772)
			if before == u.tray {
				t.Fatal("switch")
			}
			click(703, 772)
			if before != u.tray {
				t.Fatal("switch label")
			}
			click(1464, 346)
			if !u.showKey {
				t.Fatal("password visibility")
			}
			click(1407, 493)
			if u.dialog != "access" {
				t.Fatal("permissions")
			}
			click(855, (u.height-548)/2+477)
			if u.dialog != "" {
				t.Fatal("permissions back")
			}
			click(175, 790)
			if u.dialog != "network" {
				t.Fatal("network")
			}
			click(150, 699)
			if u.dialog != "" {
				t.Fatal("network select")
			}
			click(58, 98)
			if u.page != "home" {
				t.Fatal("back")
			}
			click(1462+u.extra, 695)
			if u.page != "history" {
				t.Fatal("history")
			}
			click(58, 98)
			click(1350+u.extra, 315)
			if u.dialog != "picker" {
				t.Fatal("device picker")
			}
			click(1100+u.extra, 884)
			if u.page != "devices" {
				t.Fatal("devices")
			}
			click(1486, 474)
			if !u.showPass {
				t.Fatal("connection key")
			}
			click(945, 315)
			router.Queue(key.EditEvent{Text: "127.0.0.1"})
			frame()
			frame()
			if u.ip.Text() != "127.0.0.1" {
				t.Fatal("field padding does not focus editor")
			}
		})
	}
}

func TestScrollbar(t *testing.T) {
	var c canvas
	var router input.Router
	frame := func() {
		var ops op.Ops
		c.g = layout.Context{Ops: &ops, Source: router.Source(), Now: time.Now()}
		c.pointer()
		c.height = 992
		c.bar(1549, 731, 200, 20, 4)
		c.capture()
		router.Frame(&ops)
	}
	frame()
	frame()
	move := func(kind pointer.Kind, y float32) {
		var buttons pointer.Buttons
		if kind != pointer.Release {
			buttons = pointer.ButtonPrimary
		}
		router.Queue(pointer.Event{Kind: kind, Buttons: buttons, Position: f32.Pt(1551, y)})
		frame()
	}
	move(pointer.Press, 750)
	move(pointer.Move, 910)
	move(pointer.Release, 910)
	if c.scroll != 16 {
		t.Fatalf("dragged to end, scroll %d", c.scroll)
	}
	move(pointer.Press, 732)
	move(pointer.Release, 732)
	if c.scroll != 0 {
		t.Fatalf("clicked track at start, scroll %d", c.scroll)
	}
}
