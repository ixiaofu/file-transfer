package transfer

import (
	"strings"
	"testing"
)

func TestDeviceCode(t *testing.T) {
	for _, pw := range []string{"", " 密码:?#\n🙂 ", strings.Repeat("a", 512)} {
		s, err := makeCode("192.168.2.3", 65535, pw)
		if err != nil {
			t.Fatal(err)
		}
		a, p, e := parseCode(s)
		if e != nil || a != "192.168.2.3:65535" || p != pw {
			t.Fatal("round trip")
		}
	}
	for _, v := range []string{"", "https://example.com", "FileTransfer:2:192.168.1.1:9000", "FileTransfer:1:192.168.0.1:9000:", "FileTransfer:1:192.168.0.1:9000:@@", "FileTransfer:1:10.0.0.1:0", "FileTransfer:1:10.0.0.1:65536", "FileTransfer:1:10.0.0.1:09", "FileTransfer:1:127.0.0.1:9000", "FileTransfer:1:1.2.3.4:80", "FileTransfer:1:localhost:80", "FileTransfer:1:10.0.0.1:1:Zm9v:foo", strings.Repeat("x", 1000)} {
		if _, _, err := parseCode(v); err == nil {
			t.Fatal("accepted malformed code")
		}
	}
}
