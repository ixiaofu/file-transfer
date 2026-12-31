package main

import (
	"bytes"
	"crypto/rand"
	"filetransfer/mac/transfer"
	"fmt"
	"golang.org/x/sys/unix"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestInterop(t *testing.T) {
	ip, host, peer := os.Getenv("FT_LAN_IP"), os.Getenv("FT_WIN_SSH"), os.Getenv("FT_WIN_PEER")
	if ip == "" || host == "" || peer == "" {
		t.Skip("set integration environment to run the Windows peer")
	}
	if !net.ParseIP(ip).IsPrivate() {
		t.Fatal("LAN address required")
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := l.Addr().(*net.TCPAddr).Port
	l.Close()
	root := t.TempDir()
	e, err := transfer.OpenPending(t.TempDir(), root, deviceModel(), port)
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	pwd := rand.Text()
	if err = e.Apply(e.View().Config, &pwd); err != nil {
		t.Fatal(err)
	}
	var log bytes.Buffer
	cmd := exec.Command("ssh", host, peer, fmt.Sprintf("%s:%d", ip, port))
	cmd.Stdin = strings.NewReader(pwd + "\n")
	cmd.Stdout = &log
	cmd.Stderr = &log
	if err = cmd.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	defer func() {
		if cmd.Process.Kill() == nil {
			<-done
		}
	}()
	for start := time.Now(); e.View().Online == 0; {
		select {
		case err := <-done:
			t.Fatal("peer exited", err, log.String())
		case <-time.After(20 * time.Millisecond):
		}
		if time.Since(start) > 12*time.Second {
			t.Fatal("no connection")
		}
	}
	id := e.View().Devices[0].ID
	if err = e.Text(id, "macOS → Windows\n换行"); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "来自 Mac")
	if err = os.MkdirAll(filepath.Join(dir, "空目录"), 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "隐藏文件.bin")
	if err = os.WriteFile(path, bytes.Repeat([]byte("Mac"), 512*1024), 0600); err != nil {
		t.Fatal(err)
	}
	if err = unix.Chflags(path, unix.UF_HIDDEN); err != nil {
		t.Fatal(err)
	}
	if _, err = e.Send(id, []string{dir}); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err, log.String())
		}
	case <-time.After(26 * time.Second):
		t.Fatal("no peer receipt")
	}
	t.Log(log.String())
	v := e.View()
	if len(v.Tasks) != 2 || v.Text != "Windows → macOS\n  中文  " || v.Tasks[0].State != transfer.Complete || v.Tasks[1].State != transfer.Complete {
		t.Fatal("incomplete duplex transfer")
	}
	file := filepath.Join(root, "来自 Windows", "隐藏文件.bin")
	data, err := os.ReadFile(file)
	if err != nil || !bytes.Equal(data, bytes.Repeat([]byte("Windows"), 256*1024)) {
		t.Fatal("bad bytes", err)
	}
	var st unix.Stat_t
	if err = unix.Stat(file, &st); err != nil || st.Flags&unix.UF_HIDDEN == 0 {
		t.Fatal("missing hidden flag", err)
	}
	if _, err = os.Stat(filepath.Join(root, "来自 Windows", "空目录")); err != nil {
		t.Fatal(err)
	}
	t.Log("macOS received Windows UTF-8 text, bytes, empty folder and hidden attribute")
}
