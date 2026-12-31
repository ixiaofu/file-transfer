package main

import (
	"bufio"
	"encoding/base64"
	"encoding/json"
	"errors"
	"filetransfer/android/artwork"
	"filetransfer/android/transfer"
	"fmt"
	"golang.org/x/sys/unix"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

var core *transfer.Engine
var initialize sync.Once
var initErr error

type command struct {
	Op, ID, IP, Port, Dir, Folder, Model, Text, Address string
	Secret                                              *string
	Paths                                               []string
}

// The UI owns MediaStore. Exchange length-independent JSON lines through the
// app-private pipes to allow simultaneous transfers and album confirmations.
var lock sync.Mutex
var receipts = map[string]chan bool{}

func reply(value any) { b, _ := json.Marshal(value); fmt.Println(string(b)) }
func writeAlbum(id string, paths []string) error {
	c := make(chan bool, 1)
	lock.Lock()
	receipts[id] = c
	lock.Unlock()
	defer func() { lock.Lock(); delete(receipts, id); lock.Unlock() }()
	reply(map[string]any{"album": id, "paths": paths})
	select {
	case ok := <-c:
		if ok {
			return nil
		}
	case <-time.After(20 * time.Minute):
	}
	return errors.New("无法保存到系统相册，请检查存储权限和可用空间")
}
func run(q command) (any, error) {
	if q.Op == "start" {
		initialize.Do(func() {
			transfer.UpdateAddresses(q.Paths)
			core, initErr = transfer.OpenPending(q.Dir, q.Folder, q.Model, 9000)
			if core != nil {
				core.SetAlbumWriter(writeAlbum)
				core.Prune()
			}
		})
	}
	if initErr != nil {
		return nil, initErr
	}
	e := core
	if e == nil {
		return nil, errors.New("尚未启动")
	}
	switch q.Op {
	case "start", "view":
		v := e.Screen(q.ID)
		type device struct {
			ID, Name, Model, Addr, Image string
			Online                       bool
		}
		type item struct {
			Path, Image, Local string
			Size, Offset       int64
			Dir, Done          bool
		}
		type task struct {
			ID, Peer, Name, Title, State, Reason, Folder string
			Album, Sent                                  bool
			Created, Finished, Rate, Total, Bytes        int64
			Items                                        []item
		}
		devices := []device{}
		tasks := []task{}
		for _, d := range v.Devices {
			devices = append(devices, device{d.ID, d.Name, d.Model, d.Addr, artwork.Device(d.Model), d.Online})
		}
		for _, t := range v.Tasks {
			files := []item{}
			for _, f := range t.Items {
				files = append(files, item{f.Path, artwork.Cover(f.Path, f.Dir), f.Local, f.Size, f.Offset, f.Dir, f.Done})
			}
			tasks = append(tasks, task{t.ID, t.Peer, t.Name, t.Title, t.State, t.Reason, t.Folder, t.Album, t.Sent, t.Created.UnixMilli(), t.Finished.UnixMilli(), t.Rate, t.Total, t.Bytes, files})
		}
		return map[string]any{"config": v.Config, "ready": v.Ready, "password": v.Password, "problem": v.Failure, "devices": devices, "tasks": tasks, "slots": v.Slots, "selected": v.Selected, "text": v.Text, "from": v.From, "notice": v.Notice, "noticeID": v.NoticeID}, nil
	case "location":
		return e.ReceivedLocation(q.ID)
	case "addresses":
		return transfer.Addresses(), nil
	case "suspend":
		e.Suspend(q.Text)
		return nil, e.Flush()
	case "apply":
		if q.Paths != nil {
			transfer.UpdateAddresses(q.Paths)
		}
		cfg := e.Screen("").Config
		if q.Port != "" {
			var p int
			for _, v := range q.Port {
				if v < '0' || v > '9' || p > 65535 {
					return nil, errors.New("请输入有效端口")
				}
				p = p*10 + int(v-'0')
			}
			cfg.Port = p
		}
		if q.Folder != "" {
			cfg.Folder = q.Folder
		}
		if q.Address != "" {
			cfg.Address = q.Address
		}
		if err := e.Apply(cfg, q.Secret); err != nil {
			return nil, err
		}
		return nil, e.Flush()
	case "code":
		if q.Paths != nil {
			transfer.UpdateAddresses(q.Paths)
		}
		pw := ""
		if q.Secret != nil {
			pw = *q.Secret
		}
		code, err := e.DeviceCode(q.IP, pw)
		if err != nil {
			return nil, err
		}
		b, err := code.PNG(800)
		return map[string]string{"image": base64.StdEncoding.EncodeToString(b)}, err
	case "scan":
		_, err := e.Scan(q.Text)
		if err != nil {
			return nil, err
		}
	case "connect", "reconnect":
		addr, err := transfer.Endpoint(q.IP, q.Port)
		if err != nil {
			return nil, err
		}
		password := ""
		if q.Secret != nil {
			password = *q.Secret
		}
		id, err := e.Connect(addr, password)
		if err != nil {
			return nil, err
		}
		if q.Op == "connect" {
			e.Select(id)
		}
	case "select":
		e.Select(q.ID)
	case "disconnect":
		e.Disconnect(q.ID)
	case "text":
		return nil, e.Text(q.ID, q.Text)
	case "send":
		if q.ID == "" || e.Screen("").Selected != q.ID {
			return nil, errors.New("目标已变化，请重新选择")
		}
		for _, p := range q.Paths {
			if !filepath.IsAbs(p) || strings.TrimSpace(p) == "" {
				return nil, errors.New("文件路径无效")
			}
		}
		return e.Send(q.ID, q.Paths)
	case "pause":
		e.Pause(q.ID)
	case "resume":
		return nil, e.Resume(q.ID)
	case "delete":
		e.Delete(q.ID)
	case "flush":
		return nil, e.Flush()
	case "prune":
		e.Prune()
		return nil, nil
	default:
		return nil, errors.New("未知操作")
	}
	return nil, e.Flush()
}

func main() {
	// Stop with the owning process, including when Android reclaims the activity.
	_ = unix.Prctl(unix.PR_SET_PDEATHSIG, uintptr(unix.SIGTERM), 0, 0, 0)
	r := bufio.NewReader(os.Stdin)
	for {
		b, err := r.ReadBytes('\n')
		if err == io.EOF {
			return
		}
		if err != nil {
			return
		}
		var m struct {
			command
			Seq int
			OK  bool
		}
		if err = json.Unmarshal(b, &m); err != nil {
			continue
		}
		if m.Op == "receipt" {
			lock.Lock()
			c := receipts[m.ID]
			lock.Unlock()
			if c != nil {
				select {
				case c <- m.OK:
				default:
				}
			}
			continue
		}
		handle := func() {
			v, err := run(m.command)
			out := map[string]any{"seq": m.Seq, "value": v}
			if err != nil {
				out["error"] = err.Error()
			}
			reply(out)
		}
		if m.Op == "start" {
			handle()
		} else {
			go handle()
		}
	}
}
