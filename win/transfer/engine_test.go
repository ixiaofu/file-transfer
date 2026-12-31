package transfer

import (
	"bytes"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
func wait(t *testing.T, ok func() bool) {
	t.Helper()
	end := time.Now().Add(25 * time.Second)
	for !ok() {
		if time.Now().After(end) {
			t.Fatal("timeout")
		}
		time.Sleep(10 * time.Millisecond)
	}
}
func free(t *testing.T) int {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	must(t, err)
	defer ln.Close()
	return ln.Addr().(*net.TCPAddr).Port
}
func newEngine(t *testing.T) *Engine {
	e, err := Open(t.TempDir(), t.TempDir(), "windows-laptop", free(t))
	must(t, err)
	if !e.View().Ready {
		t.Fatal(e.View())
	}
	t.Cleanup(e.Close)
	return e
}
func addr(e *Engine) string { return "127.0.0.1:" + strconv.Itoa(e.View().Config.Port) }
func status(e *Engine, id string) string {
	for _, x := range e.View().Tasks {
		if x.ID == id {
			return x.State
		}
	}
	return ""
}
func TestDuplex(t *testing.T) {
	a, b := newEngine(t), newEngine(t)
	cfg := b.View().Config
	pwd := "测试"
	must(t, b.Apply(cfg, &pwd))
	if _, err := a.Connect(addr(b), ""); err == nil {
		t.Fatal("bad password")
	}
	id, err := a.Connect(addr(b), pwd)
	must(t, err)
	wait(t, func() bool { return b.View().Online == 1 })
	back := b.View().Devices[0].ID
	if _, err := a.Connect(addr(b), pwd); err != nil || a.View().Online != 1 {
		t.Fatal("duplicate")
	}
	must(t, a.Text(id, "one"))
	must(t, a.Text(id, " 中文\n  abc  "))
	must(t, b.Text(back, "返回"))
	if a.View().Text != "返回" || b.View().Text != " 中文\n  abc  " || len(a.View().Tasks) > 0 {
		t.Fatal("text")
	}
	root := filepath.Join(t.TempDir(), "源码")
	must(t, os.MkdirAll(filepath.Join(root, ".git", "empty"), 0700))
	must(t, hide(filepath.Join(root, ".git")))
	for i := 0; i < 25; i++ {
		must(t, os.WriteFile(filepath.Join(root, fmt.Sprint(i)), bytes.Repeat([]byte{byte(i)}, i*1024), 0600))
	}
	must(t, os.WriteFile(filepath.Join(root, ".git", ".env"), []byte("test"), 0600))
	must(t, os.Mkdir(filepath.Join(cfg.Folder, "源码"), 0700))
	x, err := a.Send(id, []string{root})
	must(t, err)
	y, err := b.Send(back, []string{root})
	must(t, err)
	wait(t, func() bool {
		for _, e := range []*Engine{a, b} {
			v := e.View()
			if v.Slots > 10 {
				t.Fatal("slots")
			}
			for _, q := range v.Tasks {
				if q.State == Interrupted || q.State == Failed {
					t.Fatal(q.State, q.Reason)
				}
			}
		}
		return status(a, x) == Complete && status(b, y) == Complete
	})
	for _, pair := range []struct {
		e      *Engine
		folder string
	}{{a, "源码"}, {b, "源码 (2)"}} {
		dest := filepath.Join(pair.e.View().Config.Folder, pair.folder)
		_, err := os.Stat(filepath.Join(dest, ".git", "empty"))
		must(t, err)
		hiddenFlag, err := hidden(filepath.Join(dest, ".git"))
		must(t, err)
		if !hiddenFlag {
			t.Fatal("hidden attribute")
		}
		data, err := os.ReadFile(filepath.Join(dest, ".git", ".env"))
		must(t, err)
		if string(data) != "test" {
			t.Fatal("bad contents")
		}
		pair.e.Delete("")
		if len(pair.e.View().Tasks) != 0 {
			t.Fatal("history")
		}
		_, err = os.Stat(filepath.Join(dest, "0"))
		must(t, err)
	}
}
func TestResume(t *testing.T) {
	a, b := newEngine(t), newEngine(t)
	id, err := a.Connect(addr(b), "")
	must(t, err)
	src := filepath.Join(t.TempDir(), "resume.bin")
	data := bytes.Repeat([]byte("0123456789abcdef"), 3<<20)
	must(t, os.WriteFile(src, data, 0600))
	k, err := a.Send(id, []string{src})
	must(t, err)
	wait(t, func() bool { v := b.View(); return len(v.Tasks) > 0 && v.Tasks[0].Bytes > 0 })
	a.Pause(k)
	wait(t, func() bool { return status(b, k) == Paused })
	b.Delete("")
	if status(b, k) != Paused {
		t.Fatal("deleted unfinished")
	}
	must(t, a.Resume(k))
	wait(t, func() bool { return status(b, k) == Active })
	a.Disconnect(id)
	wait(t, func() bool { return status(b, k) == Interrupted && a.View().Online == 0 && b.View().Slots == 0 })
	if b.Resume(k) == nil {
		t.Fatal("offline resume")
	}
	file := b.file
	cfg := b.View().Config
	b.Close()
	b, err = Open(filepath.Dir(file), cfg.Folder, "windows-laptop", cfg.Port)
	must(t, err)
	defer b.Close()
	_, err = a.Connect(addr(b), "")
	must(t, err)
	wait(t, func() bool { return status(a, k) == Complete && status(b, k) == Complete })
	got, err := os.ReadFile(filepath.Join(cfg.Folder, "resume.bin"))
	must(t, err)
	if !bytes.Equal(data, got) || len(b.View().Tasks) != 1 {
		t.Fatal("bad resume")
	}
}
func TestPathsAndRollback(t *testing.T) {
	for _, s := range []string{"../file", "/bad", "c:/temp", "a\\b", "foo:stream", "a/../dir", "a."} {
		if valid(s) {
			t.Fatal(s)
		}
	}
	a, b := newEngine(t), newEngine(t)
	cfg := a.View().Config
	cfg.Port = b.View().Config.Port
	if a.Apply(cfg, nil) == nil || a.View().Config.Port == cfg.Port {
		t.Fatal("port conflict")
	}
	if _, err := a.Connect(addr(a), ""); err == nil {
		t.Fatal("self")
	}
	if _, err := b.Connect(addr(a), ""); err != nil {
		t.Fatal("old listener unavailable", err)
	}
}
