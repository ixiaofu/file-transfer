package transfer

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strconv"

	"sync"
	"time"

	"github.com/gorilla/websocket"
)

const limitMsg = "已达到 1000 个连接，请先关闭旧连接"
const proto = "filetransfer/1"
const endpoint = "/transfer"
const block = 512 * 1024

type hello struct {
	Version, ID, Name, Model, Nonce, Salt, Proof, Error string
	Port                                                int
}

func proof(key, s string) string {
	h := hmac.New(sha256.New, []byte(key))
	h.Write([]byte(s))
	return hex.EncodeToString(h.Sum(nil))
}
func (e *Engine) accept(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != endpoint || r.Header.Get("Origin") != "" {
		http.NotFound(w, r)
		return
	}
	ip, _, _ := net.SplitHostPort(r.RemoteAddr)
	if !lan(net.ParseIP(ip)) {
		http.Error(w, "LAN only", 403)
		return
	}
	c, err := (&websocket.Upgrader{HandshakeTimeout: 6 * time.Second}).Upgrade(w, r, nil)
	if err != nil {
		return
	}
	if _, err = e.join(c, false, ""); err != nil {
		c.Close()
	}
}
func lan(ip net.IP) bool {
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() {
		return true
	}
	a, _ := net.InterfaceAddrs()
	for _, v := range a {
		if n, ok := v.(*net.IPNet); ok && n.Contains(ip) {
			return true
		}
	}
	return false
}
func (e *Engine) Connect(addr, password string) (string, error) {
	h, s, err := net.SplitHostPort(addr)
	if err != nil {
		return "", errors.New("请检查地址和端口")
	}
	addr, err = Endpoint(h, s)
	if err != nil {
		return "", err
	}
	if !lan(net.ParseIP(h)) {
		return "", errors.New("请选择局域网内的设备")
	}
	e.mu.Lock()
	if e.server == nil {
		e.mu.Unlock()
		return "", errors.New("本机尚未就绪")
	}
	for id, p := range e.peers {
		if p.dev.Addr == addr {
			e.mu.Unlock()
			return id, nil
		}
	}
	full := len(e.peers) >= MaxPeers
	e.mu.Unlock()
	if full {
		return "", errors.New(limitMsg)
	}
	c, _, err := (&websocket.Dialer{HandshakeTimeout: 6 * time.Second}).Dial("ws://"+addr+endpoint, nil)
	if err != nil {
		return "", errors.New("无法连接，请检查地址、监听端口和网络")
	}
	id, err := e.join(c, true, password)
	if err != nil {
		c.Close()
	}
	return id, err
}
func (e *Engine) join(c *websocket.Conn, out bool, pass string) (string, error) {
	c.SetReadLimit(4096)
	c.SetReadDeadline(time.Now().Add(9 * time.Second))
	c.SetWriteDeadline(time.Now().Add(9 * time.Second))
	e.mu.Lock()
	d := &e.data
	me := hello{Version: proto, ID: d.Self, Name: d.Name, Model: d.Model, Port: d.Config.Port, Salt: d.Salt, Nonce: token()}
	auth := d.Auth
	e.mu.Unlock()
	var remote hello
	if !out {
		if err := c.WriteJSON(me); err != nil {
			return "", err
		}
	}
	if err := c.ReadJSON(&remote); err != nil {
		return "", errors.New("握手超时或对方版本不兼容")
	}
	if _, x := hex.DecodeString(remote.ID); x != nil {
		return "", errors.New("设备信息无效")
	}
	if remote.Version != proto || len(remote.ID) != 32 || remote.Port < 1 || remote.Port > 65535 || len(remote.Name) > 255 || len(remote.Model) > 120 {
		return "", errors.New("对方版本不兼容或地址无效")
	}
	if remote.ID == me.ID {
		return "", errors.New("这是本机地址，请输入其他设备的地址")
	}
	if out {
		me.Proof = proof(derive(pass, remote.Salt), remote.Nonce)
		if err := c.WriteJSON(me); err != nil {
			return "", err
		}
		var ack hello
		if err := c.ReadJSON(&ack); err != nil {
			return "", errors.New("握手未完成，请重试")
		}
		if ack.Error != "" {
			return "", errors.New(ack.Error)
		}
	} else if !hmac.Equal([]byte(proof(auth, me.Nonce)), []byte(remote.Proof)) {
		c.WriteJSON(hello{Error: "密码错误，请重新输入"})
		return "", errors.New("密码错误")
	}
	ip, _, _ := net.SplitHostPort(c.RemoteAddr().String())
	id := remote.ID
	p := &peer{e: e, conn: c, dev: Device{ID: id, Name: remote.Name, Model: remote.Model, Addr: net.JoinHostPort(ip, strconv.Itoa(remote.Port))}, out: out, done: make(chan struct{}), wait: map[uint64]chan packet{}, leases: map[string]*lease{}}
	e.mu.Lock()
	old := e.peers[id]
	var issue string
	if old == nil && len(e.peers) >= MaxPeers {
		issue = limitMsg
	}
	if e.server == nil {
		issue = "本机尚未就绪"
	}
	if !out {
		if err := c.WriteJSON(hello{Error: issue}); err != nil {
			e.mu.Unlock()
			return "", err
		}
	}
	if issue != "" {
		e.mu.Unlock()
		return "", errors.New(issue)
	}
	if old != nil {
		if old.out == out || out != (me.ID < id) {
			e.mu.Unlock()
			c.Close()
			return id, nil
		}
		old.conn.Close()
		old.detach()
	}
	e.peers[id] = p
	for i, old := range d.Devices {
		if old.ID == "pending:"+p.dev.Addr {
			if d.Selected == old.ID {
				d.Selected = id
			}
			d.Devices = append(d.Devices[:i], d.Devices[i+1:]...)
			break
		}
	}
	found := false
	for i, v := range d.Devices {
		if v.ID == id {
			d.Devices[i] = p.dev
			found = true
		}
	}
	if !found {
		d.Devices = append(d.Devices, p.dev)
	}
	e.mark()
	var retry []string
	for _, t := range d.Tasks {
		if t.Peer == id && t.Sent && t.State == Interrupted {
			retry = append(retry, t.ID)
		}
	}
	e.mu.Unlock()
	c.SetReadLimit(64 << 20)
	go p.readLoop()
	for _, k := range retry {
		e.Resume(k)
	}
	return id, nil
}

