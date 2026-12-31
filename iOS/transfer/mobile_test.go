package transfer

import (
	"errors"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
)

func TestAlbumTransaction(t *testing.T) {
	a, b := newEngine(t), newEngine(t)
	var count atomic.Int32
	var staged atomic.Value
	b.SetAlbumWriter(func(_ string, files []string) error {
		if len(files) != 2 {
			return errors.New("wrong batch")
		}
		staged.Store(files[0])
		if count.Add(1) == 1 {
			return errors.New("photo access revoked")
		}
		return nil
	})
	peer, err := a.Connect(addr(b), "")
	must(t, err)
	dir := filepath.Join(t.TempDir(), "旅行")
	must(t, os.Mkdir(dir, 0700))
	for _, p := range []string{"1.JPG", ".2.heic"} {
		must(t, os.WriteFile(filepath.Join(dir, p), []byte("mock photo"), 0600))
	}
	id, err := a.Send(peer, []string{dir})
	must(t, err)
	wait(t, func() bool { return status(a, id) == Failed && status(b, id) == Failed })
	_, err = os.Stat(staged.Load().(string))
	must(t, err)
	must(t, b.Resume(id))
	wait(t, func() bool { return status(a, id) == Complete })
	if !a.View().Tasks[0].Album || !b.View().Tasks[0].Album || count.Load() != 2 {
		t.Fatal("bad receipt")
	}
	if _, err = os.Stat(staged.Load().(string)); !os.IsNotExist(err) {
		t.Fatal("private copy retained")
	}
	b.Delete(id)
	must(t, os.WriteFile(filepath.Join(dir, ".note.txt"), []byte("mixed"), 0600))
	id, err = a.Send(peer, []string{dir})
	must(t, err)
	wait(t, func() bool { return status(a, id) == Complete })
	if b.View().Tasks[0].Album || count.Load() != 2 {
		t.Fatal("unexpected album")
	}
	for _, f := range []string{"1.JPG", ".2.heic", ".note.txt"} {
		_, err = os.Stat(filepath.Join(b.View().Config.Folder, "旅行", f))
		must(t, err)
	}
	if allPhotos([]Entry{{Dir: true, Path: "empty"}}) {
		t.Fatal("empty classified as album")
	}
}
