//go:build windows && amd64

package main

import (
	"crypto/sha256"
	"errors"
	"filetransfer/win/transfer"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user       = windows.NewLazySystemDLL("user32.dll")
	kernel     = windows.NewLazySystemDLL("kernel32.dll")
	ole        = windows.NewLazySystemDLL("ole32.dll")
	shell      = windows.NewLazySystemDLL("shell32.dll")
	comctl     = windows.NewLazySystemDLL("comctl32.dll")
	moveMemory = windows.NewLazySystemDLL("ntdll.dll").NewProc("RtlMoveMemory")
)

func wide(s string) *uint16 { v, _ := windows.UTF16PtrFromString(s); return v }

//go:uintptrescapes
func call(d *windows.LazyDLL, name string, args ...uintptr) uintptr {
	r, _, _ := d.NewProc(name).Call(args...)
	return r
}

//go:uintptrescapes
func uiCall(s string, a ...uintptr) uintptr { return call(user, s, a...) }
func info(s string) {
	uiCall("MessageBoxW", 0, uintptr(unsafe.Pointer(wide(s))), uintptr(unsafe.Pointer(wide("FileTransfer"))), 0x10)
}
func systemFolder() string {
	f, err := windows.KnownFolderPath(windows.FOLDERID_Downloads, 0)
	if err == nil {
		return f
	}
	h, _ := os.UserHomeDir()
	return filepath.Join(h, "Downloads")
}
func deviceModel() string {
	var power [12]byte
	if call(kernel, "GetSystemPowerStatus", uintptr(unsafe.Pointer(&power))) != 0 && power[1] != 255 && power[1]&128 == 0 {
		return "windows-laptop"
	}
	return "windows-desktop"
}
func openFolder(p string) error {
	f, err := os.Stat(p)
	if err != nil {
		return errors.New("原位置未找到文件")
	}
	if !f.IsDir() {
		p = filepath.Dir(p)
	}
	if call(shell, "ShellExecuteW", 0, uintptr(unsafe.Pointer(wide("open"))), uintptr(unsafe.Pointer(wide(p))), 0, 0, 1) <= 32 {
		return errors.New("无法打开保存目录")
	}
	return nil
}
func clipboardText(hwnd uintptr, s string) bool {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	u, err := windows.UTF16FromString(s)
	if err != nil || uiCall("OpenClipboard", hwnd) == 0 {
		return false
	}
	defer uiCall("CloseClipboard")
	size := uintptr(len(u) * 2)
	h := call(kernel, "GlobalAlloc", 2, size)
	if h == 0 {
		return false
	}
	buf := call(kernel, "GlobalLock", h)
	if buf == 0 {
		call(kernel, "GlobalFree", h)
		return false
	}
	moveMemory.Call(buf, uintptr(unsafe.Pointer(&u[0])), size)
	call(kernel, "GlobalUnlock", h)
	if uiCall("EmptyClipboard") == 0 || uiCall("SetClipboardData", 13, h) == 0 {
		call(kernel, "GlobalFree", h)
		return false
	}
	return true
}

// COM interfaces used by the Windows common item dialog and IDropTarget.
type comObject struct{ methods *[32]uintptr }

