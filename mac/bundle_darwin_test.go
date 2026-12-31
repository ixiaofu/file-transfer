package main

import (
	"crypto/rand"
	"filetransfer/mac/transfer"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestBundle(t *testing.T) {
	bundle := os.Getenv("FT_APP")
	if bundle == "" {
		t.Skip("set FT_APP to an ad hoc signed app")
	}
	home := t.TempDir()
	folder := filepath.Join(home, "Downloads")
	if err := os.MkdirAll(folder, 0700); err != nil {
		t.Fatal(err)
	}
	config := filepath.Join(home, "Library", "Application Support", "FileTransfer")
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	ln.Close()
	pwd := rand.Text()
	e, err := transfer.OpenPending(config, folder, "Mac", port)
	if err != nil {
		t.Fatal(err)
	}
	if err = e.Apply(e.View().Config, &pwd); err != nil {
		t.Fatal(err)
	}
	e.Close()
	cmd := exec.Command(filepath.Join(bundle, "Contents", "MacOS", "FileTransfer"))
	cmd.Env = append(os.Environ(), "HOME="+home)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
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
	t.Log("started signed app pid", cmd.Process.Pid)
	peer := testEngine(t)
	address := fmt.Sprintf("127.0.0.1:%d", port)
	var id string
	for i := 0; i < 100; i++ {
		select {
		case err := <-done:
			t.Fatal("app quit early", err)
		case <-time.After(170 * time.Millisecond):
		}
		if id, err = peer.Connect(address, pwd); err == nil {
			break
		}
	}
	if err != nil {
		t.Fatal("app not listening", err)
	}
	t.Log("connected", peer.View().Devices[0].Model)
	if err = peer.Text(id, "你好，Mac！\n多行文本"); err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(t.TempDir(), "测试文件.txt")
	data := "FileTransfer 测试内容"
	if err = os.WriteFile(src, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	_, err = peer.Send(id, []string{src})
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 100; i++ {
		if peer.View().Tasks[0].State == transfer.Complete {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	bytes, err := os.ReadFile(filepath.Join(folder, filepath.Base(src)))
	if err != nil || string(bytes) != data || peer.View().Tasks[0].State != transfer.Complete {
		t.Fatal("incoming data", err)
	}
	t.Log("authenticated session, Chinese text receipt, saved file verified")
	time.Sleep(600 * time.Millisecond)
}
