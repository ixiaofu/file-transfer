//go:build integration

package main

import (
	"filetransfer/mac/transfer"
	"fmt"
	"gioui.org/app"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	go func() { os.Exit(m.Run()) }()
	app.Main()
}

func TestAppKit(t *testing.T) {
	engine := testEngine(t)
	win := new(app.Window)
	win.Option(app.Title("FileTransfer Test"), app.Decorated(false), app.Size(1200, 750))
	u := newUI(win, engine)
	done := make(chan error, 1)
	go func() { done <- u.loop() }()
	wait := func(step int, want int) {
		t.Helper()
		var got int
		for start := time.Now(); time.Since(start) < 6*time.Second; {
			time.Sleep(100 * time.Millisecond)
			got = testUI(step)
			if got == want {
				return
			}
		}
		t.Fatalf("step %d: got %d want %d", step, got, want)
	}
	wait(0, 63)
	t.Log("visible AppKit window, native close/minimize/zoom buttons, menu and drag destination")
	t.Log("native window button center from top", testUI(8))
	checkClick := func(x, y, edge int, expected string) {
		t.Helper()
		clickWindow(x, y, edge)
		status := make(chan string, 1)
		var got string
		for i := 0; i < 12; i++ {
			time.Sleep(50 * time.Millisecond)
			u.post(func() { status <- fmt.Sprintf("%s/%s/%v/%v", u.page, u.dialog, u.showKey, u.tray) })
			select {
			case got = <-status:
			case <-time.After(1600 * time.Millisecond):
				t.Fatal("no frame after click")
			}
			if got == expected {
				return
			}
		}
		t.Fatalf("click %d,%d: got %s expected %s", x, y, got, expected)
	}
	checkClick(1544, 28, 1, "settings//false/true")
	checkClick(1464, 346, 0, "settings//true/true")
	checkClick(1458, 773, 0, "settings//true/false")
	checkClick(1421, 493, 0, "settings/access/true/false")
	checkClick(864, 699, 0, "settings//true/false")
	checkClick(58, 98, 0, "home//true/false")
	checkClick(1460, 695, 1, "history//true/false")
	checkClick(1415, 28, 1, "devices//true/false")
	t.Log("NSWindow mouse events: settings, reveal password, switch, permissions, back, history, devices")
	testUI(1)
	wait(2, 0)
	if !engine.View().Ready {
		t.Fatal("listener stopped on close")
	}
	other := testEngine(t)
	id, err := other.Connect(fmt.Sprintf("127.0.0.1:%d", engine.View().Config.Port), "")
	if err != nil {
		t.Fatal(err)
	}
	if err = other.Text(id, "后台收发"); err != nil || engine.View().Text != "后台收发" {
		t.Fatal(err)
	}
	t.Log("receives while closed")
	testUI(3)
	wait(2, 1)
	testUI(7)
	status := make(chan string, 1)
	time.Sleep(300 * time.Millisecond)
	u.post(func() { status <- u.page })
	if page := <-status; page != "settings" {
		t.Fatal("menu settings", page)
	}
	clickWindow(1030, 562, 0)
	wait(5, 1)
	testUI(6)
	wait(9, 1)
	t.Log("menu reopen, settings, directory chooser and cancel")
	file := filepath.Join(t.TempDir(), "拖入文件.txt")
	if err = os.WriteFile(file, []byte("Finder → FileTransfer"), 0600); err != nil {
		t.Fatal(err)
	}
	if testDrop(file) {
		t.Fatal("drop accepted without online selection")
	}
	engine.Select(engine.View().Devices[0].ID)
	u.post(func() { u.goTo("home") })
	for i := 0; i < 60 && u.b.target.Load().(string) == ""; i++ {
		time.Sleep(50 * time.Millisecond)
	}
	if !testDrop(file) {
		t.Fatal("online drop failed")
	}
	for i := 0; i < 100; i++ {
		v := engine.View()
		if len(v.Tasks) == 1 && v.Tasks[0].State == transfer.Complete {
			break
		}
		time.Sleep(40 * time.Millisecond)
	}
	bytes, err := os.ReadFile(filepath.Join(other.View().Config.Folder, filepath.Base(file)))
	if err != nil || string(bytes) != "Finder → FileTransfer" {
		t.Fatal("file not delivered", err)
	}
	t.Log("private file URL pasteboard: rejected without selection, delivered to selected peer")
	checkClick(1509, 766, 1, "detail//false/true")
	checkClick(58, 98, 0, "home//false/true")
	t.Log("NSWindow mouse events: task row and return")
	for _, x := range []int{657, 929} {
		clickWindow(x, 315, 0)
		wait(5, 1)
		testUI(6)
		wait(9, 1)
	}
	t.Log("NSWindow mouse events: file and folder pickers opened and cancelled")
	other.Disconnect(id)
	for engine.View().Online != 0 {
		time.Sleep(30 * time.Millisecond)
	}
	testUI(4)
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(6 * time.Second):
		u.post(func() {
			status <- fmt.Sprintf("page %s dialog %s quit %v choosing %v", u.page, u.dialog, u.quit, u.choosing)
		})
		select {
		case s := <-status:
			t.Fatal("quit timeout", s)
		case <-time.After(time.Second):
			t.Fatal("quit timeout: no frames")
		}
	}
	if len(engine.View().Tasks) > 0 && engine.View().Tasks[0].State != transfer.Complete {
		t.Fatal("unfinished")
	}
	t.Log("application quit")
}
