package main

import (
	"filetransfer/mac/artwork"
	"filetransfer/mac/transfer"
	"fmt"
	"image"

	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"gioui.org/app"
	"gioui.org/f32"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"
)

type ui struct {
	codePassword                  widget.Editor
	codeBits                      [][]bool
	codeError, codeAddress        string
	pickID                        string
	networkOK, folderOK, checking bool
	scanning                      int

	dragCovers []string
	dragCount  int
	canvas
	engine                                                                 *transfer.Engine
	w                                                                      *app.Window
	b                                                                      *bridge
	result                                                                 chan func()
	v                                                                      transfer.View
	page, previous, dialog, task, notice, problem, drag, feedback          string
	until                                                                  time.Time
	seen                                                                   uint64
	tray, quit, linking, sending, choosing, showKey, showPass, editingKey  bool
	ip, port, pass, search, history, draft, incoming, localPort, localPass widget.Editor
	folder                                                                 string
	localAddr                                                              string
	addresses                                                              []string
	lastText                                                               string
	prevScroll                                                             int
}

func main() {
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
	lock, err := singleInstance(dir)
	if err != nil {
		return err
	}
	defer lock()
	e, err := transfer.OpenPending(dir, systemFolder(), deviceModel(), 9000)
	if err != nil {
		return err
	}
	defer e.Close()
	w := new(app.Window)
	width, height := 1586, 992
	w.Option(app.Title("FileTransfer"), app.Decorated(false), app.Size(unit.Dp(width), unit.Dp(height)))
	u := newUI(w, e)
	return u.loop()
}
func newUI(w *app.Window, e *transfer.Engine) *ui {
	u := &ui{engine: e, w: w, result: make(chan func(), 64), page: "home", addresses: transfer.Addresses()}
	u.b = &bridge{events: make(chan nativeEvent, 32), redraw: w.Invalidate}
	u.b.view = func() transfer.View { return e.Screen("") }
	u.b.suspend = e.Suspend
	u.b.target.Store("")
	u.b.menuData.Store("FileTransfer")
	u.th = theme()
	u.reduced = reducedMotion()
	u.v = e.Screen("")
	u.networkOK = u.v.Ready
	u.folderOK = u.v.Ready

	u.port.SetText("9000")
	u.incoming.ReadOnly = true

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
	u.folder = shortHome(cfg.Folder)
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
	for {
		switch ev := u.w.Event().(type) {
		case app.AppKitViewEvent:
			if ev.View != 0 {
				u.b.install(ev.View)
			}
		case *app.ClosingEvent:
			ev.Abort()
			if u.engine.Screen("").Config.Tray {
				hideWindow()
			} else {
				u.exit()
			}
		case app.DestroyEvent:
			return ev.Err
		case app.FrameEvent:
			g := app.NewContext(&ops, ev)
			u.draw(g)
			ev.Frame(g.Ops)
		}
		// A dismissed NSOpenPanel can retain the Gio view. Once a quit has
		// been confirmed, finish the current event and let run close the engine
		// and release the instance lock without waiting for view deallocation.
		if u.quit {
			return nil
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
	s := min(g.Metric.PxPerDp, float32(size.X)/1586, float32(size.Y)/992)
	if s <= 0 {
		return
	}
	u.height = int(float64(size.Y)/float64(s) + .5)
	u.extra = max(0, int((float32(size.X)/s-1586)/2+.5))
	u.tooltip = ""
	u.g.Metric = unit.Metric{PxPerDp: 1, PxPerSp: 1}
	u.g.Constraints = layout.Exact(image.Pt(1586, u.height))
	u.fill(0, 0, size.X, size.Y, 0, 0x071225)
	tr := op.Affine(f32.Affine2D{}.Scale(f32.Point{}, f32.Pt(s, s)).Offset(f32.Pt((float32(size.X)-1586*s)/2, 0))).Push(g.Ops)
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
		u.box(440, 63, 706, 44, 12, 0x102f49, 0x41759c)
		u.ct(793, 85, 660, 18, "正在读取文件清单与内容，请稍候…", ice)
	} else if u.now.Before(u.until) && u.notice != "" {
		u.box(449, 62, 688, 44, 12, 0x102f49, 0x41759c)
		u.ct(793, 84, 660, 18, u.notice, ice)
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
	if u.transferMotion || u.v.Slots > 0 || u.drag != "" {
		interval = time.Second / 30
	}
	g.Execute(op.InvalidateCmd{At: g.Now.Add(interval)})
}
func (u *ui) native(e nativeEvent) {
	switch e.kind {
	case "activated":
		u.reduced = reducedMotion()
		u.checkAccess()
	case "network-ok":
		u.networkOK = true
		u.checkAccess()
	case "network-blocked", "network-error":
		u.networkOK = false
		u.blocked(either(e.kind == "network-blocked", "本地网络访问已关闭", "本地网络暂时不可用，请检查后重试"))
	case "copied":
		u.toast("已复制")
	case "copy-error":
		u.toast("复制失败，请重试")
	case "open-error":
		u.toast("无法打开接收文件夹")
	case "privacy-error":
		u.toast("请在系统设置的隐私与安全性中启用本地网络")
	case "chosen", "directory-chosen":
		u.choosing = false
		if len(e.files) == 0 {
			return
		}
		if e.kind == "chosen" {
			u.submit(u.pickID, e.files)
			return
		}
		if err := transfer.CheckFolder(e.files[0]); err != nil {
			u.problem = err.Error()
			u.toast(u.problem)
			return
		}
		u.folder = shortHome(e.files[0])
		u.folderOK = true
		if u.dialog == "access" && !u.v.Ready && u.networkOK {
			u.apply()
		} else if u.dialog == "access" && u.v.Ready {
			u.dialog = ""
		}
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
	if !u.networkOK {
		u.dialog = "access"
		probe()
		return
	}
	port, _ := strconv.Atoi(u.localPort.Text())
	cfg := transfer.Settings{Port: port, Tray: u.tray, Folder: expandHome(u.folder), Address: u.localAddr}
	var key *string
	if s := u.localPass.Text(); s != "" || u.editingKey {
		key = &s
	}
	if err := u.engine.Apply(cfg, key); err != nil {
		u.problem = err.Error()
		u.dialog = ""
		if !u.v.Ready && strings.Contains(u.problem, "目录") {
			u.folderOK = false
			u.dialog = "access"
		}
		if u.v.Ready && strings.Contains(u.problem, "端口") {
			u.problem = fmt.Sprintf("端口不可用，仍使用原端口 %d。", u.v.Config.Port)
		}
		return
	}
	u.folderOK = true

	u.v = u.engine.Screen("")
	u.goTo("home")
	if len(u.v.Devices) == 0 {
		u.goTo("devices")
	}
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
	case "recheck":
		if u.v.Ready {
			u.dialog = ""
			u.checkAccess()
			probe()
			return
		}
		if u.folderOK && u.networkOK {
			u.apply()
		} else {
			u.checkAccess()
			probe()
		}
	case "access":
		u.dialog = "access"
	case "privacy":
		showPrivacy()
	case "retry":
		if u.networkOK {
			u.apply()
		} else {
			u.problem = "正在检查本地网络权限…"
			probe()
		}
	case "quit":
		u.quit = true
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
				if location.Selection != "" {
					path = location.Selection
				}
			}
			u.err(openFolder(path))
		}
	}
}
func count(n int) string { return fmt.Sprintf("%d", n) }

