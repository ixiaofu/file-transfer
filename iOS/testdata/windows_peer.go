// Build from the win module. Sends only the temporary test fixture.
package main

import (
	"filetransfer/win/transfer"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"time"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}
func main() {
	dir, err := os.MkdirTemp("", "FileTransfer-mobile-")
	check(err)
	defer os.RemoveAll(dir)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	check(err)
	port := ln.Addr().(*net.TCPAddr).Port
	ln.Close()
	e, err := transfer.Open(filepath.Join(dir, "config"), dir, "windows-desktop", port)
	check(err)
	defer e.Close()
	peer, err := e.Connect(os.Args[1], "")
	check(err)
	check(e.Text(peer, "来自 Windows 的文本\n第二行"))
	e.Select(peer)
	f, err := os.Create(filepath.Join(dir, "Windows 样本.bin"))
	check(err)
	check(f.Truncate(32 << 20))
	check(f.Close())
	_, err = e.Send(peer, []string{f.Name()})
	check(err)
	for start := time.Now(); time.Since(start) < 70*time.Second; {
		v := e.Screen("")
		if len(v.Tasks) > 0 && v.Tasks[0].Ended() {
			if v.Tasks[0].State != transfer.Complete {
				panic(v.Tasks[0].Reason)
			}
			fmt.Println("PASS Windows to", v.Devices[0].Model, "text and", v.Tasks[0].Bytes, "bytes")
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	panic("transfer timed out")
}
