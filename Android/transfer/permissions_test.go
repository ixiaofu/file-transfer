//go:build darwin

package transfer

import (
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

func TestPermissionGate(t *testing.T) {
	folder := t.TempDir()
	a, err := OpenPending(t.TempDir(), folder, "Mac mini", free(t))
	must(t, err)
	defer a.Close()
	if a.View().Ready {
		t.Fatal("premature listener")
	}
	if c, x := net.DialTimeout("tcp", addr(a), time.Second); x == nil {
		c.Close()
		t.Fatal("listener exists before activation")
	}
	must(t, a.Apply(a.View().Config, nil))
	b := newEngine(t)
	_, err = b.Connect(addr(a), "")
	must(t, err)
	a.Suspend("本地网络访问已关闭")
	wait(t, func() bool { return b.View().Online == 0 && !a.View().Ready })
	must(t, a.Apply(a.View().Config, nil))
	if !a.View().Ready {
		t.Fatal("permission retry")
	}
}

func TestFinderAttributesAndPublish(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "sample")
	must(t, os.WriteFile(file, []byte("verified"), 0600))
	must(t, hide(file))
	var st unix.Stat_t
	must(t, unix.Stat(file, &st))
	if st.Flags&unix.UF_HIDDEN == 0 {
		t.Fatal("Finder hidden flag missing")
	}
	root, err := os.OpenRoot(dir)
	must(t, err)
	defer root.Close()
	dest := filepath.Join(dir, "occupied")
	must(t, os.WriteFile(dest, []byte("keep"), 0600))
	if publish(root, dir, "sample", "occupied") == nil {
		t.Fatal("overwrote another file")
	}
	data, err := os.ReadFile(dest)
	must(t, err)
	if string(data) != "keep" {
		t.Fatal("destination modified")
	}
	must(t, publish(root, dir, "sample", "final"))
}
