package main

import (
	"filetransfer/win/transfer"
	"fmt"
	"gioui.org/app"
	"golang.org/x/sys/windows"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

func TestNativeWindow(t *testing.T) {
	if os.Getenv("FT_RENDER") == "" {
		t.Skip("Windows desktop integration")
	}
	engine := testEngine(t)
	w := new(app.Window)
	w.Option(app.Title("FileTransfer UI test"), app.Decorated(false), app.Size(1060, 664))
	u := newUI(w, engine)
	go func() { time.Sleep(3 * time.Second); u.b.post(nativeEvent{kind: "exit"}) }()
	if err := u.loop(); err != nil {
		t.Fatal(err)
	}
	t.Log("HWND", u.b.hwnd, "OLE", u.b.ole, "drop", u.b.registered, "tray", u.b.tray)
	if u.b.hwnd == 0 || !u.b.registered {
		t.Fatal("no native drop target")
	}
}
func TestEXE(t *testing.T) {
	exe := os.Getenv("FT_EXE")
	if exe == "" {
		t.Skip("set FT_EXE to test binary")
	}
	dir := t.TempDir()
	appdata := filepath.Join(dir, "FileTransfer")
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := l.Addr().(*net.TCPAddr).Port
	l.Close()
	e, err := transfer.Open(appdata, dir, "windows-desktop", port)
	if err != nil {
		t.Fatal(err)
	}
	cfg := e.View().Config
	cfg.Tray = false
	pass := "ft-local-test"
	if err := e.Apply(cfg, &pass); err != nil {
		t.Fatal(err)
	}
	e.Close()
	child := exec.Command(exe)
	child.Stdout = os.Stdout
	child.Stderr = os.Stderr
	child.Env = append(os.Environ(), "APPDATA="+dir)
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	defer child.Process.Kill()
	t.Log("started pid", child.Process.Pid, "port", port)
	var window uintptr
	seen := map[uint32]uintptr{}
	cb := syscall.NewCallback(func(h, p uintptr) uintptr {
		var pid uint32
		uiCall("GetWindowThreadProcessId", h, uintptr(unsafe.Pointer(&pid)))
		seen[pid] = h
		if int(pid) == child.Process.Pid {
			var name [256]uint16
			uiCall("GetWindowTextW", h, uintptr(unsafe.Pointer(&name[0])), 256)
			t.Logf("window name %q style %x visible %v", syscall.UTF16ToString(name[:]), uiCall("GetWindowLongW", h, 0xffffffF0), uiCall("IsWindowVisible", h))
			if syscall.UTF16ToString(name[:]) != "FileTransfer" {
				return 1
			}

			window = h
			return 0
		}
		return 1
	})
	for start := time.Now(); time.Since(start) < 2*time.Second && window == 0; {
		time.Sleep(150 * time.Millisecond)
		uiCall("EnumWindows", cb, 0)
	}
	if window == 0 {
		conn, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), time.Second)
		if conn != nil {
			conn.Close()
		}
		t.Fatal("application not visible", seen[uint32(child.Process.Pid)], "listening", err, "process count", len(seen))
	}
	b := testEngine(t)
	id, err := b.Connect(fmt.Sprintf("127.0.0.1:%d", port), pass)
	if err != nil {
		t.Fatal(err)
	}
	if err = b.Text(id, "来自另一台设备的消息"); err != nil {
		t.Fatal(err)
	}
	f := filepath.Join(t.TempDir(), "开发验收.txt")
	os.WriteFile(f, []byte("test OK"), 0600)
	_, err = b.Send(id, []string{f})
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 120; i++ {
		if data, err := os.ReadFile(filepath.Join(dir, "开发验收.txt")); err == nil && string(data) == "test OK" {
			break
		}
		if i == 119 {
			t.Fatal("file not received")
		}
		time.Sleep(100 * time.Millisecond)
	}
	time.Sleep(time.Second)
	checkWindowDPI(t, window)
	t.Logf("window before closing style %x visible %v", uiCall("GetWindowLongW", window, 0xfffffff0), uiCall("IsWindowVisible", window))
	uiCall("PostMessageW", window, 0x10, 0, 0)
	wait := make(chan error, 1)
	go func() { wait <- child.Wait() }()
	select {
	case err := <-wait:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(6 * time.Second):
		t.Fatal("close timeout")
	}
	t.Log("EXE launched, window", window, "text ack, file saved, closed")
}

func checkWindowDPI(t *testing.T, hwnd uintptr) {
	t.Helper()
	if user.NewProc("GetWindowDpiAwarenessContext").Find() != nil {
		return
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	ctx := uiCall("GetWindowDpiAwarenessContext", hwnd)
	if uiCall("GetAwarenessFromDpiAwarenessContext", ctx) != 2 {
		t.Fatal("window is not per-monitor DPI aware")
	}
	old := uiCall("SetThreadDpiAwarenessContext", ctx)
	defer uiCall("SetThreadDpiAwarenessContext", old)
	work := monitorWork(uiCall("MonitorFromWindow", hwnd, 2))
	var r windows.Rect
	if uiCall("GetWindowRect", hwnd, uintptr(unsafe.Pointer(&r))) == 0 || work.Empty() {
		t.Fatal("no native window bounds")
	}
	size := minimumWindow(work.Size(), windowScale(hwnd))
	t.Logf("per-monitor scale %.2f work %v window %+v min %v", windowScale(hwnd), work, r, size)
	if int(r.Left) < work.Min.X || int(r.Top) < work.Min.Y || int(r.Right) > work.Max.X || int(r.Bottom) > work.Max.Y {
		t.Fatal("window exceeds monitor work area")
	}
}
