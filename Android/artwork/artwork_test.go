package artwork

import (
	"bytes"
	"image/png"
	"io/fs"
	"os"
	"testing"
)

func TestCatalog(t *testing.T) {
	used := map[string]bool{}
	for _, model := range []string{"Windows Laptop", "Windows Desktop", "MacBook Air", "iMac", "Mac mini", "Mac Studio", "Mac Pro", "Unknown", "iPhone 16", "iPad Pro", "Android Phone", "Android Tablet"} {
		used[Device(model)] = true
	}
	for _, dir := range []bool{false, true} {
		used[Cover("unknown", dir)] = true
	}
	for name := range folders {
		used[Cover(name, true)] = true
	}
	for ext := range extensions {
		used[Cover("example."+ext, false)] = true
	}
	for _, group := range []string{"device", "file", "folder"} {
		err := fs.WalkDir(os.DirFS("."), group, func(name string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}
			if !used[name] {
				t.Errorf("unreachable artwork: %s", name)
			}
			delete(used, name)
			b, e := os.ReadFile(name)
			if e != nil {
				return e
			}
			m, e := png.Decode(bytes.NewReader(b))
			if e != nil {
				return e
			}
			r := m.Bounds()
			if r.Dx() != r.Dy() {
				t.Errorf("not square: %s", name)
			}
			_, _, _, a := m.At(0, 0).RGBA()
			_, _, _, center := m.At(r.Dx()/2, r.Dy()/2).RGBA()
			if a != 0 || center == 0 {
				t.Errorf("bad alpha: %s", name)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if len(used) > 0 {
		t.Errorf("missing artwork: %v", used)
	}
}
func TestCover(t *testing.T) {
	for _, tc := range []struct {
		n    string
		dir  bool
		want string
	}{
		{"项目源码", true, "folder/code.png"}, {"设计素材", true, "folder/design.png"},
		{"C:\\Users\\Alex\\DOWNLOADS\\", true, "folder/downloads.png"},
		{"draft.pdf", true, "folder/generic.png"}, {"DCIM", false, "file/generic.png"},
		{"foo.bar123", false, "file/generic.png"}, {".gitignore", false, "file/text.png"},
		{"data/sample.bin", false, "file/generic.png"}, {"foo.TAR.Gz", false, "file/archive.png"},
		{".hidden/图.HEIC", false, "file/image.png"}, {".pdf", false, "file/generic.png"},
		{"notes.PDF", false, "file/pdf.png"}, {"demo.mov", false, "file/video.png"},
	} {
		if got := Cover(tc.n, tc.dir); got != tc.want {
			t.Errorf("%q: %s, want %s", tc.n, got, tc.want)
		}
	}
}
