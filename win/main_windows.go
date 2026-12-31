package main

import (
	"filetransfer/win/artwork"
	"filetransfer/win/transfer"
	"fmt"
	"image"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unsafe"

	"gioui.org/app"
	"gioui.org/f32"
	"gioui.org/io/key"
	"gioui.org/io/system"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"
)

type ui struct {
	codePassword           widget.Editor
	codeBits               [][]bool
	codeError, codeAddress string
	scanning               int

	dragCovers []string
	dragCount  int
	canvas
	engine                                                                           *transfer.Engine
	w                                                                                *app.Window
	b                                                                                *bridge
	result                                                                           chan func()
	v                                                                                transfer.View
	page, previous, dialog, task, notice, problem, drag, feedback                    string
	until                                                                            time.Time
	seen                                                                             uint64
	tray, quit, maximized, linking, sending, choosing, showKey, showPass, editingKey bool
	ip, port, pass, search, history, draft, incoming, localPort, localPass, folder   widget.Editor
	localAddr                                                                        string
	addresses                                                                        []string
	lastText                                                                         string
	prevScroll                                                                       int
}

func main() {
	enableDisplayScaling()
	app.ID = "FileTransfer"
	go func() {
		err := run()
		if err != nil {
			info(err.Error())
			os.Exit(1)
		}
		os.Exit(0)
	}()
	app.Main()
}
func run() error {
	dir, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	dir = filepath.Join(dir, "FileTransfer")
	lock, already := singleInstance(dir)
	if already {
		return nil
	}
	defer lock()
	e, err := transfer.Open(dir, systemFolder(), deviceModel(), 9000)
	if err != nil {
		return err
	}
	defer e.Close()
	w := new(app.Window)
	w.Option(app.Title("FileTransfer"), app.Decorated(false), initialWindowSize)
	u := newUI(w, e)
	return u.loop()
}
func newUI(w *app.Window, e *transfer.Engine) *ui {
	u := &ui{engine: e, w: w, result: make(chan func(), 64), page: "home", addresses: transfer.Addresses()}
	u.b = &bridge{events: make(chan nativeEvent, 32), redraw: w.Invalidate}
	u.b.view = func() transfer.View { return e.Screen("") }
	u.b.target.Store("")
	u.b.menuData.Store("FileTransfer")
	u.th = theme()
	u.syncMotionPreference()
	u.v = e.Screen("")
	u.port.SetText("9000")
	u.incoming.ReadOnly = true
	u.folder.ReadOnly = true
	u.initSettings()
	if !u.v.Ready {
		u.page = "settings"
		u.problem = u.v.Failure
	} else if len(u.v.Devices) == 0 {
		u.page = "devices"
	}
	return u
}
func (u *ui) initSettings() {
	cfg := u.v.Config
	u.localPort.SetText(strconv.Itoa(cfg.Port))
	u.folder.SetText(cfg.Folder)
	u.localPass.SetText("")
	u.tray = cfg.Tray
	u.editingKey = false
	u.showKey = false
	u.addresses = transfer.Addresses()
	u.localAddr = u.addresses[0]
	for _, ip := range u.addresses {
		if ip == cfg.Address {
			u.localAddr = ip
		}
	}
}
func (u *ui) loop() error {
	var ops op.Ops
	var surface dib
	defer surface.release()
	useDIB := needsDIB()
	u.w.Option(app.CustomRenderer(useDIB))
	focused := false
	for {
		switch ev := u.w.Event().(type) {
		case app.Win32ViewEvent:
			if ev.HWND != 0 {
				u.b.hwnd = ev.HWND
				u.w.Run(u.b.install)
				if useDIB {
					u.w.Run(u.b.show)
				}
				u.w.Perform(system.ActionCenter)
			}
		case app.ConfigEvent:
			u.maximized = ev.Config.Mode == app.Maximized
			if !focused && ev.Config.Focused && u.v.Ready {
				go u.engine.Check()
			}
			focused = ev.Config.Focused
		case *app.ClosingEvent:
			if !u.quit {
				ev.Abort()
				if u.engine.Screen("").Config.Tray && u.b.tray {
					u.w.Run(u.b.hide)
				} else {
					u.exit()
				}
			}
		case app.DestroyEvent:
			return ev.Err
		case app.FrameEvent:
			g := app.NewContext(&ops, ev)
			u.draw(g)
			if useDIB {
				if err := surface.draw(u.b.hwnd, ev.Size, g.Ops); err != nil {
					return err
				}
			}
			ev.Frame(g.Ops)
		}
	}
}
func (u *ui) draw(g layout.Context) {
	u.now = g.Now
	u.transferMotion = false
	u.g = g
	u.v = u.engine.Screen(u.task)
	if u.v.NoticeID != u.seen {
		u.seen = u.v.NoticeID
		u.toast(u.v.Notice)
	}
	if !u.v.Ready && u.page != "settings" {
		u.goTo("settings")
		u.problem = u.v.Failure
	}
	if u.v.Text != u.lastText {
		u.lastText = u.v.Text
		u.incoming.SetText(u.lastText)
		u.incoming.SetCaret(0, 0)
	}
	for {
		select {
		case cb := <-u.result:
			cb()
		case e := <-u.b.events:
			u.native(e)
		default:
			goto drained
		}
	}
drained:
	if ev, ok := g.Event(key.Filter{Name: key.NameEscape}); ok && ev.(key.Event).State == key.Press {
		u.action("back")
	}
	if cmd := u.pointer(); cmd != "" {
		u.action(cmd)
	}
	d := u.selected()
	if u.drag != "" && (d.ID != u.drag || !d.Online) {
		u.drag = ""
		u.toast("目标设备已离线，本次未发送")
	}
	target := ""
	if u.page == "home" && u.dialog == "" && d.Online && u.v.Ready {
		target = d.ID
	}
	u.b.target.Store(target)
	if u.drag != "" && u.page != "home" {
		u.drag = ""
	}
	u.b.menuData.Store(u.address())
	size := g.Constraints.Max
	if size.X <= 0 || size.Y <= 0 {
		return
	}
	s := fitScale(size, g.Metric.PxPerDp, designWidth, designHeight)
	u.height = int(float64(size.Y)/float64(s) + .5)
	u.extra = max(0, int((float32(size.X)/s-designWidth)/2+.5))
	u.tooltip = ""
	u.g.Metric = unit.Metric{PxPerDp: 1, PxPerSp: 1}
	u.g.Constraints = layout.Exact(image.Pt(designWidth, u.height))
	u.fill(0, 0, size.X, size.Y, 0, 0x071225)
	tr := op.Affine(f32.Affine2D{}.Scale(f32.Point{}, f32.Pt(s, s)).Offset(f32.Pt((float32(size.X)-designWidth*s)/2, 0))).Push(g.Ops)
	u.block = u.dialog != "" || u.drag != ""
	u.header()
	switch u.page {
	case "devices":
		u.devices()
	case "settings":
		u.settings()
	case "detail":
		u.detail()
	case "history":
		u.records()
	default:
		u.home()
	}
	u.block = false
	if u.dialog != "" {
		u.hits = u.hits[:0]
		u.overlay()
	}
	if u.drag != "" {
		u.hits = u.hits[:0]
		u.drop()
	}
	if u.scanning > 0 {
		u.txt(456, 28, 618, 18, "正在读取文件清单与内容，请稍候…", ice)
	} else if u.now.Before(u.until) && u.notice != "" {
		u.box(418, 6, 688, 44, 12, 0x102f49, 0x41759c)
		u.ct(762, 28, 660, 18, u.notice, ice)
	}
	if u.tooltip != "" && !u.block {
		width := min(1520+2*u.extra, len([]rune(u.tooltip))*21+40)
		x := min(u.mouse.X, 1560+u.extra-width)
		y := max(60, u.mouse.Y-57)
		u.box(x, y, width, 46, 10, 0x0b1629, 0x476584)
		u.txt(x+16, y+23, width-32, 19, u.tooltip, fg)
	}
	u.capture()
	tr.Pop()
	interval := time.Second / 12
	if u.transferMotion || u.v.Slots > 0 || u.hover != "" || u.drag != "" {
		interval = time.Second / 30
	}
	g.Execute(op.InvalidateCmd{At: g.Now.Add(interval)})
}
func (u *ui) syncMotionPreference() {
	var animation int32
	u.reduced = uiCall("SystemParametersInfoW", 0x1042, 0, uintptr(unsafe.Pointer(&animation)), 0) != 0 && animation == 0
}

