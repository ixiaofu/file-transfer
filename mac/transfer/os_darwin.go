package transfer

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/unix"
)

func hidden(path string) (bool, error) {
	var st unix.Stat_t
	err := unix.Lstat(path, &st)
	return strings.HasPrefix(filepath.Base(path), ".") || st.Flags&unix.UF_HIDDEN != 0, err
}
func hide(path string) error {
	if strings.HasPrefix(filepath.Base(path), ".") {
		return nil
	}
	var st unix.Stat_t
	if err := unix.Lstat(path, &st); err != nil {
		return err
	}
	if st.Mode&unix.S_IFMT == unix.S_IFLNK {
		return errors.New("无法设置链接的隐藏属性")
	}
	return unix.Chflags(path, int(st.Flags|unix.UF_HIDDEN))
}

// Both paths are siblings. Use an open directory descriptor to keep the
// publication atomic and prevent clobbering a file created during transfer.
func publish(root *os.Root, base, src, dst string) error {
	if filepath.Dir(src) != filepath.Dir(dst) {
		return errors.New("临时文件与接收目录不一致")
	}
	dir, err := root.Open(filepath.Dir(src))
	if err != nil {
		return err
	}
	defer dir.Close()
	fd := int(dir.Fd())
	err = unix.RenameatxNp(fd, filepath.Base(src), fd, filepath.Base(dst), unix.RENAME_EXCL)
	if errors.Is(err, unix.ENOTSUP) || errors.Is(err, unix.EINVAL) {
		if err = root.Link(src, dst); err != nil {
			return err
		}
		return root.Remove(src)
	}
	return err
}
func reserveCheck(path string, remaining int64) error {
	var st unix.Statfs_t
	if unix.Statfs(path, &st) == nil && remaining > 0 && uint64(remaining) > st.Bavail*uint64(st.Bsize) {
		return errors.New("可用空间不足，清理后可继续传输")
	}
	return nil
}

func localFolder(path string) error {
	var fs unix.Statfs_t
	if unix.Statfs(path, &fs) == nil && fs.Flags&unix.MNT_LOCAL == 0 {
		return errors.New("请使用本机磁盘作为接收目录")
	}
	return nil
}
