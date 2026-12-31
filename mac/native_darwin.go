package main

/*
#cgo CFLAGS: -x objective-c -fobjc-arc -fblocks -Wno-deprecated-declarations
#cgo LDFLAGS: -framework AppKit -framework CoreText -framework Network -framework IOKit
#include "bridge.h"
*/
import "C"

import (
	"encoding/json"
	"errors"
	"filetransfer/mac/transfer"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"unsafe"

	"golang.org/x/sys/unix"
)

type nativeEvent struct {
	kind, target string
	files        []string
}
type bridge struct {
	suspend          func(string)
	events           chan nativeEvent
	redraw           func()
	view             func() transfer.View
	target, menuData atomic.Value
	drag             string
}

var current atomic.Pointer[bridge]

func (b *bridge) install(view uintptr) {
	current.Store(b)
	C.ftInstall(C.uintptr_t(view))
}
func (b *bridge) post(ev nativeEvent) {
	select {
	case b.events <- ev:
		go b.redraw()
	default:
	}
}

//export ftEvent
func ftEvent(action *C.char, payload *C.char) C.int {
	b := current.Load()
	if b == nil {
		return 0
	}
	ev := nativeEvent{kind: C.GoString(action)}
	if payload != nil {
		if err := json.Unmarshal([]byte(C.GoString(payload)), &ev.files); err != nil {
			return 0
		}
	}
	switch ev.kind {
	case "network-blocked", "network-error":
		// A hidden window can stop receiving frame events.
		b.target.Store("")
		b.suspend("本地网络不可用，请检查访问权限")
	case "enter":
		b.drag = b.target.Load().(string)
		if b.drag == "" || len(ev.files) == 0 {
			return 0
		}
		ev.target = b.drag
	case "over", "drop":
		ev.target = b.drag
		if b.drag == "" || b.drag != b.target.Load().(string) {
			b.drag = ""
			b.post(nativeEvent{kind: "leave"})
			return 0
		}
		if ev.kind == "over" {
			return 1
		}
		b.drag = ""
	case "leave":
		b.drag = ""
	}
	b.post(ev)
	return 1
}

//export ftMenuState
func ftMenuState() *C.char {
	b := current.Load()
	if b == nil {
		return C.CString("[]")
	}
	v := b.view()
	var up, down int64
	for _, t := range v.Tasks {
		if t.Sent {
			up += t.Rate
		} else {
			down += t.Rate
		}
	}
	data, _ := json.Marshal([]string{b.menuData.Load().(string), rate(up), rate(down), v.Config.Folder, either(v.Ready, "本机就绪", "本机未就绪")})
	return C.CString(string(data))
}

func readNative(p *C.char) string {
	if p == nil {
		return ""
	}
	defer C.free(unsafe.Pointer(p))
	return C.GoString(p)
}
func withString(s string, fn func(*C.char)) {
	p := C.CString(s)
	defer C.free(unsafe.Pointer(p))
	fn(p)
}
func fontPath(name string) (path string) {
	withString(name, func(p *C.char) { path = readNative(C.ftFont(p)) })
	return
}

var deviceModel = sync.OnceValue(func() string {
	name := readNative(C.ftModel())
	for _, kind := range []string{"MacBook Air", "MacBook Pro", "MacBook", "iMac", "Mac mini", "Mac Studio", "Mac Pro"} {
		if strings.HasPrefix(name, kind) {
			return kind
		}
	}
	model, _ := unix.Sysctl("hw.model")
	for _, kind := range []string{"MacBookAir", "MacBookPro", "MacBook", "iMac", "Macmini", "MacPro"} {
		if strings.HasPrefix(model, kind) {
			return strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(kind, "MacBookAir", "MacBook Air"), "MacBookPro", "MacBook Pro"), "Macmini", "Mac mini")
		}
	}
	return "Mac"
})

func systemFolder() string { home, _ := os.UserHomeDir(); return filepath.Join(home, "Downloads") }
func reducedMotion() bool  { return C.ftReduced() != 0 }
func showPrivacy()         { C.ftPrivacy() }
func probe()               { C.ftProbe() }
func hideWindow()          { C.ftHide() }
func info(text string) {
	fmt.Fprintln(os.Stderr, text)
	withString(text, func(p *C.char) { C.ftAlert(p) })
}
func (u *ui) copy(s string) {
	withString(s, func(p *C.char) { C.ftCopy(p, C.size_t(len(s))) })
}
func openFolder(path string) error {
	st, err := os.Stat(path)
	if err != nil {
		return errors.New("原位置未找到文件")
	}
	var reveal C.int
	if !st.IsDir() {
		reveal = 1
	}
	withString(path, func(p *C.char) { C.ftOpen(p, reveal) })
	return nil
}
func (u *ui) picker(cmd string) {
	if u.choosing {
		return
	}
	u.choosing = true
	u.pickID = u.v.Selected
	var k C.int
	switch cmd {
	case "folders":
		k = 1
	case "directory":
		k = 2
	}
	C.ftPanel(k)
}
func singleInstance(dir string) (func(), error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(filepath.Join(dir, "app.lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	if err = unix.Flock(int(f.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		f.Close()
		return nil, errors.New("FileTransfer 已在运行，请从菜单栏打开")
	}
	return func() { f.Close() }, nil
}
