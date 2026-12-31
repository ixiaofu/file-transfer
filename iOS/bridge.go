package main

/*
#include <stdlib.h>
extern int SaveAlbum(const char *);
*/
import "C"
import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"filetransfer/ios/artwork"
	"filetransfer/ios/transfer"
	"path/filepath"
	"strings"
	"sync"
	"unsafe"
)

var core *transfer.Engine
var initialize sync.Once
var initErr error

type command struct {
	Op, ID, IP, Port, Dir, Folder, Model, Text, Address string
	Secret                                              *string
	Paths                                               []string
}

func writeAlbum(id string, paths []string) error {
	b, _ := json.Marshal(map[string]any{"id": id, "paths": paths})
	arg := C.CString(string(b))
	defer C.free(unsafe.Pointer(arg))
	switch C.SaveAlbum(arg) {
	case 1:
		return nil
	case 2:
		return errors.New("请允许完全访问照片后恢复任务")
	case 3:
		return errors.New("图片格式不可用，请检查文件后重试")
	}
	return errors.New("无法保存到照片，请检查权限和空间后重试")
}
func run(q command) (any, error) {
	if q.Op == "start" {
		initialize.Do(func() {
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

//export FTRequest
func FTRequest(raw *C.char) *C.char {
	var q command
	err := json.Unmarshal([]byte(C.GoString(raw)), &q)
	var value any
	if err == nil {
		value, err = run(q)
	}
	if err != nil {
		value = map[string]string{"error": err.Error()}
	}
	b, _ := json.Marshal(value)
	return C.CString(string(b))
}
func main() {}