func (u *ui) native(e nativeEvent) {
	switch e.kind {
	case "motion-preference":
		u.syncMotionPreference()
	case "enter":
		u.drag = e.target
		u.dragCount = len(e.files)
		u.dragCovers = nil
		for _, p := range e.files[:min(2, len(e.files))] {
			st, err := os.Stat(p)
			u.dragCovers = append(u.dragCovers, artwork.Cover(p, err == nil && st.IsDir()))
		}
	case "leave":
		u.drag = ""
	case "drop":
		u.drag = ""
		u.submit(e.target, e.files)
	case "copy":
		u.copy(u.address())
	case "folder":
		u.err(openFolder(u.v.Config.Folder))
	case "exit":
		u.exit()
	default:
		u.goTo(e.kind)
	}
}
func (u *ui) goTo(page string) {
	u.clearCode()
	u.dialog = ""
	u.problem = ""
	if page != "detail" {
		u.task = ""
	}
	u.page = page
	u.scroll = 0
	u.hits = nil
	if page == "settings" {
		u.initSettings()
		if !u.v.Ready {
			u.problem = u.v.Failure
		}
	}
	if page == "devices" {
		u.search.SetText("")
	}
}
func (u *ui) selected() transfer.Device {
	for _, d := range u.v.Devices {
		if d.ID == u.v.Selected {
			return d
		}
	}
	return transfer.Device{}
}
func (u *ui) find(id string) *transfer.Task {
	for i := range u.v.Tasks {
		if u.v.Tasks[i].ID == id {
			return &u.v.Tasks[i]
		}
	}
	return nil
}
func (u *ui) address() string { return net.JoinHostPort(u.localAddr, strconv.Itoa(u.v.Config.Port)) }
func (u *ui) toast(s string)  { u.notice = s; u.until = time.Now().Add(3200 * time.Millisecond) }
func (u *ui) err(err error) {
	if err != nil {
		u.toast(err.Error())
	}
}
func (u *ui) copy(s string) {
	if clipboardText(u.b.hwnd, s) {
		u.toast("已复制")
	} else {
		u.toast("复制失败，请重试")
	}
}
func (u *ui) post(fn func()) { u.result <- fn; u.w.Invalidate() }
func (u *ui) exit() {
	u.v = u.engine.Screen(u.task)
	for _, t := range u.v.Tasks {
		if !t.Ended() {
			u.dialog = "exit"
			u.w.Invalidate()
			return
		}
	}
	u.quit = true
	u.w.Perform(system.ActionClose)
}
func (u *ui) submit(id string, paths []string) {
	if len(paths) == 0 {
		return
	}
	if id == "" || u.v.Selected != id || !u.selected().Online {
		u.toast("目标设备已变更或离线，本次未发送")
		return
	}
	u.scanning++
	go func() {
		_, err := u.engine.Send(id, paths)
		u.post(func() {
			u.scanning--
			if err != nil {
				u.err(err)
			} else {
				u.toast("已加入传输队列")
				u.scroll = 0
			}
		})
	}()
}
func (u *ui) picker(cmd string) {
	if u.choosing {
		return
	}
	u.choosing = true
	id := u.v.Selected
	go func() {
		paths, err := choose(u.b.hwnd, cmd != "files", cmd != "directory")
		u.post(func() {
			u.choosing = false
			if err != nil {
				u.err(err)
				return
			}
			if len(paths) == 0 {
				return
			}
			if cmd == "directory" {
				u.folder.SetText(paths[0])
				return
			}
			u.submit(id, paths)
		})
	}()
}
func (u *ui) connect() {
	if u.linking {
		return
	}
	addr, err := transfer.Endpoint(u.ip.Text(), u.port.Text())
	if err != nil {
		u.problem = err.Error()
		return
	}
	u.problem = ""
	u.linking = true
	password := u.pass.Text()
	go func() {
		id, err := u.engine.Connect(addr, password)
		u.post(func() {
			u.linking = false
			if err != nil {
				u.problem = err.Error()
				return
			}
			u.pass.SetText("")
			u.engine.Select(id)
			u.goTo("home")
			u.toast("已连接设备")
		})
	}()
}
func (u *ui) apply() {
	port, _ := strconv.Atoi(u.localPort.Text())
	cfg := transfer.Settings{Port: port, Tray: u.tray, Folder: u.folder.Text(), Address: u.localAddr}
	var key *string
	if s := u.localPass.Text(); s != "" || u.editingKey {
		key = &s
	}
	if err := u.engine.Apply(cfg, key); err != nil {
		u.problem = err.Error()
		if u.v.Ready && strings.Contains(u.problem, "端口") {
			u.problem = fmt.Sprintf("端口不可用，仍使用原端口 %d。", u.v.Config.Port)
		}
		return
	}
	u.goTo("home")
	u.toast("设置已保存")
}
func (u *ui) action(cmd string) {
	k, id, _ := strings.Cut(cmd, ":")
	switch k {
	case "home", "devices", "settings", "history":
		u.goTo(k)
	case "devicecode":
		u.clearCode()
		u.prevScroll = u.scroll
		u.dialog = "devicecode"
		if !u.v.Password || !u.v.Ready {
			u.showDeviceCode()
		}
	case "reveal":
		if u.dialog == "devicecode" {
			u.showDeviceCode()
		}
	case "back":
		u.clearCode()
		if u.dialog == "offline" && u.page != "detail" {
			u.task = ""
		}
		if u.dialog != "" {
			u.dialog = ""
			u.scroll = u.prevScroll
		} else if u.page == "detail" {
			u.goTo(u.previous)
			u.scroll = u.prevScroll
		} else if u.v.Ready {
			u.goTo("home")
		}
	case "min":
		u.w.Perform(system.ActionMinimize)
	case "max":
		if u.maximized {
			u.w.Perform(system.ActionUnmaximize)
		} else {
			u.w.Perform(system.ActionMaximize)
		}
	case "close":
		u.w.Perform(system.ActionClose)
	case "quit":
		u.quit = true
		u.w.Perform(system.ActionClose)
	case "select":
		u.engine.Select(id)
		u.goTo("home")
	case "picker", "network", "clear":
		u.prevScroll = u.scroll
		u.dialog = k
		if k == "picker" {
			u.scroll = 0
			u.search.SetText("")
		}
	case "device":
		u.engine.Disconnect(id)
	case "reconnect":
		for _, d := range u.v.Devices {
			if d.ID == id {
				h, p, _ := net.SplitHostPort(d.Addr)
				u.goTo("devices")
				u.ip.SetText(h)
				u.port.SetText(p)
				u.pass.SetText("")
				u.connect()
				break
			}
		}
	case "link":
		u.connect()
	case "peek":
		u.showPass = !u.showPass
	case "peekkey":
		u.showKey = !u.showKey
	case "removeKey":
		u.editingKey = true
		u.localPass.SetText("")
	case "tray":
		u.tray = !u.tray
	case "address":
		u.copy(u.address())
	case "ip":
		u.localAddr = id
		u.dialog = ""
	case "save":
		u.apply()
	case "files", "folders", "directory":
		u.picker(k)
	case "copy":
		u.copy(u.v.Text)
	case "text":
		if u.sending {
			return
		}
		u.sending = true
		u.feedback = "发送中…"
		s := u.draft.Text()
		dev := u.v.Selected
		go func() {
			err := u.engine.Text(dev, s)
			u.post(func() {
				u.sending = false
				u.feedback = "已发送"
				if err != nil {
					u.feedback = "未确认送达，请检查连接后重发"
				}
			})
		}()
	case "task":
		u.task = id
		u.previous = u.page
		u.prevScroll = u.scroll
		u.goTo("detail")
	case "pause":
		u.engine.Pause(id)
	case "resume":
		go func() {
			err := u.engine.Resume(id)
			u.post(func() {
				if err == transfer.ErrOffline {
					u.task = id
					u.prevScroll = u.scroll
					u.dialog = "offline"
				} else {
					u.err(err)
				}
			})
		}()
	case "delete":
		u.engine.Delete(id)
		u.toast("已删除本机记录，保留关联文件")
		if u.page == "detail" {
			u.goTo(u.previous)
		}
	case "erase":
		u.engine.Delete("")
		u.dialog = ""
		u.scroll = 0
		u.toast("已清空已结束记录，已保存的文件不受影响")
	case "reset":
		u.history.SetText("")
		u.scroll = 0
	case "open":
		if t := u.find(id); t != nil {
			path := t.Folder
			if t.State == transfer.Complete {
				location, err := u.engine.ReceivedLocation(id)
				if err != nil {
					u.err(err)
					return
				}
				path = location.Directory
			}
			u.err(openFolder(path))
		}
	}
}
func count(n int) string { return fmt.Sprintf("%d", n) }
