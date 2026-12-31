package transfer

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestIntegrityRetryAndReceiverResume(t *testing.T) {
	a, b := newEngine(t), newEngine(t)
	id, err := a.Connect(addr(b), "")
	must(t, err)
	path := filepath.Join(t.TempDir(), "input.txt")
	must(t, os.WriteFile(path, []byte("good"), 0600))
	info, err := os.Stat(path)
	must(t, err)
	// Hold the receiver before it allocates its first file.
	b.diskMu.Lock()
	key, err := a.Send(id, []string{path})
	must(t, err)
	must(t, os.WriteFile(path, []byte("bad!"), 0600))
	must(t, os.Chtimes(path, info.ModTime(), info.ModTime()))
	b.diskMu.Unlock()
	wait(t, func() bool { return status(b, key) == Failed && status(a, key) == Failed })
	dest := filepath.Join(b.View().Config.Folder, "input.txt")
	if _, err := os.Stat(dest); !os.IsNotExist(err) {
		t.Fatal("corrupted file published")
	}
	must(t, os.WriteFile(path, []byte("good"), 0600))
	must(t, os.Chtimes(path, info.ModTime(), info.ModTime()))
	must(t, b.Resume(key))
	wait(t, func() bool { return status(a, key) == Complete && status(b, key) == Complete })
	got, err := os.ReadFile(dest)
	must(t, err)
	if string(got) != "good" || len(b.View().Tasks) != 1 {
		t.Fatal("resume failed")
	}
	// Simulate an acknowledgement lost just before the initiating process exited.
	b.Delete(key)
	a.mu.Lock()
	a.find(key).state(Interrupted, "")
	a.mu.Unlock()
	must(t, a.Resume(key))
	wait(t, func() bool { return status(a, key) == Complete })
	if len(b.View().Tasks) != 0 {
		t.Fatal("history came back")
	}
	names, err := os.ReadDir(b.View().Config.Folder)
	must(t, err)
	if len(names) != 1 {
		t.Fatal(names)
	}
}
func TestManualPauseAndSourceChange(t *testing.T) {
	a, b := newEngine(t), newEngine(t)
	id, err := a.Connect(addr(b), "")
	must(t, err)
	path := filepath.Join(t.TempDir(), "source")
	must(t, os.WriteFile(path, []byte("init"), 0600))
	b.diskMu.Lock()
	k, err := a.Send(id, []string{path})
	must(t, err)
	a.Pause(k)
	b.diskMu.Unlock()
	wait(t, func() bool { return status(b, k) == Paused })
	a.Disconnect(id)
	wait(t, func() bool { return a.View().Online == 0 && b.View().Online == 0 })
	_, err = a.Connect(addr(b), "")
	must(t, err)
	time.Sleep(150 * time.Millisecond)
	if status(a, k) != Paused || status(b, k) != Paused {
		t.Fatal("reconnected with pause lost")
	}
	if b.Resume(k) == nil {
		t.Fatal("receiver unpaused sender")
	}
	must(t, os.WriteFile(path, []byte("changed"), 0600))
	must(t, a.Resume(k))
	wait(t, func() bool { return status(a, k) == Failed && status(b, k) == Failed })
	if len(b.View().Tasks) != 1 {
		t.Fatal("duplicate task")
	}
}
func TestConnectionLimit(t *testing.T) {
	a, b := newEngine(t), newEngine(t)
	b.mu.Lock()
	for i := range MaxPeers {
		b.peers[string(rune(i))] = nil
	}
	b.mu.Unlock()
	_, err := a.Connect(addr(b), "")
	b.mu.Lock()
	clear(b.peers)
	b.mu.Unlock()
	if err == nil || err.Error() != limitMsg {
		t.Fatal(err)
	}
}
func TestBrokenDirectory(t *testing.T) {
	a, b := newEngine(t), newEngine(t)
	old := b.View().Config
	d := filepath.Join(t.TempDir(), "missing")
	cfg := old
	cfg.Folder = d
	if b.Apply(cfg, nil) == nil || !b.View().Ready {
		t.Fatal("must reject invalid path and preserve old settings")
	}
	must(t, os.Mkdir(d, 0700))
	must(t, b.Apply(cfg, nil))
	_, err := a.Connect(addr(b), "")
	must(t, err)
	must(t, os.Remove(d))
	if b.Check() == nil || b.View().Ready {
		t.Fatal("missing folder")
	}
	must(t, b.Apply(old, nil))
	if !b.View().Ready {
		t.Fatal("retry failed")
	}
}
