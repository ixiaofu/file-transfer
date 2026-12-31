package main

import (
	"bytes"
	"image"
	"os"
	"testing"
	"time"

	"gioui.org/app"
	"gioui.org/gpu/headless"
	"gioui.org/io/input"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

// Compare static landmarks while motion is enabled. Device halos, transfer
// trails and progress overlays are deliberately outside the sampled strips.
func TestNavigationStaysStill(t *testing.T) {
	if os.Getenv("FT_RENDER") == "" {
		t.Skip("set FT_RENDER for Windows frame checks")
	}
	u := newUI(new(app.Window), testEngine(t))
	u.reduced = false
	var router input.Router
	for _, factor := range []int{1, 2} {
		size := image.Pt(designWidth*factor, designHeight*factor)
		surface, err := headless.NewWindow(size.X, size.Y)
		if err != nil {
			t.Fatal(err)
		}
		img := image.NewRGBA(image.Rectangle{Max: size})
		now := time.Unix(1700000000, 0)
		for _, step := range []struct {
			page, dialog string
			top, bottom  int
		}{
			{"home", "", 660, 728}, {"devices", "", 65, 132}, {"settings", "", 65, 132},
			{"history", "", 65, 132}, {"history", "clear", 300, 458}, {"history", "", 65, 132},
			{"home", "", 660, 728}, {"home", "picker", 345, 425}, {"home", "", 660, 728},
		} {
			if u.page != step.page {
				u.goTo(step.page)
			}
			u.dialog = step.dialog
			var first []byte
			for _, ms := range []int{0, 40, 150, 250} {
				var ops op.Ops
				scale := float32(factor)
				u.draw(layout.Context{Ops: &ops, Now: now.Add(time.Duration(ms) * time.Millisecond), Source: router.Source(), Constraints: layout.Exact(size), Metric: unit.Metric{PxPerDp: scale, PxPerSp: scale}})
				router.Frame(&ops)
				if err := surface.Frame(&ops); err != nil {
					t.Fatal(err)
				}
				if err := surface.Screenshot(img); err != nil {
					t.Fatal(err)
				}
				strip := img.Pix[step.top*factor*img.Stride : step.bottom*factor*img.Stride]
				if ms == 0 {
					first = bytes.Clone(strip)
				} else if !bytes.Equal(first, strip) {
					t.Errorf("%dx %s/%s moved at %d ms", factor, step.page, step.dialog, ms)
					break
				}
			}
			now = now.Add(time.Second)
		}
		surface.Release()
	}
}
