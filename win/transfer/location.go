package transfer

import (
	"errors"
	"os"
	"path/filepath"
)

// ReceivedLocation resolves the original destination, even when Screen
// only contains the first item. Selection is optional for file managers
// that can highlight a single received file.
type ReceivedLocation struct {
	Directory string
	Selection string
}

func (e *Engine) ReceivedLocation(id string) (ReceivedLocation, error) {
	e.mu.Lock()
	task := e.find(id)
	if task == nil || task.Sent || task.State != Complete || task.Album {
		e.mu.Unlock()
		return ReceivedLocation{}, errors.New("没有可查看的接收文件")
	}
	folder := task.Folder
	// Nested entries belong to their root folder; count top-level items only.
	type rootItem struct {
		name string
		dir  bool
	}
	var roots []rootItem
	for _, item := range task.Items {
		if filepath.IsLocal(item.Local) && item.Local != "." && filepath.Base(item.Local) == item.Local {
			roots = append(roots, rootItem{item.Local, item.Dir})
		}
	}
	e.mu.Unlock()

	if !filepath.IsAbs(folder) {
		return ReceivedLocation{}, errors.New("接收目录不可用")
	}
	for _, item := range roots {
		dest := filepath.Join(folder, item.name)
		st, err := os.Lstat(dest)
		if err != nil || st.Mode()&os.ModeSymlink != 0 || st.IsDir() != item.dir {
			continue
		}
		if len(roots) > 1 {
			return ReceivedLocation{Directory: folder}, nil
		}
		if item.dir {
			return ReceivedLocation{Directory: dest}, nil
		}
		if st.Mode().IsRegular() {
			return ReceivedLocation{Directory: folder, Selection: dest}, nil
		}
	}
	return ReceivedLocation{}, errors.New("文件已被移动、删除或无法访问")
}