//go:uintptrescapes
func invoke(obj *comObject, index int, args ...uintptr) int32 {
	r, _, _ := syscall.SyscallN(obj.methods[index], append([]uintptr{uintptr(unsafe.Pointer(obj))}, args...)...)
	return int32(r)
}
func guid(s string) windows.GUID { v, _ := windows.GUIDFromString(s); return v }
func choose(hwnd uintptr, dirs, many bool) ([]string, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if int32(call(ole, "OleInitialize", 0)) < 0 {
		return nil, errors.New("无法初始化文件选择器")
	}
	defer call(ole, "OleUninitialize")
	class := guid("{DC1C5A9C-E88A-4DDE-A5A1-60F82A20AEF7}")
	iid := guid("{D57C7288-D4AD-4768-BE02-9D969532D960}")
	var dialog, items *comObject
	fail := errors.New("无法打开文件选择器")
	if int32(call(ole, "CoCreateInstance", uintptr(unsafe.Pointer(&class)), 0, 1, uintptr(unsafe.Pointer(&iid)), uintptr(unsafe.Pointer(&dialog)))) < 0 {
		return nil, fail
	}
	defer invoke(dialog, 2)
	flags := uintptr(0x40 | 0x800 | 0x1000 | 8 | 0x02000000)
	if dirs {
		flags |= 0x20
	}
	if many {
		flags |= 0x200
	}
	if invoke(dialog, 9, flags) < 0 {
		return nil, fail
	}
	hr := invoke(dialog, 3, hwnd)
	if uint32(hr) == 0x800704c7 {
		return nil, nil
	}
	if hr < 0 {
		return nil, fail
	}
	if invoke(dialog, 27, uintptr(unsafe.Pointer(&items))) < 0 {
		return nil, fail
	}
	defer invoke(items, 2)
	var n uint32
	if invoke(items, 7, uintptr(unsafe.Pointer(&n))) < 0 {
		return nil, fail
	}
	var result []string
	for i := uint32(0); i < n; i++ {
		var item *comObject
		var name *uint16
		if invoke(items, 8, uintptr(i), uintptr(unsafe.Pointer(&item))) < 0 {
			return nil, fail
		}
		hr = invoke(item, 5, 0x80058000, uintptr(unsafe.Pointer(&name)))
		invoke(item, 2)
		if hr < 0 {
			return nil, fail
		}
		result = append(result, windows.UTF16PtrToString(name))
		windows.CoTaskMemFree(unsafe.Pointer(name))
	}
	return result, nil
}

type nativeEvent struct {
	kind, target string
	files        []string
}
type notification struct {
	Size               uint32
	Window             uintptr
	ID, Flags, Message uint32
	Icon               uintptr
	Tip                [128]uint16
	State, Mask        uint32
	Info               [256]uint16
	Timeout            uint32
	Title              [64]uint16
	InfoFlags          uint32
	GUID               windows.GUID
	Balloon            uintptr
}
type bridge struct {
	pendingMinimum        image.Point
	hwnd                  uintptr
	icon                  notification
	target                atomic.Value
	menuData              atomic.Value
	menu                  *trayMenu
	view                  func() transfer.View
	events                chan nativeEvent
	redraw                func()
	drag                  string
	registered, ole, tray bool
}

var native *bridge

const trayMessage = 0x8000 + 33

func (b *bridge) post(n nativeEvent) {
	select {
	case b.events <- n:
		go b.redraw()
	default:
	}
}
func (b *bridge) show() {
	uiCall("ShowWindow", b.hwnd, 5)
	uiCall("SetForegroundWindow", b.hwnd)
	go b.redraw()
}
func (b *bridge) hide() { uiCall("ShowWindow", b.hwnd, 0) }
func (b *bridge) popup() {
	m := uiCall("CreatePopupMenu")
	if m == 0 {
		return
	}
	defer uiCall("DestroyMenu", m)
	v := b.view()
	addr := b.menuData.Load().(string)
	b.menu, _ = renderTrayAt(v, addr, trayScale(b.hwnd))
	if b.menu != nil {
		b.menu.prepare()
		defer func() { b.menu = nil }()
	}
	var up, dn int64
	for _, t := range v.Tasks {
		if t.Sent {
			up += t.Rate
		} else {
			dn += t.Rate
		}
	}
	names := []string{titleTip(rate(up), rate(dn)), "", "打开主界面", "打开接收目录", "复制本机地址", "本机设置", "", "退出 FileTransfer"}
	for i, s := range names {
		flag := uintptr(0)
		if i == 0 {
			flag = 1
		}
		if s == "" {
			flag = 0x800
		}
		if b.menu != nil {
			flag = 0x100
			if i == 0 || s == "" {
				flag |= 1
			}
			uiCall("AppendMenuW", m, flag, uintptr(i+1), uintptr(i+1))
		} else {
			uiCall("AppendMenuW", m, flag, uintptr(i+1), uintptr(unsafe.Pointer(wide(s))))
		}
	}
	var pt [2]int32
	uiCall("GetCursorPos", uintptr(unsafe.Pointer(&pt)))
	uiCall("SetForegroundWindow", b.hwnd)
	pick := uiCall("TrackPopupMenu", m, 0x102, uintptr(pt[0]), uintptr(pt[1]), 0, b.hwnd, 0)
	uiCall("PostMessageW", b.hwnd, 0, 0, 0)
	if pick >= 3 && pick <= 8 {
		b.show()
		b.post(nativeEvent{kind: []string{"home", "folder", "copy", "settings", "", "exit"}[pick-3]})
	}
}

