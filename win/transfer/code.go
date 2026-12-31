package transfer

import (
	"encoding/base64"
	"errors"
	qrcode "github.com/skip2/go-qrcode"
	"net"
	"strconv"
	"strings"
	"unicode/utf8"
)

var invalidCode = errors.New("无效设备码，请扫描 FileTransfer 设备码")

func localIPv4(s string) bool {
	ip := net.ParseIP(s)
	return ip != nil && ip.To4() != nil && ip.String() == s && (ip.IsPrivate() || ip.IsLinkLocalUnicast())
}
func makeCode(ip string, port int, password string) (string, error) {
	if !localIPv4(ip) || port < 1 || port > 65535 {
		return "", invalidCode
	}
	if len(password) > 512 || !utf8.ValidString(password) {
		return "", errors.New("设备码密码最多支持 512 字节，请手动添加")
	}
	value := "FileTransfer:1:" + ip + ":" + strconv.Itoa(port)
	if password != "" {
		value += ":" + base64.RawURLEncoding.EncodeToString([]byte(password))
	}
	return value, nil
}

// Only accept a canonical FileTransfer v1 code. Never pass a scanned URL to the OS.
func parseCode(s string) (string, string, error) {
	if len(s) > 768 {
		return "", "", invalidCode
	}
	parts := strings.Split(s, ":")
	if len(parts) != 4 && len(parts) != 5 {
		return "", "", invalidCode
	}
	var password []byte
	var err error
	if len(parts) == 5 {
		password, err = base64.RawURLEncoding.Strict().DecodeString(parts[4])
		if err != nil {
			return "", "", invalidCode
		}
	}
	port, err := strconv.Atoi(parts[3])
	if err != nil {
		return "", "", invalidCode
	}
	canonical, err := makeCode(parts[2], port, string(password))
	if err != nil || canonical != s {
		return "", "", invalidCode
	}
	return net.JoinHostPort(parts[2], parts[3]), string(password), nil
}

func (e *Engine) DeviceCode(ip, password string) (*qrcode.QRCode, error) {
	e.mu.Lock()
	cfg, expected, salt, ready := e.data.Config, e.data.Auth, e.data.Salt, e.server != nil
	e.mu.Unlock()
	if !ready {
		return nil, errors.New("本机尚未就绪")
	}
	found := false
	for _, v := range Addresses() {
		if v == ip && localIPv4(v) {
			found = true
			break
		}
	}
	if !found {
		return nil, errors.New("请检查局域网和本机地址")
	}
	if expected != derive(password, salt) {
		return nil, errors.New("本机密码不正确，请重新输入")
	}
	payload, err := makeCode(ip, cfg.Port, password)
	if err != nil {
		return nil, err
	}
	return qrcode.New(payload, qrcode.Medium)
}