type packet struct {
	Album                             bool `json:",omitempty"`
	Op, ID, Text, Error, State, Lease string
	Seq, Reply                        uint64
	Index                             int
	Offset                            int64
	Items                             []Entry `json:",omitempty"`
	raw                               []byte
}
type peer struct {
	e      *Engine
	conn   *websocket.Conn
	dev    Device
	out    bool
	done   chan struct{}
	send   sync.Mutex
	lock   sync.Mutex
	seq    uint64
	wait   map[uint64]chan packet
	leases map[string]*lease // protected by Engine.mu
}

func (p *peer) write(m packet) error {
	p.send.Lock()
	defer p.send.Unlock()
	p.conn.SetWriteDeadline(time.Now().Add(8 * time.Second))
	var err error
	if m.raw != nil {
		b := make([]byte, 8+len(m.raw))
		binary.BigEndian.PutUint64(b, m.Reply)
		copy(b[8:], m.raw)
		err = p.conn.WriteMessage(websocket.BinaryMessage, b)
	} else {
		err = p.conn.WriteJSON(m)
	}
	if err != nil {
		p.conn.Close()
	}
	return err
}
func (p *peer) call(m packet) (packet, error) {
	ch := make(chan packet, 1)
	p.lock.Lock()
	p.seq++
	m.Seq = p.seq
	p.wait[m.Seq] = ch
	p.lock.Unlock()
	defer func() { p.lock.Lock(); delete(p.wait, m.Seq); p.lock.Unlock() }()
	if err := p.write(m); err != nil {
		return packet{}, ErrOffline
	}
	timer := time.NewTimer(30 * time.Second)
	defer timer.Stop()
	select {
	case a := <-ch:
		if a.Error != "" {
			return a, errors.New(a.Error)
		}
		return a, nil
	case <-p.done:
		return packet{}, ErrOffline
	case <-timer.C:
		p.conn.Close()
		return packet{}, errors.New("响应超时，请重新连接")
	}
}
func (p *peer) detach() {
	e := p.e
	delete(e.peers, p.dev.ID)
	for k := range p.leases {
		p.release(k)
	}
	for _, t := range e.data.Tasks {
		if t.Peer == p.dev.ID && t.Running() {
			t.state(Interrupted, "连接已断开，重连后继续")
		}
	}
	e.mark()
}
func (p *peer) readLoop() {
	c := p.conn
	e := p.e
	defer func() {
		c.Close()
		close(p.done)
		e.mu.Lock()
		defer e.mu.Unlock()
		if e.peers[p.dev.ID] == p {
			p.detach()
		}
	}()
	refresh := func() { c.SetReadDeadline(time.Now().Add(9*time.Second + 250*time.Millisecond)) }
	refresh()
	c.SetPongHandler(func(string) error { refresh(); return nil })
	go func() {
		t := time.NewTicker(3 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-p.done:
				return
			case <-t.C:
				if c.WriteControl(websocket.PingMessage, nil, time.Now().Add(3*time.Second)) != nil {
					c.Close()
					return
				}
			}
		}
	}()
	for {
		k, b, err := c.ReadMessage()
		if err != nil {
			return
		}
		var m packet
		if k == websocket.BinaryMessage {
			if len(b) < 8 || len(b) > block+8 {
				return
			}
			m.Reply = binary.BigEndian.Uint64(b)
			m.raw = b[8:]
		} else if json.Unmarshal(b, &m) != nil {
			return
		}
		if m.Reply != 0 {
			p.lock.Lock()
			ch := p.wait[m.Reply]
			p.lock.Unlock()
			if ch != nil {
				select {
				case ch <- m:
				default:
				}
			}
			continue
		}
		if m.Op == "offer" {
			go p.offer(m)
			continue
		}
		a := p.handle(m)
		if m.Seq != 0 {
			a.Reply = m.Seq
			if p.write(a) != nil {
				return
			}
		}
	}
}
func (e *Engine) Text(id, text string) error {
	if text == "" {
		return errors.New("请输入文本")
	}
	e.mu.Lock()
	p := e.peers[id]
	e.mu.Unlock()
	if p == nil {
		return ErrOffline
	}
	if _, err := p.call(packet{Op: "text", Text: text}); err != nil {
		return fmt.Errorf("未确认送达，请检查连接后重发")
	}
	return nil
}
func (p *peer) handle(m packet) packet {
	e := p.e
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.peers[p.dev.ID] != p {
		return packet{Error: Offline}
	}
	if m.Op == "text" {
		if m.Text != "" {
			e.received = m.Text
			e.from = p.dev.Name
		}
		return packet{}
	}
	t := e.find(m.ID)
	if t == nil || t.Peer != p.dev.ID {
		return packet{Error: "对方已无此任务，请重新发送"}
	}
	switch m.Op {
	case "resume":
		if !t.Sent || t.State == Paused {
			return packet{Error: "请由发送方继续任务"}
		}
		if t.State != Complete && !t.Running() {
			e.begin(p, t)
		}
	case "pause":
		if !t.Sent && t.State != Complete {
			t.state(Paused, "等待发送方继续")
			e.mark()
		}
	case "problem":
		if t.State != Paused && t.State != Complete && (m.State == Failed || m.State == Interrupted) {
			t.state(m.State, m.Error)
			p.releaseTask(t)
			e.mark()
		}
	case "open", "read", "close", "finish":
		if !t.Sent {
			return packet{Error: "任务方向错误"}
		}
		return p.serve(t, m)
	default:
		return packet{Error: "未知操作"}
	}
	return packet{}
}
func (e *Engine) Pause(id string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	t := e.find(id)
	if t == nil || !t.Sent || !t.Running() {
		return
	}
	t.state(Paused, "由发送方暂停")
	e.mark()
	if p := e.peers[t.Peer]; p != nil {
		p.releaseTask(t)
		go p.write(packet{Op: "pause", ID: id})
	}
}
func (e *Engine) Resume(id string) error {
	e.mu.Lock()
	t := e.find(id)
	if t == nil || t.State == Complete || t.Running() {
		e.mu.Unlock()
		return nil
	}
	p := e.peers[t.Peer]
	if p == nil {
		e.mu.Unlock()
		return ErrOffline
	}
	if t.Sent {
		e.begin(p, t)
		e.mu.Unlock()
		return nil
	}
	e.mu.Unlock()
	_, err := p.call(packet{Op: "resume", ID: id})
	return err
}
