package transfer

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReceivedLocation(t *testing.T) {
	root := t.TempDir()
	folder := "旅行 #1 (2)"
	f := "笔记 100%.txt"
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(os.Mkdir(filepath.Join(root, folder), 0755))
	must(os.WriteFile(filepath.Join(root, f), []byte("content"), 0644))
	dir := Item{Entry: Entry{Dir: true, Path: "旅行 #1"}, Local: folder}
	file := Item{Entry: Entry{Path: "笔记.txt"}, Local: f}
	sub := Item{Local: filepath.Join(folder, ".hidden")}
	job := &Task{ID: "test", Folder: root, State: Complete}
	e := new(Engine)
	e.data.Tasks = []*Task{job}
	e.data.Config.Folder = t.TempDir()
	check := func(want, selection string, items ...Item) {
		t.Helper()
		job.Items = items
		got, err := e.ReceivedLocation("test")
		if (err != nil) != (want == "") || got.Directory != want || got.Selection != selection {
			t.Fatalf("got %+v, %v; want %q, %q", got, err, want, selection)
		}
	}
	check(root, filepath.Join(root, f), file)
	check(filepath.Join(root, folder), "", dir, sub)
	check(filepath.Join(root, folder), "", dir)
	check(root, "", dir, sub, file)
	check(root, "", Item{Local: "missing.txt"}, file)
	check("", "", Item{Local: "../other"})
	check("", "", Item{Local: folder})
	check("", "")
	job.Sent = true
	check("", "", file)
	job.Sent = false
	job.Album = true
	check("", "", file)
	job.Album = false
	job.State = Interrupted
	check("", "", file)
	job.State = Complete
	must(os.Remove(filepath.Join(root, f)))
	check("", "", file)
	must(os.Remove(filepath.Join(root, folder)))
	check("", "", dir, sub)
}
