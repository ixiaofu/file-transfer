package main

import "gioui.org/widget"

// The QR version includes a password only after the user supplies it again.
func (u *ui) showDeviceCode() {
	secret := u.codePassword.Text()
	u.codePassword = widget.Editor{}
	u.codeBits = nil
	u.codeError = ""
	u.codeAddress = u.address()
	q, err := u.engine.DeviceCode(u.localAddr, secret)
	if err != nil {
		u.codeError = err.Error()
		return
	}
	u.codeBits = q.Bitmap()
}
func (u *ui) clearCode() {
	u.codePassword = widget.Editor{}
	u.codeBits = nil
	u.codeError = ""
	u.codeAddress = ""
}
func (u *ui) codePanel() {
	u.shade(-u.extra, 0, 1586+2*u.extra, u.height, 0x020817, 202)
	u.hot(-u.extra, 0, 1586+2*u.extra, u.height, "back")
	u.box(522, 176, 542, 640, 26, 0x11243b, border)
	u.hot(522, 176, 542, 640, "noop")
	u.ct(793, 238, 430, 30, "本机设备码", fg)
	u.btn(990, 202, 48, 44, "×", "", "", "back")
	if u.codeBits != nil && (u.codeAddress != u.address() || !u.v.Ready) {
		u.clearCode()
		u.codeError = "本机状态已更改，请重新打开"
	}
	if len(u.codeBits) > 0 {
		n := len(u.codeBits)
		size := 330 / n
		u.fill(624, 284, 338, 338, 15, 0xffffff)
		for y, row := range u.codeBits {
			for x, black := range row {
				if black {
					u.fill(793-size*n/2+x*size, 453-size*n/2+y*size, size, size, 0, 0x000000)
				}
			}
		}
		u.ct(793, 668, 480, 25, u.codeAddress, fg)
		u.ct(793, 724, 502, 20, either(u.v.Password, "含连接密码，仅向可信设备展示", "使用 FileTransfer 扫一扫连接"), accent(u.v.Password, gold, sub))
		return
	}
	if !u.v.Password || !u.v.Ready {
		u.ct(793, 447, 490, 23, u.codeError, gold)
		u.ct(793, 601, 472, 19, "请检查网络和本机监听端口", sub)
		u.btn(584, 663, 418, 56, "关闭", "", "primary", "back")
		return
	}
	u.ic("lock-keyhole-secondary-180", 793, 351, 66)
	u.ct(793, 447, 490, 24, "请输入已保存的本机密码", fg)
	u.codePassword.Mask = '•'
	u.edit(&u.codePassword, 584, 492, 418, 56, "本机密码", border, "lock-keyhole-secondary-180")
	u.ct(793, 575, 500, 18, u.codeError, red)
	u.ct(793, 611, 486, 19, "扫码者将获得密码，仅向可信设备展示", gold)
	u.btn(584, 663, 418, 56, "显示设备码", "", "primary", enabled(u.codePassword.Len() > 0, "reveal"))
}
