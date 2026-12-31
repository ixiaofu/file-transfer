// Run from the sibling mac module. The simulator connects via loopback.
package main

import (
	"filetransfer/mac/transfer"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func must(err error) {
	if err != nil {
		panic(err)
	}
}
func main() {
	root := os.Args[1]
	must(os.MkdirAll(root, 0700))
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	must(err)
	port := ln.Addr().(*net.TCPAddr).Port
	ln.Close()
	e, err := transfer.Open(filepath.Join(root, "support"), root, "Mac mini", port)
	must(err)
	defer e.Close()
	password := "fixture"
	must(e.Apply(e.View().Config, &password))
	must(os.WriteFile(filepath.Join(root, "port"), []byte(fmt.Sprint(port)), 0600))
	deadline := time.Now().Add(100 * time.Second)
	wait := func(cond func(transfer.View) bool) {
		for time.Now().Before(deadline) {
			v := e.View()
			if cond(v) {
				return
			}
			time.Sleep(80 * time.Millisecond)
		}
		for _, j := range e.View().Tasks {
			fmt.Println(j.Title, j.State, j.Reason)
		}
		panic("timeout")
	}
	wait(func(v transfer.View) bool { return v.Online == 1 && strings.Contains(v.Text, "发送回执") })
	d := e.View().Devices[0]
	fmt.Println("peer", d.Model, d.Name, "text", e.View().Text)
	must(e.Text(d.ID, "桌面端发来消息"))
	album := filepath.Join(root, "旅行相册")
	mixed := filepath.Join(root, "项目源码")
	must(os.MkdirAll(album, 0700))
	must(os.MkdirAll(filepath.Join(mixed, ".config", "empty"), 0700))
	must(os.WriteFile(filepath.Join(mixed, ".config", "hello.txt"), []byte("hello"), 0600))
	for i, name := range []string{"iphone", "ipad"} {
		data, err := os.ReadFile("design/concepts/slices/device/" + name + ".png")
		must(err)
		must(os.WriteFile(filepath.Join(album, name+".png"), data, 0600))
		if i == 0 {
			must(os.WriteFile(filepath.Join(mixed, "封面.png"), data, 0600))
		}
	}
	e.Select(d.ID)
	_, err = e.Send(d.ID, []string{mixed})
	must(err)
	_, err = e.Send(d.ID, []string{album})
	must(err)
	wait(func(v transfer.View) bool {
		if len(v.Tasks) < 3 {
			return false
		}
		for _, j := range v.Tasks {
			if !j.Ended() {
				return false
			}
		}
		return true
	})
	count := 0
	for _, j := range e.View().Tasks {
		fmt.Println(j.Title, j.State, "album", j.Album)
		if j.State != transfer.Complete {
			panic(j.Reason)
		}
		if j.Album {
			count++
		}
	}
	data, err := os.ReadFile(filepath.Join(root, "移动端样本.txt"))
	must(err)
	if string(data) != d.Model+" 共享工程" || count != 1 {
		panic("unexpected contents")
	}
	fmt.Println("PASS", d.Model)
	time.Sleep(6 * time.Second)
}