var subclass uintptr

func init() {
	subclass = syscall.NewCallback(func(h, msg, w, l, id, data uintptr) uintptr {
		b := native
		if msg == 0x02e0 && l != 0 { // WM_DPICHANGED
			return b.dpiChanged(h, msg, w, l)
		}
		if msg == 0x0024 && l != 0 { // WM_GETMINMAXINFO
			result := call(comctl, "DefSubclassProc", h, msg, w, l)
			b.trackSize(h, l)
			return result
		}
		if msg == 0x007e || msg == 0x0232 || (msg == 0x001a && w == 0x002f) { // display, end of move, work area
			b.fitMonitor()
		}
		if b.menu != nil && b.menu.dispatch(msg, l) {
			return 1
		}
		if msg == 0x001A || (msg == 0x001C && w != 0) { // WM_SETTINGCHANGE or WM_ACTIVATEAPP
			b.post(nativeEvent{kind: "motion-preference"})
		}
		if msg == trayMessage {
			switch l {
			case 0x202, 0x203:
				b.show()
				b.post(nativeEvent{kind: "home"})
			case 0x205:
				b.popup()
			}
			return 0
		}
		if msg == 0x233 {
			files := dropFiles(w)
			call(shell, "DragFinish", w)
			if target := b.target.Load().(string); target != "" {
				b.post(nativeEvent{kind: "drop", target: target, files: files})
			}
			return 0
		}
		if msg == 0x2 && b != nil {
			b.remove()
		}
		return call(comctl, "DefSubclassProc", h, msg, w, l)
	})
}

func (b *bridge) install() {
	native = b
	h := b.hwnd
	if call(comctl, "SetWindowSubclass", h, subclass, 1, 0) == 0 {
		return
	}
	instance := call(kernel, "GetModuleHandleW", 0)
	ic := uiCall("LoadImageW", instance, 1, 1, 32, 32, 0x8000)
	if ic == 0 {
		ic = uiCall("LoadIconW", 0, 32512)
	}
	b.icon = notification{Window: h, ID: 1, Flags: 7, Message: trayMessage, Icon: ic}
	b.icon.Size = uint32(unsafe.Sizeof(b.icon))
	copy(b.icon.Tip[:], syscall.StringToUTF16("FileTransfer"))
	b.tray = call(shell, "Shell_NotifyIconW", 0, uintptr(unsafe.Pointer(&b.icon))) != 0
	b.ole = int32(call(ole, "OleInitialize", 0)) >= 0
	if b.ole {
		b.registered = int32(call(ole, "RegisterDragDrop", h, uintptr(unsafe.Pointer(&targetObject)))) >= 0
	}
	if !b.registered {
		call(shell, "DragAcceptFiles", h, 1)
	}
}
func (b *bridge) remove() {
	if b.registered {
		call(ole, "RevokeDragDrop", b.hwnd)
	}
	if b.ole {
		call(ole, "OleUninitialize")
	}
	if b.tray {
		call(shell, "Shell_NotifyIconW", 2, uintptr(unsafe.Pointer(&b.icon)))
	}
	call(comctl, "RemoveWindowSubclass", b.hwnd, subclass, 1)
}
func dropFiles(h uintptr) []string {
	n := call(shell, "DragQueryFileW", h, 0xffffffff, 0, 0)
	if n > 100000 {
		return nil
	}
	result := make([]string, 0, n)
	for i := uintptr(0); i < n; i++ {
		size := call(shell, "DragQueryFileW", h, i, 0, 0)
		buf := make([]uint16, size+1)
		if call(shell, "DragQueryFileW", h, i, uintptr(unsafe.Pointer(&buf[0])), size+1) > 0 {
			result = append(result, windows.UTF16ToString(buf))
		}
	}
	return result
}

