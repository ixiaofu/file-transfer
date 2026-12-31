package main

import (
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"filetransfer/win/transfer"
	"gioui.org/app"
	"gioui.org/gpu/headless"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

// Freeze all bytes and speeds. Only the frame clock advances, so a change in
// the sampled areas must come from the animation, not transfer progress.
func TestTransferMotion(t *testing.T) {
	dir := os.Getenv("FT_RENDER")
	if dir == "" {
		t.Skip("set FT_RENDER for the Windows renderer")
	}
	u := newUI(new(app.Window), testEngine(t))
	t.Log("system reduced motion", u.reduced)
	u.page = "home"
	u.height = 992
	u.v.Selected = "peer"
	u.v.Devices = []transfer.Device{{ID: "peer", Name: "MacBook Pro", Model: "MacBook Pro", Online: true, Addr: "192.168.1.20:9000"}}
	task := transfer.Task{ID: "send", Title: "设计稿.psd", Name: "MacBook Pro", Peer: "peer", State: transfer.Active, Sent: true, Bytes: 24 << 20, Total: 48 << 20, Items: []transfer.Item{{Entry: transfer.Entry{Path: "设计稿.psd", Size: 48 << 20}, Offset: 24 << 20}}}
	u.v.Tasks = []transfer.Task{task}
	display, err := headless.NewWindow(1586, 992)
	if err != nil {
		t.Fatal(err)
	}
	defer display.Release()
	frame := func(ms int64, name string) *image.RGBA {
		t.Helper()
		u.now = time.UnixMilli(ms)
		u.hits = nil
		u.transferMotion = false
		u.g = layout.Context{Ops: new(op.Ops), Now: u.now, Constraints: layout.Exact(image.Pt(1586, 992)), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}}
		u.header()
		if u.page == "detail" {
			u.detail()
		} else {
			u.home()
		}
		if err := display.Frame(u.g.Ops); err != nil {
			t.Fatal(err)
		}
		img := image.NewRGBA(image.Rect(0, 0, 1586, 992))
		if err := display.Screenshot(img); err != nil {
			t.Fatal(err)
		}
		if name != "" {
			f, err := os.Create(filepath.Join(dir, name+".png"))
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			if err := png.Encode(f, img); err != nil {
				t.Fatal(err)
			}
		}
		return img
	}
	check := func(a, b *image.RGBA, r image.Rectangle, moving bool) {
		t.Helper()
		n := 0
		for y := r.Min.Y; y < r.Max.Y; y++ {
			for x := r.Min.X; x < r.Max.X; x++ {
				// Ignore subpixel rounding in the GPU glyph/clip atlas.
				p, q := a.RGBAAt(x, y), b.RGBAAt(x, y)
				if max(p.R, q.R)-min(p.R, q.R) > 6 || max(p.G, q.G)-min(p.G, q.G) > 6 || max(p.B, q.B)-min(p.B, q.B) > 6 {
					n++
				}
			}
		}
		if moving && n < 20 || !moving && n != 0 {
			t.Fatalf("region %v changed pixels %d, expected motion %t", r, n, moving)
		}
	}
	band := image.Rect(501, 185, 1080, 270)
	bar := image.Rect(836, 756, 1028, 776)
	for _, reduced := range []bool{false, true} {
		u.reduced = reduced
		a, b := frame(0, ""), frame(500, "")
		check(a, b, band, true)
		check(a, b, bar, true)
		check(a, b, image.Rect(530, 110, 1060, 178), false)
		u.v.Tasks[0].State = transfer.Paused
		check(frame(0, ""), frame(500, ""), bar, false)
		if u.transferMotion {
			t.Fatal("paused motion")
		}
		u.v.Tasks[0].State = transfer.Active
	}
	u.reduced = false
	// Verify a long illuminated wake, not just the head. Test both
	// directions against the actual background at the same clock time.
	for _, reduced := range []bool{false, true} {
		u.reduced = reduced
		for _, sent := range []bool{true, false} {
			u.v.Tasks[0].Sent = sent
			dir, name := 1, "sending"
			if !sent {
				dir, name = -1, "receiving"
			}
			if reduced {
				name += "-reduced"
			}
			u.v.Tasks[0].State = transfer.Pending
			background := frame(0, "")
			u.v.Tasks[0].State = transfer.Active
			a := frame(0, name)
			// The central head is at (793,252). The former 54px tail
			// cannot illuminate this interval 60–83px behind the head.
			energy := func(side, from int) int {
				value := 0
				for dx := from; dx < from+24; dx++ {
					x := 793 + dx*side
					y := 228 - int(math.Round(24*math.Cos(2*math.Pi*float64(x-356)/874)))
					for j := -1; j <= 1; j++ {
						p := a.RGBAAt(x, y+j)
						b := background.RGBAAt(x, y+j)
						value += int(math.Abs(float64(p.R)-float64(b.R)) + math.Abs(float64(p.G)-float64(b.G)) + math.Abs(float64(p.B)-float64(b.B)))
					}
				}
				return value / 72
			}
			back, front := energy(-dir, 60), energy(dir, 16)
			t.Logf("%s: tail delta %d, opposite %d", name, back, front)
			if back < front+65 || front > 10 {
				t.Errorf("%s: missing or reversed tail", name)
			}
		}
	}
	u.v.Tasks[0].Sent = true
	u.reduced = false
	// At t=0 a particle on each lane is centered above x=793. At
	// t=100ms it should be 56px to the right / 44px to the left.
	recv := task
	recv.Sent = false
	recv.ID = "receive"
	u.v.Tasks = append(u.v.Tasks, recv)
	u.v.Slots = 2
	u.v.Tasks[0].Rate = 62 << 20
	u.v.Tasks[1].Rate = 38 << 20
	a, b := frame(0, "motion-0"), frame(100, "motion-100")
	for _, p := range []image.Point{{849, 243}, {749, 258}} {
		if b.RGBAAt(p.X, p.Y).R < 220 || a.RGBAAt(p.X, p.Y).R > 220 {
			t.Errorf("missing directional particle at %v: %v -> %v", p, a.RGBAAt(p.X, p.Y), b.RGBAAt(p.X, p.Y))
		}
	}
	// Extra snapshots of the same transfer clock for cross-platform comparisons.
	for _, ms := range []int64{250, 500, 750, 1000, 1250, 1500} {
		frame(ms, fmt.Sprintf("motion-%d", ms))
	}
	u.reduced = true
	frame(500, "motion-reduced")
	u.reduced = false
	u.page, u.task = "detail", "receive"
	check(frame(0, ""), frame(450, "motion-detail"), image.Rect(618, 517, 1388, 538), true)
	u.page = "home"
	u.v.Selected = ""
	check(frame(0, "incoming"), frame(500, "incoming-500"), band, true)
	check(frame(0, ""), frame(500, ""), bar, true)
	u.v.Selected = "peer"
	u.v.Tasks = u.v.Tasks[:1]
	for _, state := range []string{transfer.Interrupted, transfer.Failed, transfer.Pending, transfer.Queued, transfer.Complete} {
		u.v.Tasks[0].State = state
		check(frame(0, ""), frame(500, ""), band, false)
		if u.transferMotion {
			t.Fatal("unexpected motion", state)
		}
	}
	u.v.Tasks[0].Finished = time.UnixMilli(0)
	check(frame(100, "motion-done"), frame(750, "motion-end"), image.Rect(830, 736, 890, 796), true)
	if u.transferMotion {
		t.Fatal("completion effect did not end")
	}
}