func shortHome(path string) string {
	home, _ := os.UserHomeDir()
	if home != "" && strings.HasPrefix(path, home+"/") {
		return "~" + strings.TrimPrefix(path, home)
	}
	return path
}
func expandHome(path string) string {
	if strings.HasPrefix(path, "~/") {
		home, _ := os.UserHomeDir()
		return filepath.Join(home, path[2:])
	}
	return path
}
func (u *ui) blocked(reason string) {
	u.engine.Suspend(reason)
	u.v = u.engine.Screen("")
	if u.page != "settings" {
		u.goTo("settings")
	}
	u.problem = reason
	if u.dialog != "exit" {
		u.dialog = "access"
	}
}
func (u *ui) accessFolder() string {
	if !u.v.Ready && u.folder != "" {
		return expandHome(u.folder)
	}
	return u.v.Config.Folder
}
func (u *ui) checkAccess() {
	if u.checking {
		return
	}
	u.checking = true
	folder := u.accessFolder()
	go func() {
		err := transfer.CheckFolder(folder)
		u.post(func() {
			u.checking = false
			if folder != u.accessFolder() {
				u.checkAccess()
				return
			}
			u.folderOK = err == nil
			if err != nil {
				u.blocked(err.Error())
				return
			}
			if !u.networkOK || u.v.Ready || u.dialog == "exit" {
				return
			}
			if folder != u.v.Config.Folder {
				u.problem = "请保存新的接收目录"
				if u.dialog == "access" {
					u.apply()
				}
				return
			}
			if err := u.engine.Apply(u.v.Config, nil); err != nil {
				u.problem = err.Error()
				u.dialog = ""
				return
			}
			u.v = u.engine.Screen("")

			u.goTo("home")
			if len(u.v.Devices) == 0 {
				u.goTo("devices")
			}
		})
	}()
}
