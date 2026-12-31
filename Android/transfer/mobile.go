package transfer

import (
	"os"
	"path/filepath"
	"strings"
)

// Install while the listener is suspended. One Photos transaction per task.
func (e *Engine) SetAlbumWriter(writer func(string, []string) error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.album = writer
}
func (e *Engine) albumFolder(id string) string {
	return filepath.Join(filepath.Dir(e.file), "Incoming", id)
}
func allPhotos(entries []Entry) bool {
	found := false
	for _, f := range entries {
		if f.Dir {
			continue
		}
		switch strings.ToLower(filepath.Ext(f.Path)) {
		case ".jpg", ".jpeg", ".jpe", ".jfif", ".png", ".apng", ".heic", ".heif", ".gif", ".bmp", ".tiff", ".tif", ".webp", ".avif", ".dng", ".raw", ".cr2", ".cr3", ".nef", ".arw", ".raf", ".rw2", ".orf", ".jxl":
			found = true
		default:
			return false
		}
	}
	return found
}
func (e *Engine) Flush() error { return e.save() }

// Purge only private staging folders whose tasks no longer need them.
func (e *Engine) Prune() {
	e.mu.Lock()
	var paths []string
	for _, t := range e.data.Tasks {
		if t.State != Complete {
			continue
		}
		if t.Album && !t.Sent && t.Folder == e.albumFolder(t.ID) {
			paths = append(paths, t.Folder)
		}
		if t.Sent && len(t.Items) > 0 {
			base := filepath.Join(filepath.Dir(e.file), "Outbox")
			rel, err := filepath.Rel(base, t.Items[0].Source)
			if err == nil && filepath.IsLocal(rel) {
				first, _, _ := strings.Cut(rel, "/")
				if len(first) == 36 {
					paths = append(paths, filepath.Join(base, first))
				}
			}
		}
	}
	e.mu.Unlock()
	for _, p := range paths {
		os.RemoveAll(p)
	}
}
