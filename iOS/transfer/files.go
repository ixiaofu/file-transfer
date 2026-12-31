package transfer

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

const maxItems = 100000

func valid(s string) bool {
	if s == "." || !fs.ValidPath(s) || !filepath.IsLocal(filepath.FromSlash(s)) || strings.ContainsAny(s, "\\:*?\"<>|") {
		return false
	}
	for _, v := range strings.Split(s, "/") {
		if strings.HasSuffix(v, ".") || strings.HasSuffix(v, " ") {
			return false
		}
		for _, c := range v {
			if c < 32 {
				return false
			}
		}
	}
	return true
}
func title(list []Item) string {
	n := 0
	for _, f := range list {
		if !strings.Contains(f.Path, "/") {
			n++
		}
	}
	s := list[0].Path
	if n > 1 {
		s += fmt.Sprintf(" 等 %d 项", n)
	}
	return s
}
func hash(r io.Reader) (string, error) {
	h := sha256.New()
	_, err := io.Copy(h, r)
	return hex.EncodeToString(h.Sum(nil)), err
}
func scan(paths []string) ([]Item, error) {
	var list []Item
	seen := map[string]bool{}
	for _, name := range paths {
		base := filepath.Dir(filepath.Clean(name))
		err := filepath.WalkDir(name, func(s string, de fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(base, s)
			if err != nil {
				return err
			}
			rel = filepath.ToSlash(rel)
			if !valid(rel) || seen[rel] {
				return fmt.Errorf("重复或无效路径：%s", rel)
			}
			seen[rel] = true
			if len(list) >= maxItems {
				return errors.New("清单过大，请分批发送")
			}
			info, err := de.Info()
			if err != nil {
				return err
			}
			if !info.IsDir() && !info.Mode().IsRegular() || de.Type()&os.ModeSymlink != 0 {
				return fmt.Errorf("无法传输链接或特殊文件：%s", rel)
			}
			h, err := hidden(s)
			if err != nil {
				return err
			}
			f := Item{Entry: Entry{Path: rel, Dir: info.IsDir(), Hidden: h}, Source: s, Modified: info.ModTime().UnixNano()}
			if !f.Dir {
				f.Size = info.Size()
				fp, err := os.Open(s)
				if err != nil {
					return err
				}
				f.Digest, err = hash(fp)
				fp.Close()
				if err != nil {
					return err
				}
			}
			list = append(list, f)
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	if len(list) == 0 {
		return nil, errors.New("没有可传输的项目")
	}
	return list, nil
}
func (e *Engine) Send(id string, paths []string) (string, error) {
	e.mu.Lock()
	p := e.peers[id]
	selected := e.data.Selected
	e.mu.Unlock()
	if p == nil {
		return "", ErrOffline
	}
	items, err := scan(paths)
	if err != nil {
		return "", fmt.Errorf("无法读取发送内容：%w", err)
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.peers[id] != p || selected != e.data.Selected {
		return "", errors.New("目标已变更或离线，本次未发送")
	}
	t := &Task{ID: token(), Peer: id, Name: p.dev.Name, Title: title(items), Sent: true, Items: items, Created: time.Now()}
	for _, v := range items {
		t.Total += v.Size
	}
	e.data.Tasks = append(e.data.Tasks, t)
	e.begin(p, t)
	return t.ID, nil
}
func (e *Engine) begin(p *peer, t *Task) {
	t.epoch++
	epoch := t.epoch
	t.state(Queued, "等待接收端确认清单")
	m := packet{Op: "offer", ID: t.ID, State: "resume"}
	for _, f := range t.Items {
		m.Items = append(m.Items, f.Entry)
	}
	e.mark()
	go func() {
		if err := e.save(); err != nil {
			e.fail(p, t, epoch, Failed, "无法保存任务："+err.Error())
			return
		}
		a, err := p.call(m)
		e.mu.Lock()
		defer e.mu.Unlock()
		if t.epoch != epoch || !t.Running() {
			return
		}
		if err != nil {
			s := Failed
			if a.State == Interrupted || errors.Is(err, ErrOffline) {
				s = Interrupted
			}
			t.state(s, err.Error())
		} else if a.State == Complete {
			t.Album = a.Album
			complete(t)
		} else if t.State == Queued {
			t.Reason = ""
		}
		e.mark()
	}()
}
func complete(t *Task) {
	t.Finished = time.Now()
	t.state(Complete, "")
	t.Bytes = t.Total
	for i := range t.Items {
		t.Items[i].Offset = t.Items[i].Size
		t.Items[i].Done = true
	}
}
func validate(list []Entry) error {
	if len(list) == 0 || len(list) > maxItems {
		return errors.New("发送清单为空或过大")
	}
	known := map[string]bool{".": true}
	var total int64
	for _, f := range list {
		_, dup := known[f.Path]
		total += f.Size
		if !valid(f.Path) || dup || !known[path.Dir(f.Path)] || f.Size < 0 || total < 0 || f.Dir && (f.Size != 0 || f.Digest != "") || !f.Dir && len(f.Digest) != 64 {
			return fmt.Errorf("无效路径或文件清单：%.100s", f.Path)
		}
		known[f.Path] = f.Dir
	}
	return nil
}
func suffix(name string, i int, dir bool) string {
	if i == 1 {
		return name
	}
	ext := filepath.Ext(name)
	if dir || ext == name {
		ext = ""
	}
	return fmt.Sprintf("%s (%d)%s", strings.TrimSuffix(name, ext), i, ext)
}

// Assign output names once, including reservations for concurrent transfers.
func (e *Engine) prepare(t *Task) error {
	if t.Album {
		if err := os.MkdirAll(t.Folder, 0700); err != nil {
			return err
		}
	}
	r, err := os.OpenRoot(t.Folder)
	if err != nil {
		return err
	}
	defer r.Close()
	reserved := map[string]bool{}
	e.mu.Lock()
	for _, x := range e.data.Tasks {
		if !x.Sent && x.Folder == t.Folder {
			for _, f := range x.Items {
				if f.Local != "" && !f.Done {
					reserved[strings.ToLower(f.Local)] = true
				}
			}
		}
	}
	list := append([]Item(nil), t.Items...)
	e.mu.Unlock()
	parents := map[string]string{".": "."}
	for i, f := range list {
		if f.Local == "" {
			name := path.Base(f.Path)
			dir := parents[path.Dir(f.Path)]
			for n := 1; ; n++ {
				dest := filepath.Join(dir, suffix(name, n, f.Dir))
				k := strings.ToLower(dest)
				if reserved[k] {
					continue
				}
				_, err := r.Lstat(dest)
				if err == nil {
					continue
				}
				if !os.IsNotExist(err) {
					return err
				}
				if f.Dir {
					if err = r.Mkdir(dest, 0755); os.IsExist(err) {
						continue
					} else if err != nil {
						return err
					}
				}
				f.Local = dest
				reserved[k] = true
				if !f.Dir {
					f.Temp = filepath.Join(dir, ".ft-"+token()+".partial")
				}
				break
			}
			e.mu.Lock()
			t.Items[i].Local = f.Local
			t.Items[i].Temp = f.Temp
			e.mu.Unlock()
		}
		if f.Dir {
			if err := r.MkdirAll(f.Local, 0755); err != nil {
				return err
			}
			if f.Hidden {
				if err := hide(filepath.Join(t.Folder, f.Local)); err != nil {
					return err
				}
			}
			parents[f.Path] = f.Local
			e.mu.Lock()
			t.Items[i].Done = true
			e.mu.Unlock()
		}
	}
	return nil
}
func (p *peer) offer(m packet) {
	e := p.e
	albumReceipt := false
	respond := func(s string, err error) {
		a := packet{Reply: m.Seq, State: s, Album: albumReceipt}
		if err != nil {
			a.Error = err.Error()
		}
		p.write(a)
	}
	if _, err := hex.DecodeString(m.ID); err != nil || len(m.ID) != 32 {
		respond(Failed, errors.New("任务编号无效"))
		return
	}
	if err := validate(m.Items); err != nil {
		respond(Failed, err)
		return
	}
	e.diskMu.Lock()
	defer e.diskMu.Unlock()
	e.mu.Lock()
	if e.peers[p.dev.ID] != p {
		e.mu.Unlock()
		return
	}
	if e.data.Receipts[m.ID] == p.dev.ID {
		albumReceipt = e.data.AlbumReceipts[m.ID]
		e.mu.Unlock()
		respond(Complete, nil)
		return
	}
	t := e.find(m.ID)
	if t == nil {
		t = &Task{ID: m.ID, Peer: p.dev.ID, Name: p.dev.Name, Created: time.Now(), Folder: e.data.Config.Folder}
		for _, v := range m.Items {
			t.Items = append(t.Items, Item{Entry: v})
			t.Total += v.Size
		}
		t.Title = title(t.Items)
		if e.album != nil && allPhotos(m.Items) {
			t.Album = true
			t.Folder = e.albumFolder(t.ID)
		}
		e.data.Tasks = append(e.data.Tasks, t)
	} else {
		same := !t.Sent && t.Peer == p.dev.ID && len(m.Items) == len(t.Items)
		if same {
			for i, f := range t.Items {
				if f.Entry != m.Items[i] {
					same = false
					break
				}
			}
		}
		if !same {
			e.mu.Unlock()
			respond(Failed, errors.New("原清单已变更，请重新发送"))
			return
		}
		if t.State == Complete || t.Running() {
			s := t.State
			albumReceipt = t.Album
			e.mu.Unlock()
			respond(s, nil)
			return
		}
	}
	t.epoch++
	epoch := t.epoch
	t.state(Queued, "正在创建目录")
	t.ready = false
	e.mu.Unlock()
	err := e.prepare(t)
	if err == nil {
		err = e.save()
	}
	e.mu.Lock()
	if t.epoch == epoch {
		if err != nil {
			t.state(Interrupted, "接收目录不可写："+err.Error())
		} else {
			t.ready = true
			t.Reason = ""
		}
	}
	e.mark()
	e.mu.Unlock()
	respond(Interrupted, err)
}
func (e *Engine) fail(p *peer, t *Task, epoch uint64, state, why string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if t.epoch != epoch || !t.Running() {
		return
	}
	t.state(state, why)
	e.mark()
	go p.write(packet{Op: "problem", ID: t.ID, State: state, Error: why})
}

type lease struct {
	t    *Task
	i    int
	file *os.File
}

func (p *peer) release(key string) {
	if l := p.leases[key]; l != nil {
		l.file.Close()
		delete(p.leases, key)
		p.e.busy--
		l.t.Items[l.i].busy = false
	}
}
func (p *peer) releaseTask(t *Task) {
	for k, l := range p.leases {
		if l.t == t {
			p.release(k)
		}
	}
}
func (p *peer) serve(t *Task, m packet) packet {
	e := p.e
	if m.Op == "finish" {
		if t.State != Complete {
			t.Album = m.Album
			p.releaseTask(t)
			complete(t)
			e.mark()
		}
		return packet{}
	}
	if m.Index < 0 || m.Index >= len(t.Items) || !t.Running() {
		return packet{Error: "任务已暂停或中断", State: t.State}
	}
	f := &t.Items[m.Index]
	if f.Dir || m.Offset < 0 || m.Offset > f.Size {
		return packet{Error: "无效的文件位置"}
	}
	if m.Op == "open" {
		if e.busy >= MaxFiles || f.busy {
			return packet{State: "busy"}
		}
		fp, err := os.Open(f.Source)
		if err != nil {
			return packet{Error: "无法读取原文件：" + f.Path}
		}
		info, err := fp.Stat()
		if err != nil || info.Size() != f.Size || info.ModTime().UnixNano() != f.Modified || !info.Mode().IsRegular() {
			fp.Close()
			return packet{Error: "源文件已变更，请重新发送：" + f.Path}
		}
		key := token()
		p.leases[key] = &lease{t, m.Index, fp}
		e.busy++
		f.busy = true
		firstOpen := t.State == Queued
		t.state(Active, "")
		if firstOpen {
			for j := range t.Items {
				if t.Items[j].Dir {
					t.Items[j].Done = true
				}
			}
		}
		t.set(m.Index, m.Offset)
		return packet{Lease: key}
	}
	l := p.leases[m.Lease]
	if l == nil || l.t != t || l.i != m.Index {
		return packet{Error: "文件会话已失效"}
	}
	if m.Op == "close" {
		p.release(m.Lease)
		if m.State == Complete {
			f.Done = true
			t.set(m.Index, f.Size)
		}
		if t.Bytes == t.Total {
			t.state(Pending, "等待接收端保存确认")
		}
		return packet{}
	}
	size := min(int64(block), f.Size-m.Offset)
	if size == 0 {
		return packet{Error: "空数据请求"}
	}
	data := make([]byte, size)
	if _, err := l.file.ReadAt(data, m.Offset); err != nil {
		p.release(m.Lease)
		return packet{Error: "读取源文件失败：" + f.Path}
	}
	t.set(m.Index, m.Offset+size)
	t.delta += size
	if t.Bytes == t.Total {
		t.state(Pending, "等待接收端保存确认")
	}
	return packet{raw: data}
}
