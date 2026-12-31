// Package transfer implements the symmetric FileTransfer LAN protocol.
package transfer

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	MaxFiles    = 10
	MaxPeers    = 1000
	Queued      = "排队中"
	Active      = "传输中"
	Paused      = "已暂停"
	Interrupted = "传输中断"
	Failed      = "传输失败"
	Complete    = "传输完成"
	Pending     = "等待确认"
)
const Offline = "请先连接原设备"

var ErrOffline = errors.New(Offline)

type Device struct {
	ID, Name, Model, Addr string
	Online                bool `json:"-"`
}
type Settings struct {
	Port    int
	Folder  string
	Tray    bool
	Address string
}
type Entry struct {
	Path        string
	Size        int64
	Dir, Hidden bool
	Digest      string
}
type Item struct {
	Entry
	Source, Local, Temp string
	Modified, Offset    int64
	Done                bool
	busy                bool
}
type Task struct {
	Album                                        bool
	Finished                                     time.Time
	ID, Peer, Name, Title, State, Reason, Folder string
	Sent                                         bool
	Created                                      time.Time
	Items                                        []Item
	Rate                                         int64 `json:"-"`
	Total, Bytes                                 int64
	epoch                                        uint64
	ready                                        bool
	next                                         time.Time
	delta                                        int64
}

func (t Task) Ended() bool   { return t.State == Failed || t.State == Complete }
func (t Task) Running() bool { return t.State == Queued || t.State == Active || t.State == Pending }
func (t Task) Percent() float32 {
	if t.State == Complete {
		return 1
	}
	if t.Total == 0 {
		return 0
	}
	return min(1, float32(t.Bytes)/float32(t.Total))
}
func (t *Task) set(i int, n int64) { f := &t.Items[i]; t.Bytes += n - f.Offset; f.Offset = n }
func (t *Task) state(s, why string) {
	t.State = s
	t.Reason = why
	if !t.Running() {
		t.Rate = 0
		t.delta = 0
		t.ready = false
		t.epoch++
	}
}

type disk struct {
	AlbumReceipts                           map[string]bool
	Container                               string
	Self, Name, Model, Salt, Auth, Selected string
	Config                                  Settings
	Devices                                 []Device
	Tasks                                   []*Task
	Receipts                                map[string]string
}
type View struct {
	Config                                Settings
	Password, Ready                       bool
	Selected, Text, From, Failure, Notice string
	NoticeID                              uint64
	Devices                               []Device
	Tasks                                 []Task
	Slots, Online                         int
}
type Engine struct {
	album                           func(string, []string) error
	albumMu                         sync.Mutex
	sample                          time.Time
	mu                              sync.Mutex
	data                            disk
	file                            string
	peers                           map[string]*peer
	server                          *http.Server
	busy                            int
	failure, notice, received, from string
	noticeID                        uint64
	stop                            chan struct{}
	changed                         chan struct{}
	once                            sync.Once
	saveMu                          sync.Mutex
	configMu                        sync.Mutex
	diskMu                          sync.Mutex
}

func token() string { var b [16]byte; rand.Read(b[:]); return hex.EncodeToString(b[:]) }
func derive(pass, salt string) string {
	if pass == "" {
		return ""
	}
	k, _ := pbkdf2.Key(sha256.New, pass, []byte(salt), 120000, 32)
	return hex.EncodeToString(k)
}
func Open(dir, folder, model string, port int) (*Engine, error) {
	return open(dir, folder, model, port, false)
}