type format struct {
	Type   uint16
	Device uintptr
	Aspect uint32
	Index  int32
	Medium uint32
}
type medium struct {
	Type            uint32
	Handle, Release uintptr
}

var hdrop = format{Type: 15, Aspect: 1, Index: -1, Medium: 1}

func effect(v *uint32, can bool) {
	if can {
		*v &= 1
	} else {
		*v = 0
	}
}
func dragValid() bool { return native.drag != "" && native.target.Load().(string) == native.drag }
func leave()          { native.drag = ""; native.post(nativeEvent{kind: "leave"}) }

var dropVT = [7]uintptr{
	syscall.NewCallback(func(this uintptr, iid *windows.GUID, dst *uintptr) uintptr {
		v := *iid
		if v == guid("{00000000-0000-0000-C000-000000000046}") || v == guid("{00000122-0000-0000-C000-000000000046}") {
			*dst = this
			return 0
		}
		*dst = 0
		return 0x80004002
	}),
	syscall.NewCallback(func(this uintptr) uintptr { return 2 }),
	syscall.NewCallback(func(this uintptr) uintptr { return 1 }),
	syscall.NewCallback(func(this uintptr, obj *comObject, key, point uintptr, e *uint32) uintptr {
		native.drag = ""
		if invoke(obj, 5, uintptr(unsafe.Pointer(&hdrop))) == 0 {
			native.drag = native.target.Load().(string)
		}
		if dragValid() {
			var files []string
			var st medium
			if invoke(obj, 3, uintptr(unsafe.Pointer(&hdrop)), uintptr(unsafe.Pointer(&st))) == 0 {
				files = dropFiles(st.Handle)
				call(ole, "ReleaseStgMedium", uintptr(unsafe.Pointer(&st)))
			}
			native.post(nativeEvent{kind: "enter", target: native.drag, files: files})
		}
		effect(e, dragValid())
		return 0
	}),
	syscall.NewCallback(func(this, key, point uintptr, e *uint32) uintptr { effect(e, dragValid()); return 0 }),
	syscall.NewCallback(func(this uintptr) uintptr { leave(); return 0 }),
	syscall.NewCallback(func(this uintptr, obj *comObject, key, point uintptr, e *uint32) uintptr {
		var st medium
		ok := dragValid() && invoke(obj, 3, uintptr(unsafe.Pointer(&hdrop)), uintptr(unsafe.Pointer(&st))) == 0
		if ok {
			files := dropFiles(st.Handle)
			call(ole, "ReleaseStgMedium", uintptr(unsafe.Pointer(&st)))
			native.post(nativeEvent{kind: "drop", target: native.drag, files: files})
			native.drag = ""
		} else {
			leave()
		}
		effect(e, ok)
		return 0
	}),
}
var targetObject = struct{ VTable *[7]uintptr }{&dropVT}

func titleTip(up, down string) string {
	return fmt.Sprintf("FileTransfer     ↑ %s    ↓ %s", up, down)
}

func singleInstance(dir string) (func(), bool) {
	key := sha256.Sum256([]byte(strings.ToLower(dir)))
	h, err := windows.CreateMutex(nil, false, wide(fmt.Sprintf("Local\\FileTransfer-%x", key[:12])))
	if err == windows.ERROR_ALREADY_EXISTS {
		if h != 0 {
			windows.CloseHandle(h)
		}
		hwnd := uiCall("FindWindowW", uintptr(unsafe.Pointer(wide("FileTransfer"))), uintptr(unsafe.Pointer(wide("FileTransfer"))))
		if hwnd != 0 {
			uiCall("ShowWindow", hwnd, 9)
			uiCall("SetForegroundWindow", hwnd)
		}
		return func() {}, true
	}
	return func() {
		if h != 0 {
			windows.CloseHandle(h)
		}
	}, false
}