// No calls to Invalidate here: the native window must keep redrawing without
// mouse input or explicit requests from the test while the transfer runs.
func TestLiveTransferFrames(t *testing.T) {
	if os.Getenv("FT_RENDER") == "" {
		t.Skip("Windows desktop integration")
	}
	a, b := testEngine(t), testEngine(t)
	id, err := a.Connect(fmt.Sprintf("127.0.0.1:%d", b.View().Config.Port), "")
	if err != nil {
		t.Fatal(err)
	}
	a.Select(id)
	path := filepath.Join(t.TempDir(), "frame-test.bin")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	err = f.Truncate(128 << 20)
	f.Close()
	if err != nil {
		t.Fatal(err)
	}
	w := new(app.Window)
	w.Option(app.Title("FileTransfer motion test"), app.Decorated(false), app.Size(1060, 664))
	u := newUI(w, a)
	result := make(chan error, 1)
	go func() {
		defer func() { u.post(func() { u.action("quit") }) }()
		time.Sleep(500 * time.Millisecond)
		key, err := a.Send(id, []string{path})
		if err != nil {
			result <- err
			return
		}
		var first, last time.Time
		frames := 0
		deadline := time.After(30 * time.Second)
		for {
			observed := make(chan string, 1)
			u.result <- func() {
				state := ""
				if task := u.find(key); task != nil {
					state = task.State
					if state == transfer.Active && u.now.After(last) {
						if first.IsZero() {
							first = u.now
						}
						frames++
						last = u.now
					}
				}
				observed <- state
			}
			select {
			case state := <-observed:
				if state == transfer.Complete {
					t.Logf("128 MiB transferred; %d distinct active window frames in %v", frames, last.Sub(first))
					if frames < 2 {
						result <- fmt.Errorf("only %d active frames", frames)
					} else {
						result <- nil
					}
					return
				}
				if state == transfer.Failed || state == transfer.Interrupted {
					result <- fmt.Errorf("transfer %s", state)
					return
				}
			case <-deadline:
				result <- fmt.Errorf("frame or transfer timeout")
				return
			}
			time.Sleep(time.Millisecond * 5)
		}
	}()
	if err := u.loop(); err != nil {
		t.Fatal(err)
	}
	if err := <-result; err != nil {
		t.Fatal(err)
	}
}
