package transfer

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestPairing(t *testing.T) {
	ip := ""
	for _, v := range Addresses() {
		if localIPv4(v) {
			ip = v
			break
		}
	}
	if ip == "" {
		t.Skip("LAN IP required")
	}
	a, b := newEngine(t), newEngine(t)
	a.Select("previous")
	password := "pairing pass:中文"
	must(t, b.Apply(b.View().Config, &password))
	if _, err := b.DeviceCode(ip, "wrong"); err == nil {
		t.Fatal("wrong local password")
	}
	code, err := b.DeviceCode(ip, password)
	must(t, err)
	if _, err := b.Scan(code.Content); err == nil {
		t.Fatal("self scan")
	}
	if _, err := a.Scan("https://example.org"); err == nil || len(a.View().Devices) != 0 {
		t.Fatal("invalid QR")
	}
	bad, _ := makeCode(ip, b.View().Config.Port, "bad")
	if _, err := a.Scan(bad); err == nil || a.View().Selected != "previous" {
		t.Fatal("failure selected target")
	}
	id, err := a.Scan(code.Content)
	must(t, err)
	for i := 0; i < 3; i++ {
		k, err := a.Scan(code.Content)
		must(t, err)
		if k != id {
			t.Fatal("duplicate")
		}
	}
	if len(a.View().Devices) != 1 || a.View().Selected != id || a.View().Online != 1 {
		t.Fatal("wrong selection")
	}
	must(t, a.Text(id, "扫码完成"))
	time.Sleep(20 * time.Millisecond)
	if b.View().Text != "扫码完成" {
		t.Fatal("message")
	}
	must(t, a.Flush())
	raw, _ := os.ReadFile(filepath.Clean(a.file))
	if strings.Contains(string(raw), password) || strings.Contains(string(raw), code.Content) {
		t.Fatal("saved credentials")
	}
}
