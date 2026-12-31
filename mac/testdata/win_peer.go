// Run only as the Windows counterpart of TestInterop. Build from the win module.
package main

import (
	"bufio"
	"bytes"
	"filetransfer/win/transfer"
	"fmt"
	"golang.org/x/sys/windows"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}
func main() {
	root, err := os.MkdirTemp("", "FileTransfer-LAN-")
	check(err)
	defer os.RemoveAll(root)
	l, err := net.Listen("tcp", "127.0.0.1:0")
	check(err)
	port := l.Addr().(*net.TCPAddr).Port
	l.Close()
	e, err := transfer.Open(filepath.Join(root, "config"), root, "windows-desktop", port)
	check(err)
	defer e.Close()
	input := bufio.NewScanner(os.Stdin)
	if !input.Scan() {
		panic("missing test password")
	}
	pwd := strings.TrimSpace(input.Text())
	check(e.Apply(e.View().Config, &pwd))
	id, err := e.Connect(os.Args[1], pwd)
	check(err)
	check(e.Text(id, "Windows → macOS\n  中文  "))
	name := filepath.Join(root, "来自 Windows")
	check(os.MkdirAll(filepath.Join(name, "空目录"), 0700))
	path := filepath.Join(name, "隐藏文件.bin")
	check(os.WriteFile(path, bytes.Repeat([]byte("Windows"), 256*1024), 0600))
	p, err := windows.UTF16PtrFromString(path)
	check(err)
	check(windows.SetFileAttributes(p, windows.FILE_ATTRIBUTE_HIDDEN))
	_, err = e.Send(id, []string{name})
	check(err)
	for start := time.Now(); time.Since(start) < 22*time.Second; {
		v := e.View()
		if len(v.Tasks) == 2 && v.Tasks[0].State == transfer.Complete && v.Tasks[1].State == transfer.Complete && v.Text == "macOS → Windows\n换行" {
			file := filepath.Join(root, "来自 Mac", "隐藏文件.bin")
			data, err := os.ReadFile(file)
			check(err)
			if !bytes.Equal(data, bytes.Repeat([]byte("Mac"), 512*1024)) {
				panic("bad bytes")
			}
			p, err := windows.UTF16PtrFromString(file)
			check(err)
			attr, err := windows.GetFileAttributes(p)
			check(err)
			if attr&windows.FILE_ATTRIBUTE_HIDDEN == 0 {
				panic("lost hidden bit")
			}
			if _, err = os.Stat(filepath.Join(root, "来自 Mac", "空目录")); err != nil {
				panic(err)
			}
			fmt.Println("Windows received macOS UTF-8 text, bytes, empty folder and hidden attribute")
			time.Sleep(500 * time.Millisecond)
			return
		}
		time.Sleep(30 * time.Millisecond)
	}
	panic("Windows test timed out")
}
