package transfer

import (
	"errors"
	"golang.org/x/sys/unix"
	"os"
	"path/filepath"
	"strings"
)

func hidden(file string) (bool, error) { return strings.HasPrefix(filepath.Base(file), "."), nil }

// Dot-prefixed names carry the Android hidden attribute.
func hide(file string) error { return nil }
func publish(root *os.Root, base, src, dst string) error {
	if filepath.Dir(src) != filepath.Dir(dst) {
		return errors.New("目标目录不一致")
	}
	dir, err := root.Open(filepath.Dir(src))
	if err != nil {
		return err
	}
	defer dir.Close()
	fd := int(dir.Fd())
	e := unix.Renameat2(fd, filepath.Base(src), fd, filepath.Base(dst), unix.RENAME_NOREPLACE)
	if e == nil {
		return nil
	}
	if e == unix.EINVAL || e == unix.ENOSYS || e == unix.ENOTSUP || e == unix.EPERM {
		if _, err = root.Lstat(dst); !os.IsNotExist(err) {
			return os.ErrExist
		}
		return root.Rename(src, dst)
	}
	return e
}
func reserveCheck(path string, remaining int64) error {
	var st unix.Statfs_t
	if unix.Statfs(path, &st) == nil && remaining > 0 && uint64(remaining) > st.Bavail*uint64(st.Bsize) {
		return errors.New("可用空间不足，清理后可继续传输")
	}
	return nil
}
func localFolder(path string) error { return nil }
