package transfer

import (
	"errors"
	"golang.org/x/sys/windows"
	"os"
)

func hidden(s string) (bool, error) {
	p, err := windows.UTF16PtrFromString(s)
	if err != nil {
		return false, err
	}
	a, err := windows.GetFileAttributes(p)
	return a&windows.FILE_ATTRIBUTE_HIDDEN != 0, err
}
func hide(s string) error {
	p, err := windows.UTF16PtrFromString(s)
	if err != nil {
		return err
	}
	a, err := windows.GetFileAttributes(p)
	if err != nil {
		return err
	}
	return windows.SetFileAttributes(p, a|windows.FILE_ATTRIBUTE_HIDDEN)
}
func publish(root *os.Root, base, src, dst string) error {
	err := root.Link(src, dst)
	if err == nil {
		return root.Remove(src)
	}
	if !errors.Is(err, windows.ERROR_INVALID_FUNCTION) && !errors.Is(err, windows.ERROR_NOT_SUPPORTED) {
		return err
	}
	// FAT/exFAT lack hard links. Reserve this exact filename exclusively
	// before replacing our own empty reservation with the verified file.
	file, err := root.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	info, err := file.Stat()
	file.Close()
	if err != nil {
		return err
	}
	if err = root.Rename(src, dst); err != nil {
		if st, x := root.Lstat(dst); x == nil && st.Size() == 0 && os.SameFile(st, info) {
			root.Remove(dst)
		}
	}
	return err
}

func reserveCheck(folder string, remaining int64) error {
	p, err := windows.UTF16PtrFromString(folder)
	if err != nil {
		return err
	}
	var free uint64
	if windows.GetDiskFreeSpaceEx(p, &free, nil, nil) == nil && remaining > 0 && uint64(remaining) > free {
		return errors.New("可用空间不足，清理后可继续传输")
	}
	return nil
}
