package main

import (
	"filetransfer/win/transfer"
	"gioui.org/app"
	"gioui.org/f32"
	"gioui.org/gpu/headless"
	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"image"
	"image/png"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

func testEngine(t *testing.T) *transfer.Engine {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	ln.Close()
	e, err := transfer.Open(t.TempDir(), t.TempDir(), "windows-desktop", port)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(e.Close)
	return e
}
func TestRender(t *testing.T) {
	if os.Getenv("FT_RENDER") == "" {
		t.Skip("set FT_RENDER to render the Windows screens")
	}
	a := testEngine(t)
	b := testEngine(t)
	w := new(app.Window)
	u := newUI(w, a)
	display, err := headless.NewWindow(1586, 992)
	if err != nil {
		t.Fatal(err)
	}
	defer display.Release()
	var router input.Router
	render := func(name string) {
		var ops op.Ops
		u.draw(layout.Context{Ops: &ops, Now: time.Now(), Source: router.Source(), Constraints: layout.Exact(image.Pt(1586, 992)), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}})
		router.Frame(&ops)
		if name == "" {
			return
		}
		if err := display.Frame(&ops); err != nil {
			t.Fatal(err)
		}
		img := image.NewRGBA(image.Rect(0, 0, 1586, 992))
		if err := display.Screenshot(img); err != nil {
			t.Fatal(err)
		}
		f, err := os.Create(filepath.Join(os.Getenv("FT_RENDER"), name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(f, img); err != nil {
			t.Fatal(err)
		}
		f.Close()
	}
	click := func(x, y float32) {
		p := f32.Pt(x, y)
		router.Queue(pointer.Event{Kind: pointer.Move, Position: p}, pointer.Event{Kind: pointer.Press, Buttons: pointer.ButtonPrimary, Position: p}, pointer.Event{Kind: pointer.Release, Position: p})
		render("")
	}
	render("07")
	click(1024, 338)
	render("")
	router.Queue(key.EditEvent{Text: "127.0.0.1"})
	render("")
	render("")
	if u.ip.Text() != "127.0.0.1" {
		t.Fatalf("address focus/input: %q", u.ip.Text())
	}
	click(1335, 29)
	if u.page != "settings" {
		t.Fatal("settings click", u.page, u.mouse)
	}
	render("05")
	u.localPort.SetText(strconv.Itoa(b.View().Config.Port))
	u.apply()
	if u.problem == "" || !a.View().Ready {
		t.Fatal("port conflict lost original listener")
	}
	render("18")
	u.problem = ""
	click(59, 98)
	render("08")
	addr := "127.0.0.1:" + strconv.Itoa(b.View().Config.Port)
	id, err := a.Connect(addr, "")
	if err != nil {
		t.Fatal(err)
	}
	a.Select(id)
	for len(b.View().Devices) == 0 {
		time.Sleep(time.Millisecond)
	}
	other := b.View().Devices[0].ID
	b.Text(other, "传输已就绪。\n请发送本次测试数据。")
	u.draft.SetText("完整保留空格与换行。\n第三行也可以输入文本。")
	u.goTo("devices")
	render("02")
	click(1020, 897)
	render("device-code")
	if u.dialog != "devicecode" || len(u.codeBits) == 0 {
		t.Fatal("device code unavailable", u.localAddr, u.codeError)
	}
	click(1014, 224)
	render("")
	if u.dialog != "" || len(u.codeBits) != 0 {
		t.Fatal("device code was not dismissed")
	}

	u.goTo("home")
	render("09")
	for _, x := range []float32{1200, 1260, 1290, 1335, 1369} {
		click(x, 695)
		if u.page != "home" || u.at() != "" {
			t.Fatalf("counter at %.0f: %s %s", x, u.page, u.at())
		}
	}
	click(1450, 695)
	if u.page != "history" {
		t.Fatalf("history button opened %q", u.page)
	}
	t.Log("PASS: count is static, separate history button works")
	u.goTo("home")
	render("")
	click(690, 606)
	for i := 0; i < 40 && b.View().Text == ""; i++ {
		time.Sleep(time.Millisecond * 10)
		render("")
	}
	if b.View().Text != u.draft.Text() {
		t.Fatal("text button did not deliver the complete draft")
	}
	render("35")
	dir := filepath.Join(t.TempDir(), "项目源码")
	os.Mkdir(dir, 0700)
	os.WriteFile(filepath.Join(dir, ".gitignore"), []byte("test"), 0600)
	os.WriteFile(filepath.Join(dir, "设计文件.psd"), make([]byte, 38<<20), 0600)
	os.WriteFile(filepath.Join(dir, "冰岛航拍.mov"), make([]byte, 54<<20), 0600)
	k, err := a.Send(id, []string{dir})
	if err != nil {
		t.Fatal(err)
	}
	_, err = b.Send(other, []string{filepath.Join(dir, "设计文件.psd")})
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 38; i++ {
		v := a.View()
		if len(v.Tasks) > 1 && v.Tasks[0].Bytes > 0 && v.Tasks[1].Bytes > 0 {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	time.Sleep(35 * time.Millisecond)
	render("01")
	u.task = k
	u.goTo("detail")
	render("37")
	a.Pause(k)
	render("21")
	u.dialog = "exit"
	render("30")
	u.dialog = ""
	if err := a.Resume(k); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 240; i++ {
		v := a.View()
		if len(v.Tasks) == 2 && v.Tasks[0].Ended() && v.Tasks[1].Ended() {
			break
		}
		time.Sleep(time.Millisecond * 30)
	}
	u.goTo("history")
	render("04")
	for _, task := range a.View().Tasks {
		if task.State != transfer.Complete {
			t.Fatal(task.State, task.Reason)
		}
		if !task.Sent {
			u.task = task.ID
			u.goTo("detail")
			render("26")
		}
	}
	u.goTo("history")
	u.dialog = "clear"
	render("27")
	u.goTo("home")
	wide, err := headless.NewWindow(1920, 992)
	if err != nil {
		t.Fatal(err)
	}
	var ops op.Ops
	u.draw(layout.Context{Ops: &ops, Now: time.Now(), Source: router.Source(), Constraints: layout.Exact(image.Pt(1920, 992)), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}})
	if u.extra != 167 {
		t.Fatal("unexpected panel width", u.extra)
	}
	if err = wide.Frame(&ops); err != nil {
		t.Fatal(err)
	}
	wideShot := image.NewRGBA(image.Rect(0, 0, 1920, 992))
	if err = wide.Screenshot(wideShot); err != nil {
		t.Fatal(err)
	}
	wide.Release()
	output, err := os.Create(filepath.Join(os.Getenv("FT_RENDER"), "wide.png"))
	if err != nil {
		t.Fatal(err)
	}
	if err = png.Encode(output, wideShot); err != nil {
		t.Fatal(err)
	}
	output.Close()
	u.dialog = "picker"
	render("10")
	u.dialog = ""
	u.native(nativeEvent{kind: "enter", target: id, files: []string{dir, filepath.Join(dir, "设计文件.psd")}})
	render("12")
	u.native(nativeEvent{kind: "leave"})
	a.Disconnect(id)
	for i := 0; i < 80 && a.View().Online != 0; i++ {
		time.Sleep(time.Millisecond * 5)
	}
	render("11")
	if u.b.target.Load().(string) != "" {
		t.Fatal("drag target still enabled offline")
	}

	u.goTo("history")
	u.history.SetText("missing")
	render("43")
	u.history.SetText("")
	u.action("erase")
	render("28")
	id, err = a.Connect(addr, "")
	if err != nil {
		t.Fatal(err)
	}
	interrupted, err := a.Send(id, []string{dir})
	if err != nil {
		t.Fatal(err)
	}
	for deadline := time.Now().Add(4 * time.Second); time.Now().Before(deadline); {
		if a.View().Tasks[0].Bytes > 4<<20 {
			break
		}
		time.Sleep(time.Millisecond)
	}
	a.Disconnect(id)
	for a.View().Online > 0 {
		time.Sleep(time.Millisecond)
	}
	item := a.View().Tasks[0]
	if item.ID != interrupted || item.State != transfer.Interrupted || item.Bytes == 0 {
		t.Fatal("missing checkpoint", item.State)
	}
	u.notice = ""
	u.task = interrupted
	u.goTo("detail")
	render("03")
	click(892, 361)
	for i := 0; i < 80 && u.dialog == ""; i++ {
		time.Sleep(3 * time.Millisecond)
		render("")
	}
	if u.dialog != "offline" {
		t.Fatal("missing offline recovery alert", u.dialog)
	}
	render("24")
	u.goTo("history")
	u.action("erase")
	if len(a.View().Tasks) != 1 {
		t.Fatal("cleared interrupted record")
	}
	u.goTo("devices")
	u.ip.SetText("127.0.0.1")
	u.port.SetText(strconv.Itoa(b.View().Config.Port))
	u.pass.SetText("wrong")
	u.connect()
	for i := 0; i < 100 && u.linking; i++ {
		time.Sleep(10 * time.Millisecond)
		render("")
	}
	if u.problem == "" {
		t.Fatal("missing password warning")
	}
	render("15")
	tray, err := renderTray(a.View(), u.address())
	if err != nil {
		t.Fatal(err)
	}
	file, err := os.Create(filepath.Join(os.Getenv("FT_RENDER"), "29.png"))
	if err != nil {
		t.Fatal(err)
	}
	if err = png.Encode(file, tray.normal); err != nil {
		t.Fatal(err)
	}
	file.Close()
}