// OpenPending loads checkpoints without accepting traffic before Android grants access.
func OpenPending(dir, folder, model string, port int) (*Engine, error) {
	return open(dir, folder, model, port, true)
}
func open(dir, folder, model string, port int, pending bool) (*Engine, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	e := &Engine{sample: time.Now(), file: filepath.Join(dir, "state.json"), peers: map[string]*peer{}, stop: make(chan struct{}), changed: make(chan struct{}, 1)}
	d := &e.data
	d.Config = Settings{Port: port, Folder: folder, Tray: true}
	d.Self = token()
	d.Salt = token()
	d.Receipts = map[string]string{}
	if b, err := os.ReadFile(e.file); err == nil {
		if err = json.Unmarshal(b, d); err != nil {
			return nil, fmt.Errorf("无法读取本机配置：%w", err)
		}
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	if d.AlbumReceipts == nil {
		d.AlbumReceipts = map[string]bool{}
	}
	// A device restore or update may relocate the application's container.
	if model == "Android Phone" || model == "Android Tablet" {
		current := filepath.Dir(filepath.Dir(filepath.Dir(dir)))
		if old := d.Container; old != "" && old != current {
			rebase := func(name string) string {
				if rel, err := filepath.Rel(old, name); err == nil && filepath.IsLocal(rel) {
					return filepath.Join(current, rel)
				}
				return name
			}
			d.Config.Folder = rebase(d.Config.Folder)
			for _, task := range d.Tasks {
				task.Folder = rebase(task.Folder)
				for i := range task.Items {
					task.Items[i].Source = rebase(task.Items[i].Source)
				}
			}
		}
		d.Container = current
		d.Name = model
	} else {
		d.Name, _ = os.Hostname()
	}
	d.Model = model
	for _, t := range d.Tasks {
		if t.Running() {
			t.state(Interrupted, "上次传输未结束，连接原设备后继续")
		}
	}
	if pending {
		e.failure = "正在检查访问权限…"
	} else if err := e.Apply(d.Config, nil); err != nil {
		e.failure = err.Error()
	}
	if err := e.save(); err != nil {
		e.Close()
		return nil, err
	}
	go e.background()
	return e, nil
}
func (e *Engine) mark() {
	select {
	case e.changed <- struct{}{}:
	default:
	}
}
func (e *Engine) notify(s string) { e.notice = s; e.noticeID++ }
func (e *Engine) save() error {
	e.saveMu.Lock()
	defer e.saveMu.Unlock()
	e.mu.Lock()
	b, err := json.Marshal(e.data)
	e.mu.Unlock()
	if err != nil {
		return err
	}
	tmp := e.file + ".tmp"
	if err = os.WriteFile(tmp, b, 0600); err != nil {
		return err
	}
	return os.Rename(tmp, e.file)
}
func (e *Engine) background() {
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	speed := time.NewTicker(200 * time.Millisecond)
	defer speed.Stop()

	sched := time.NewTicker(40 * time.Millisecond)
	defer sched.Stop()
	dirty := false
	for {
		select {
		case <-e.stop:
			return
		case <-e.changed:
			dirty = true
		case <-sched.C:
			e.schedule()
		case now := <-speed.C:
			e.mu.Lock()
			seconds := max(.001, now.Sub(e.sample).Seconds())
			e.sample = now
			for _, t := range e.data.Tasks {
				t.Rate = int64(float64(t.delta) / seconds)
				t.delta = 0
				if t.Rate != 0 {
					dirty = true
				}
			}
			e.mu.Unlock()
		case <-tick.C:
			if dirty {
				if err := e.save(); err != nil {
					e.mu.Lock()
					e.notify("无法保存进度：" + err.Error())
					e.mu.Unlock()
				} else {
					dirty = false
				}
			}
		}
	}
}
func (e *Engine) Close() {
	e.once.Do(func() {
		e.configMu.Lock()
		defer e.configMu.Unlock()
		close(e.stop)
		e.mu.Lock()
		s := e.server
		e.server = nil
		for _, p := range e.peers {
			p.conn.Close()
		}
		for _, t := range e.data.Tasks {
			if t.Running() {
				t.state(Interrupted, "等待重新连接")
			}
		}
		e.mu.Unlock()
		if s != nil {
			s.Close()
		}
		e.save()
	})
}
func checkDir(path string) error {
	if !filepath.IsAbs(path) {
		return errors.New("请选择本机接收目录")
	}
	if err := localFolder(path); err != nil {
		return err
	}
	dir, err := os.Open(path)
	if err != nil {
		return errors.New("无法访问接收目录，请重新选择文件夹")
	}
	_, err = dir.Readdirnames(1)
	dir.Close()
	if err != nil && err != io.EOF {
		return errors.New("无法读取接收目录，请检查访问权限")
	}
	f, err := os.CreateTemp(path, ".ft-check-*")
	if err != nil {
		return errors.New("接收目录不可写，请更换目录或恢复访问权限")
	}
	f.Close()
	return os.Remove(f.Name())
}
func (e *Engine) Apply(cfg Settings, password *string) error {
	e.configMu.Lock()
	defer e.configMu.Unlock()
	if err := checkDir(cfg.Folder); err != nil {
		return err
	}
	if cfg.Port < 1 || cfg.Port > 65535 {
		return errors.New("端口范围为 1 到 65535")
	}
	e.mu.Lock()
	old := e.server
	need := old == nil || e.data.Config.Port != cfg.Port
	salt := e.data.Salt
	e.mu.Unlock()
	var auth string
	if password != nil {
		auth = derive(*password, salt)
	}
	var ln net.Listener
	var err error
	if need {
		ln, err = net.Listen("tcp", ":"+strconv.Itoa(cfg.Port))
		if err != nil {
			return fmt.Errorf("端口 %d 不可用，请更换端口后重试", cfg.Port)
		}
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if need {
		s := &http.Server{Handler: http.HandlerFunc(e.accept), ReadHeaderTimeout: 8 * time.Second, IdleTimeout: 15 * time.Second}
		e.server = s
		go func() {
			if err := s.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
				e.mu.Lock()
				if e.server == s {
					e.server = nil
					e.failure = "监听中断，请重新检查"
				}
				e.mu.Unlock()
			}
		}()
		if old != nil {
			old.Close()
		}
	}
	e.failure = ""
	e.data.Config = cfg
	if password != nil {
		e.data.Auth = auth
	}
	e.mark()
	return nil
}
func (e *Engine) Check() error {
	e.mu.Lock()
	cfg := e.data.Config
	e.mu.Unlock()
	if err := checkDir(cfg.Folder); err != nil {
		e.mu.Lock()
		defer e.mu.Unlock()
		if cfg.Folder != e.data.Config.Folder {
			return nil
		}
		e.failure = err.Error()
		if e.server != nil {
			e.server.Close()
			e.server = nil
		}
		for _, p := range e.peers {
			p.conn.Close()
		}
		return err
	}
	return nil
}

// Screen avoids duplicating large manifests for collapsed task rows.
func (e *Engine) Screen(detail string) View { return e.snapshot(detail, false) }
func (e *Engine) View() View                { return e.snapshot("", true) }
func (e *Engine) snapshot(detail string, full bool) View {
	e.mu.Lock()
	defer e.mu.Unlock()
	d := &e.data
	v := View{d.Config, d.Auth != "", e.server != nil, d.Selected, e.received, e.from, e.failure, e.notice, e.noticeID, append([]Device{}, d.Devices...), nil, e.busy, len(e.peers)}
	for i, x := range v.Devices {
		v.Devices[i].Online = e.peers[x.ID] != nil
	}
	sort.SliceStable(v.Devices, func(i, j int) bool { return v.Devices[i].Online && !v.Devices[j].Online })
	for i := len(d.Tasks) - 1; i >= 0; i-- {
		t := *d.Tasks[i]
		if t.Rate == 0 && t.delta > 0 {
			t.Rate = int64(float64(t.delta) / max(.03, time.Since(e.sample).Seconds()))
		}
		if !full && t.ID != detail && len(t.Items) > 1 {
			t.Items = t.Items[:1]
		}
		t.Items = append([]Item(nil), t.Items...)
		v.Tasks = append(v.Tasks, t)
	}
	return v
}
func (e *Engine) Select(id string) { e.mu.Lock(); defer e.mu.Unlock(); e.data.Selected = id; e.mark() }
func (e *Engine) Disconnect(id string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if p := e.peers[id]; p != nil {
		p.conn.Close()
		return
	}
	for i, v := range e.data.Devices {
		if v.ID == id {
			e.data.Devices = append(e.data.Devices[:i], e.data.Devices[i+1:]...)
			if e.data.Selected == id {
				e.data.Selected = ""
			}
			e.mark()
			break
		}
	}
}
func (e *Engine) find(id string) *Task {
	for _, t := range e.data.Tasks {
		if t.ID == id {
			return t
		}
	}
	return nil
}
func (e *Engine) Delete(id string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	tasks := e.data.Tasks[:0]
	for _, t := range e.data.Tasks {
		if (id == "" || t.ID == id) && t.Ended() {
			if !t.Sent && t.State == Complete {
				e.data.Receipts[t.ID] = t.Peer
				if t.Album {
					e.data.AlbumReceipts[t.ID] = true
				}
			}
			continue
		}
		tasks = append(tasks, t)
	}
	e.data.Tasks = tasks
	e.mark()
}

var mobileNetworks struct {
	sync.RWMutex
	addresses []string
}

func UpdateAddresses(ips []string) {
	mobileNetworks.Lock()
	defer mobileNetworks.Unlock()
	mobileNetworks.addresses = append([]string(nil), ips...)
}

func Addresses() []string {
	mobileNetworks.RLock()
	defer mobileNetworks.RUnlock()
	if len(mobileNetworks.addresses) > 0 {
		return append([]string(nil), mobileNetworks.addresses...)
	}
	var l []string
	aa, _ := net.InterfaceAddrs()
	for _, a := range aa {
		if ip, _, err := net.ParseCIDR(a.String()); err == nil && ip.To4() != nil && !ip.IsLoopback() && !ip.IsLinkLocalUnicast() {
			l = append(l, ip.String())
		}
	}
	sort.SliceStable(l, func(i, j int) bool { return net.ParseIP(l[i]).IsPrivate() && !net.ParseIP(l[j]).IsPrivate() })
	if len(l) == 0 {
		return []string{"127.0.0.1"}
	}
	return l
}
func Endpoint(ip, port string) (string, error) {
	addr := net.ParseIP(strings.TrimSpace(ip))
	if addr == nil || addr.IsUnspecified() || addr.IsMulticast() {
		return "", errors.New("请输入有效的 IP 地址")
	}
	n, err := strconv.Atoi(strings.TrimSpace(port))
	if err != nil || n < 1 || n > 65535 {
		return "", errors.New("端口范围为 1 到 65535")
	}
	return net.JoinHostPort(addr.String(), strconv.Itoa(n)), nil
}

func CheckFolder(path string) error { return checkDir(path) }

// Suspend stops the listener and lets peer teardown retain active checkpoints.
func (e *Engine) Suspend(reason string) {
	e.configMu.Lock()
	defer e.configMu.Unlock()
	e.mu.Lock()
	defer e.mu.Unlock()
	e.failure = reason
	if e.server != nil {
		e.server.Close()
		e.server = nil
	}
	for _, p := range e.peers {
		p.conn.Close()
	}
	e.mark()
}
