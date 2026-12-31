//go:build !windows

package transfer

import (
	"os"
	"path/filepath"
	"strings"
)

func hidden(s string) (bool, error) { return strings.HasPrefix(filepath.Base(s), "."), nil }
func hide(string) error             { return nil }
func publish(root *os.Root, base, src, dst string) error {
	if err := root.Link(src, dst); err != nil {
		return err
	}
	return root.Remove(src)
}
func reserveCheck(string, int64) error { return nil }
