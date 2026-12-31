package transfer

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

func (e *Engine) schedule() {
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, t := range e.data.Tasks {
		if t.Sent || !t.ready || !t.Running() || time.Now().Before(t.next) {
			continue
		}
		p := e.peers[t.Peer]
		if p == nil {
			continue
		}
		all := true
		for i := range t.Items {
			f := &t.Items[i]
			if f.Done {
				continue
			}
			all = false
			if f.busy {
				continue
			}
			if e.busy >= MaxFiles {
				return
			}
			f.busy = true
			e.busy++
			go e.pull(p, t, t.epoch, i)
		}
		if all {
			t.ready = false
			t.state(Pending, "正在核对保存结果")
			go e.finalize(p, t, t.epoch)
		}
	}
}
func (e *Engine) finalize(p *peer, t *Task, epoch uint64) {
	e.mu.Lock()
	items := append([]Item(nil), t.Items...)
	e.mu.Unlock()
	root, err := os.OpenRoot(t.Folder)
	if err == nil {
		defer root.Close()
		for i, f := range items {
			stat, ex := root.Stat(f.Local)
			if ex != nil || stat.IsDir() != f.Dir || (!f.Dir && stat.Size() != f.Size) {
				err = fmt.Errorf("请检查保存位置：%s", f.Local)
				e.mu.Lock()
				if t.epoch == epoch {
					t.Items[i].Done = false
				}
				e.mu.Unlock()
				break
			}
		}
	}
	if err != nil {
		e.fail(p, t, epoch, Interrupted, err.Error())
		return
	}
	e.mu.Lock()
	if t.epoch != epoch {
		e.mu.Unlock()
		return
	}
	if t.Album {
		importImages := e.album
		e.mu.Unlock()
		if importImages == nil {
			e.fail(p, t, epoch, Failed, "相册未就绪")
			return
		}
		files := make([]string, 0, len(items))
		for _, item := range items {
			if !item.Dir {
				files = append(files, filepath.Join(t.Folder, item.Local))
			}
		}
		e.albumMu.Lock()
		defer e.albumMu.Unlock()
		e.mu.Lock()
		if t.epoch != epoch {
			e.mu.Unlock()
			return
		}
		t.Reason = "正在保存到相册"
		e.mu.Unlock()
		if err := importImages(t.ID, files); err != nil {
			e.fail(p, t, epoch, Failed, err.Error())
			return
		}
		e.mu.Lock()
		if t.epoch != epoch {
			e.mu.Unlock()
			return
		}
	}
	complete(t)
	e.mark()
	e.mu.Unlock()
	if err := e.save(); err != nil {
		p.conn.Close()
		return
	}
	if t.Album && t.Folder == e.albumFolder(t.ID) {
		os.RemoveAll(t.Folder)
	}
	p.call(packet{Op: "finish", ID: t.ID, Album: t.Album})
}
func (e *Engine) pull(p *peer, t *Task, epoch uint64, i int) {
	e.mu.Lock()
	f := t.Items[i]
	e.mu.Unlock()
	defer func() {
		e.mu.Lock()
		defer e.mu.Unlock()
		t.Items[i].busy = false
		e.busy--
	}()
	pause := func(err error) {
		e.fail(p, t, epoch, Interrupted, "请检查磁盘空间、权限或文件占用："+err.Error())
	}
	active := func() bool { e.mu.Lock(); defer e.mu.Unlock(); return t.epoch == epoch && t.Running() }
	root, err := os.OpenRoot(t.Folder)
	if err != nil {
		pause(err)
		return
	}
	defer root.Close()
	if !active() {
		return
	}
	// A crash between publishing and persisting must not produce a second copy.
	if st, err := root.Lstat(f.Local); err == nil {
		if st.Mode().IsRegular() && st.Size() == f.Size {
			fp, x := root.Open(f.Local)
			if x == nil {
				sum, x := hash(fp)
				fp.Close()
				if x == nil && sum == f.Digest {
					if f.Hidden {
						if x = hide(filepath.Join(t.Folder, f.Local)); x != nil {
							pause(x)
							return
						}
					}
					e.mu.Lock()
					if t.epoch == epoch {
						t.Items[i].Done = true
						t.set(i, f.Size)
					}
					e.mu.Unlock()
					return
				}
			}
		}
		pause(errors.New("目标已存在，未覆盖，请先移走 " + f.Local))
		return
	}
	if st, x := root.Lstat(f.Temp); x == nil && !st.Mode().IsRegular() {
		pause(errors.New("临时文件异常"))
		return
	}
	fp, err := root.OpenFile(f.Temp, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		pause(err)
		return
	}
	defer fp.Close()
	st, err := fp.Stat()
	if err != nil {
		pause(err)
		return
	}
	pos := st.Size()
	if pos > f.Size {
		if err = fp.Truncate(0); err != nil {
			pause(err)
			return
		}
		pos = 0
	}
	if err := reserveCheck(t.Folder, f.Size-pos); err != nil {
		pause(err)
		return
	}
	m := packet{Op: "open", ID: t.ID, Index: i, Offset: pos}
	a, err := p.call(m)
	if !active() {
		if a.Lease != "" {
			p.write(packet{Op: "close", ID: t.ID, Index: i, Lease: a.Lease})
		}
		return
	}
	if err != nil {
		if a.State == Paused {
			e.mu.Lock()
			if t.epoch == epoch {
				t.state(Paused, "等待发送方继续")
			}
			e.mu.Unlock()
			return
		}
		e.fail(p, t, epoch, Failed, err.Error())
		return
	}
	if a.State == "busy" {
		e.mu.Lock()
		t.next = time.Now().Add(100 * time.Millisecond)
		if e.data.Self > p.dev.ID {
			t.next = t.next.Add(240 * time.Millisecond)
		}
		e.mu.Unlock()
		return
	}
	m.Lease = a.Lease
	m.Op = "read"
	defer func() { m.Op = "close"; p.write(m) }()
	e.mu.Lock()
	if t.epoch == epoch {
		t.state(Active, "")
		t.set(i, pos)
	}
	e.mu.Unlock()
	for retry := 0; retry < 2; retry++ {
		for pos < f.Size {
			if !active() {
				return
			}
			m.Offset = pos
			a, err = p.call(m)
			if !active() {
				return
			}
			if err != nil || len(a.raw) == 0 || int64(len(a.raw)) > f.Size-pos {
				if err == nil {
					err = io.ErrUnexpectedEOF
				}
				e.fail(p, t, epoch, Interrupted, err.Error())
				return
			}
			n, x := fp.WriteAt(a.raw, pos)
			if x != nil {
				pause(x)
				return
			}
			pos += int64(n)
			e.mu.Lock()
			if t.epoch == epoch {
				t.set(i, pos)
				t.delta += int64(n)
			}
			e.mu.Unlock()
		}
		if !active() {
			return
		}
		if err = fp.Sync(); err != nil {
			pause(err)
			return
		}
		if _, err = fp.Seek(0, 0); err != nil {
			pause(err)
			return
		}
		sum, x := hash(fp)
		if x != nil {
			pause(x)
			return
		}
		if sum == f.Digest {
			break
		}
		if x = fp.Truncate(0); x != nil {
			pause(x)
			return
		}
		pos = 0
		if retry == 1 {
			e.fail(p, t, epoch, Failed, "文件内容不一致，重试后仍失败："+f.Path)
			return
		}
	}
	if !active() {
		return
	}
	if err = fp.Close(); err != nil {
		pause(err)
		return
	}
	if err = publish(root, t.Folder, f.Temp, f.Local); err != nil {
		pause(err)
		return
	}
	if f.Hidden {
		if err = hide(filepath.Join(t.Folder, f.Local)); err != nil {
			pause(err)
			return
		}
	}
	m.State = Complete
	e.mu.Lock()
	if t.epoch == epoch {
		t.Items[i].Done = true
		t.set(i, f.Size)
		e.mark()
	}
	e.mu.Unlock()
}
