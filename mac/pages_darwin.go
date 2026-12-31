package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"filetransfer/mac/artwork"
	"filetransfer/mac/transfer"
	"gioui.org/op/paint"
)

func (u *ui) filtered() []transfer.Device {
	var list []transfer.Device
	for _, d := range u.v.Devices {
		if matches(d.Name+" "+d.Addr, u.search.Text()) {
			list = append(list, d)
		}
	}
	return list
}
func (u *ui) devices() {
	u.title("设备管理")
	u.rt(1544, 98, 410, 22, fmt.Sprintf("已连接   %d / 1000", u.v.Online), accent(u.v.Online >= 1000, gold, sub))
	u.panel(34, 151, 844, u.height-187)
	u.panel(900, 151, 652, u.height-187)
	u.bold(68, 209, 290, 27, "我的设备", fg)
	u.edit(&u.search, 406, 181, 439, 56, "搜索设备名称或 IP", border, "search-secondary-180")
	list := u.filtered()
	if len(list) == 0 {
		u.pic(artwork.Device("generic"), 458, 468, 176)
		u.ct(455, 605, 650, 26, either(u.search.Len() > 0, "未找到匹配设备", "暂无连接记录"), fg)
		u.ct(455, 654, 650, 20, "输入对方的 IP 地址和端口即可连接", sub)
	} else {
		y := 274
		u.limit(len(list), 1)
		var online bool
		for i, d := range list[u.scroll:] {
			if i == 0 || online != d.Online {
				if y+170 > u.height-104 {
					break
				}
				u.txt(68, y, 138, 20, either(d.Online, "在线", "离线"), accent(d.Online, green, sub))
				y += 95
				online = d.Online
			}
			if y+70 > u.height-96 {
				break
			}
			sel := d.ID == u.v.Selected
			u.box(64, y-70, 782, 140, 16, accent(sel, 0x0c3344, 0x132339), accent(sel, cyan, 0x334c68))
			u.hot(64, y-70, 710, 140, "select:"+d.ID)
			if d.Online {
				u.halo(161, y+40, 115, "cyan")
			}
			u.pic(artwork.Device(d.Model), 161, y-6, 106)
			u.dot(266, y-18, 5, accent(d.Online, green, muted))
			u.bold(284, y-19, 272, 23, d.Name, fg)
			u.txt(260, y+24, 294, 18, d.Addr, sub)
			w := 154
			if !d.Online {
				w = 86
			}
			u.btn(569, y-23, w, 46, either(sel, "已选择", "选择"), enabled(sel && d.Online, "check-cyan-200"), enabled(sel, "accent"), "select:"+d.ID)
			if !d.Online {
				u.btn(666, y-23, 103, 46, "重连", "refresh-cw-white-200", "", "reconnect:"+d.ID)
			}
			u.ic(either(d.Online, "unplug-secondary-180", "trash2-secondary-180"), 806, y, 23)
			if u.hot(781, y-24, 51, 48, "device:"+d.ID) {
				u.rt(830, y+44, 182, 16, either(d.Online, "断开连接", "移出列表"), sub)
			}
			y += 157
		}
		u.bar(857, 288, u.height-404, len(list), 1)
		u.txt(70, u.height-84, 768, 18, "离线设备仍可选中，重新连接后才能发送。", sub)
	}
	u.ic("monitor-up-cyan-180", 949, 208, 30)
	u.bold(978, 209, 320, 27, "添加设备", fg)
	u.txt(936, 282, 280, 21, "IP 地址", fg)
	u.txt(1329, 282, 156, 21, "端口", fg)
	u.edit(&u.ip, 936, 310, 372, 56, "请输入对方 IP", accent(strings.Contains(u.problem, "IP"), red, border), "")
	u.edit(&u.port, 1329, 310, 187, 56, "9000", accent(strings.Contains(u.problem, "端口"), red, border), "")
	u.txt(936, 417, 96, 21, "连接密码", fg)
	u.txt(1032, 417, 136, 18, "选填", sub)
	u.pass.Mask = '•'
	if u.showPass {
		u.pass.Mask = 0
	}
	u.field(&u.pass, 936, 446, 580, 56, "对方未设置密码时留空", accent(strings.Contains(u.problem, "密码"), red, border), "lock-keyhole-secondary-180", 56)
	u.ic("eye-secondary-180", 1486, 474, 23)
	u.hot(1460, 446, 56, 56, "peek")
	issue := u.problem
	if u.v.Online >= 1000 {
		issue = "已达到 1000 个连接，请先关闭旧连接。"
	}
	u.txt(938, 535, 582, 18, either(issue != "", issue, "会记住设备地址，不保存连接密码。"), accent(issue != "", red, sub))
	on := u.ip.Len() != 0 && u.port.Len() != 0 && !u.linking && u.v.Online < 1000
	u.btn(936, 578, 580, 62, either(u.linking, "正在连接…", either(strings.Contains(u.problem, "密码"), "重新连接", "连接设备")), "link2-"+either(on, "ink", "disabled")+"-200", "primary", enabled(on, "link"))
	u.line(936, 694, 580)
	u.bold(936, 751, 330, 22, "本机地址", fg)
	u.ic("monitor-cyan-180", 954, 816, 29)
	u.txt(985, 816, 403, 24, u.address(), fg)
	u.btn(1395, 794, 121, 44, "复制", "copy-white-200", "", "address")
	u.btn(936, 871, 205, 54, "本机设备码", "", "", "devicecode")
	u.txt(1165, 898, 353, 18, "使用手机或平板扫码连接", sub)
}
func (u *ui) settings() {
	u.picture("effects/flow-wave", 0, 220, 1586, 514)
	u.title("本机设置")
	u.halo(300, 567, 438, either(u.v.Ready, "cyan", "warning"))
	u.pic(artwork.Device(deviceModel()), 300, 430, 366)
	u.ct(300, 652, 560, 31, "本机 · "+deviceModel(), fg)
	u.ct(300, 702, 560, 20, either(u.v.Ready, "本机就绪", "本机未就绪"), accent(u.v.Ready, green, gold))
	u.box(69, 751, 466, 79, 14, 0x11233a, 0x415c77)
	u.ic("network-secondary-180", 100, 790, 26)
	u.txt(132, 790, 241, 21, u.address(), fg)
	u.ic("chevron-down-white-180", 388, 790, 23)
	u.fill(423, 773, 1, 34, 0, border)
	u.ic("copy-secondary-180", 479, 790, 23)
	u.hot(69, 751, 354, 79, "network")
	u.hot(423, 751, 112, 79, "address")
	u.ct(300, 866, 510, 18, "切换显示地址", sub)
	u.panel(590, 95, 952, 860)
	u.bold(638, 151, 430, 28, "连接设置", fg)
	u.txt(638, 225, 260, 22, "监听端口", fg)
	u.edit(&u.localPort, 922, 197, 570, 56, "9000", accent(strings.Contains(u.problem, "端口"), red, border), "")
	u.txt(925, 278, 564, 18, either(strings.Contains(u.problem, "端口"), u.problem, "可用范围为 1–65535。"), accent(strings.Contains(u.problem, "端口"), red, sub))
	u.txt(638, 346, 270, 22, "本机密码（选填）", fg)
	u.localPass.Mask = '•'
	if u.showKey {
		u.localPass.Mask = 0
	}
	hint := "未设置"
	if u.v.Password {
		hint = "已设置，留空保持不变"
		if u.editingKey {
			hint = "保存后移除密码"
		}
	}
	u.field(&u.localPass, 922, 318, 570, 56, hint, border, "", 56)
	u.ic("eye-secondary-180", 1464, 346, 23)
	u.hot(1436, 318, 56, 56, "peekkey")
	u.txt(925, 400, 449, 17, either(u.v.Password && !u.editingKey, "留空保留原密码，修改后下次连接生效。", "未设置密码时，局域网设备无需密码即可连接。"), sub)
	if u.v.Password {
		u.rt(1490, 400, 110, 17, "移除密码", red)
		u.hot(1380, 378, 112, 44, "removeKey")
	}
	u.line(638, 445, 854)
	u.bold(638, 493, 453, 28, "文件接收", fg)
	u.rt(1490, 493, 240, 19, "管理访问权限", cyan)
	u.hot(1310, 465, 186, 56, "access")
	u.txt(638, 562, 175, 22, "保存位置", fg)
	u.box(823, 534, 527, 56, 12, 0x09172a, accent(strings.Contains(u.problem, "目录"), red, border))
	u.ic("folder-secondary-180", 850, 562, 23)
	u.txt(873, 562, 459, 20, either(u.folder == "", "下载", u.folder), fg)
	if u.hot(823, 534, 527, 56, "directory") && u.now.Sub(u.lastHover) > 500*time.Millisecond {
		u.tooltip = u.folder
	}
	u.btn(1369, 534, 123, 56, "选择…", "", "", "directory")
	u.txt(640, 619, 834, 19, either(strings.Contains(u.problem, "目录"), u.problem, "自动接收文件。更改目录只影响新任务，已有任务沿用原位置。"), accent(strings.Contains(u.problem, "目录"), red, sub))
	u.line(638, 667, 854)
	u.bold(638, 712, 440, 27, "菜单栏", fg)
	u.txt(639, 772, 745, 21, "关闭窗口后继续在菜单栏运行", fg)
	u.fill(1418, 752, 74, 40, 20, accent(u.tray, cyan, muted))
	if u.tray {
		u.dot(1472, 772, 16, fg)
	} else {
		u.dot(1438, 772, 16, fg)
	}
	u.hot(638, 744, 862, 56, "tray")
	u.line(638, 826, 854)
	if strings.Contains(u.problem, "端口") || strings.Contains(u.problem, "目录") {
		u.txt(638, 886, 457, 18, either(u.v.Ready, "设置未保存", "请修正后重新检查"), gold)
	} else {
		u.txt(638, 886, 457, 18, u.problem, red)
	}
	if u.v.Ready {
		u.btn(1114, 859, 158, 56, "取消", "", "", "home")
	}
	if !u.v.Ready {
		u.btn(1034, 859, 236, 56, "管理访问权限", "", "", "access")
	}
	u.btn(1290, 859, 202, 56, either(u.v.Ready, "保存设置", "重新检查"), "", "primary", either(u.v.Ready, "save", "retry"))
}
func (u *ui) detail() {
	t := u.find(u.task)
	if t == nil {
		u.goTo("home")
		return
	}
	var dev transfer.Device
	for _, d := range u.v.Devices {
		if d.ID == t.Peer {
			dev = d
		}
	}
	u.picture("effects/flow-wave", 0, 99, 1586, 328)
	u.shade(0, 99, 1586, 328, 0x071427, 90)
	u.title("任务详情")
	tone := accent(t.Sent, cyan, violet)
	u.dot(1380, 98, 6, tone)
	u.txt(1396, 98, 147, 19, either(t.Sent, "发送任务", "接收任务"), tone)
	s, c := state(t)
	col := map[ink]string{gold: "warning", cyan: "cyan", violet: "violet", red: "error", sub: "info", ice: "info", green: "success"}[c]
	u.halo(246, 353, 276, col)
	u.pic(cover(t), 246, 253, 216)
	u.ct(246, 403, 470, 25, t.Title, fg)
	u.halo(1335, 353, 278, either(dev.Online, "cyan", "muted"))
	opac := paint.PushOpacity(u.g.Ops, map[bool]float32{true: 1, false: .52}[dev.Online])
	u.pic(artwork.Device(dev.Model), 1335, 251, 228)
	opac.Pop()
	u.ct(1335, 403, 440, 25, t.Name, fg)
	u.ct(1335, 439, 452, 18, dev.Addr, sub)
	heading := t.State
	note := t.Reason
	if t.State == transfer.Active {
		heading = either(t.Sent, "正在发送", "正在接收")
		note = s
		u.stream(370, 1216, 272, 793, 255, t.Sent)
	}
	if t.State == transfer.Complete {
		note = either(t.Sent, "接收设备已确认保存", "已保存到接收目录")
		if t.Sent && t.Album {
			note = "对方已保存到系统相册"
		}
	}
	u.ct(793, 158, 680, 33, heading, c)
	u.ct(793, 215, 805, 21, note, fg)
	id := t.ID
	switch t.State {
	case transfer.Interrupted:
		if !dev.Online {
			u.dot(793, 287, 34, 0x192334)
			u.ic("unlink-warning-180", 793, 287, 39)
			u.btn(555, 336, 225, 56, "重新连接", "link2-ink-200", "primary", either(dev.Addr != "", "reconnect:"+t.Peer, "devices"))
		} else if !t.Sent {
			u.btn(555, 336, 225, 56, "打开接收文件夹", "folder-open-white-200", "", "open:"+id)
		}
		u.btn(798, 336, 225, 56, "恢复", "refresh-cw-white-200", "", "resume:"+id)
	case transfer.Failed:
		u.btn(539, 336, 244, 56, "恢复任务", "refresh-cw-ink-200", "primary", "resume:"+id)
		u.btn(805, 336, 244, 56, "删除记录", "trash2-error-200", "danger", "delete:"+id)
	case transfer.Complete:
		if !t.Sent {
			u.btn(650, 336, 286, 56, "在 Finder 中显示", "folder-open-ink-200", "primary", "open:"+id)
		} else {
			u.btn(671, 336, 244, 56, "查看历史记录", "history-white-200", "", "history")
		}
	case transfer.Pending:
		u.ct(793, 365, 600, 21, "等待保存回执", ice)
	default:
		if t.Sent {
			paused := t.State == transfer.Paused
			u.btn(655, 336, 276, 56, either(paused, "继续发送", "暂停发送"), either(paused, "play-white-200", "pause-white-200"), "", either(paused, "resume:", "pause:")+id)
		} else {
			u.ct(793, 365, 668, 21, either(t.State == transfer.Paused, "等待发送方继续", "自动接收到本机目录"), violet)
		}
	}
	u.panel(34, 474, 1518, u.height-510)
	multi := len(t.Items) > 1 || t.Items[0].Dir
	u.bold(70, 526, 186, 26, either(multi, "文件夹进度", "文件进度"), fg)
	u.txt(260, 527, 349, 22, size(t.Bytes)+" / "+size(t.Total), sub)
	u.progress(618, 527, 770, t.Percent(), c, t.State == transfer.Active)
	if elapsed := u.now.Sub(t.Finished).Seconds(); t.State == transfer.Complete && elapsed >= 0 && elapsed < .6 {
		u.finishEffect(1384, 527, elapsed)
	}
	u.rt(1511, 525, 115, 26, percent(t), fg)
	u.line(70, 576, 1442)
	dest := either(t.Sent, "对方接收目录", t.Folder)
	if t.Sent && t.Album {
		dest = "对方系统相册"
	}
	if !multi {
		f := t.Items[0]
		if !t.Sent && f.Local != "" {
			dest = filepath.Join(dest, f.Local)
		}
		meta := [][2]string{{"任务方向", either(t.Sent, "发送至 ", "接收自 ") + t.Name}, {"添加时间", t.Created.Format("2006-01-02 15:04:05")}, {"保存位置", dest}, {"任务状态", either(t.Reason != "", t.Reason, t.State)}}
		for i, row := range meta {
			y := 625 + i*79
			u.txt(74, y, 209, 20, row[0], sub)
			u.txt(302, y, 1188, 21, row[1], fg)
			if i < 3 {
				u.line(70, y+39, 1442)
			}
		}
	} else {
		rows := (u.height - 674) / 76
		u.limit(len(t.Items), rows)
		done := 0
		for i, f := range t.Items {
			if f.Done {
				done++
			}
			if i < u.scroll || i >= u.scroll+rows {
				continue
			}
			y := 623 + (i-u.scroll)*76
			u.pic(artwork.Cover(f.Path, f.Dir), 98, y, 47)
			label := f.Path
			if !t.Sent && f.Local != "" && filepath.ToSlash(f.Local) != f.Path {
				label += "  →  " + filepath.ToSlash(f.Local)
			}
			u.txt(143, y, 523, 19, label, fg)
			if !f.Dir {
				u.txt(680, y, 274, 18, size(f.Offset)+" / "+size(f.Size), sub)
			}
			if f.Size > 0 {
				p := float32(f.Offset) / float32(f.Size)
				u.progress(968, y, 209, p, tone, t.State == transfer.Active && !f.Done && f.Offset > 0)
				u.rt(1242, y, 63, 18, fmt.Sprintf("%.0f%%", p*100), sub)
			}
			st := t.State
			kc := c
			if f.Done {
				st = "传输完成"
				kc = green
				if f.Dir {
					st = "已创建"
				}
			} else if t.State == transfer.Interrupted {
				st = either(f.Offset > 0, "等待续传", "排队中")
				kc = accent(f.Offset > 0, gold, sub)
			} else if t.State == transfer.Active && f.Offset == 0 {
				st = "排队中"
				kc = sub
			}
			u.rt(1513, y, 238, 19, st, kc)
			if i-u.scroll < rows-1 {
				u.line(70, y+38, 1442)
			}
		}
		u.bar(1532, 593, u.height-693, len(t.Items), rows)
		u.txt(72, u.height-67, 550, 18, fmt.Sprintf("共 %d 项  ·  已完成 %d 项", len(t.Items), done), sub)
		u.rt(1513, u.height-67, 810, 18, dest, sub)
	}
}
func (u *ui) overlay() {
	if u.dialog == "devicecode" {
		u.codePanel()
		return
	}
	if u.dialog == "picker" {
		u.hot(-u.extra, 0, 1586+2*u.extra, u.height, "back")
		u.box(978+u.extra, 345, 573, 582, 19, 0x101f35, 0x546d87)
		u.hot(978+u.extra, 345, 573, 582, "noop")
		u.edit(&u.search, 1000+u.extra, 369, 530, 56, "搜索设备名称或 IP", border, "search-secondary-180")
		list := u.filtered()
		u.limit(len(list), 1)
		y := 456
		var online bool
		for i, d := range list[u.scroll:] {
			if i == 0 || d.Online != online {
				if y > 721 {
					break
				}
				u.txt(1007+u.extra, y, 309, 18, either(d.Online, "在线", "离线"), accent(d.Online, green, sub))
				online = d.Online
				y += 62
			}
			if y > 798 {
				break
			}
			sel := d.ID == u.v.Selected
			if u.hot(999+u.extra, y-43, 531, 86, "select:"+d.ID) || sel {
				u.box(999+u.extra, y-43, 531, 86, 12, 0x113642, 0x236876)
			}
			u.pic(artwork.Device(d.Model), 1051+u.extra, y, 67)
			u.bold(1110+u.extra, y-15, 351, 21, d.Name, fg)
			u.txt(1110+u.extra, y+15, 351, 18, d.Addr, sub)
			if sel {
				u.ic("check-cyan-180", 1491+u.extra, y, 26)
			}
			y += 93
		}
		if len(list) == 0 {
			u.ct(1264+u.extra, 593, 490, 21, "未找到设备，请添加连接", sub)
		}
		u.line(1005+u.extra, 840, 522)
		u.ic("monitor-smartphone-cyan-180", 1030+u.extra, 884, 23)
		u.txt(1058+u.extra, 884, 359, 21, "设备管理", cyan)
		u.ic("chevron-right-white-180", 1502+u.extra, 884, 21)
		u.hot(998+u.extra, 845, 531, 75, "devices")
		return
	}
	if u.dialog == "network" {
		n := len(u.addresses)
		u.limit(n, 7)
		start := 734 - min(n, 7)*70
		u.hot(-u.extra, 0, 1586+2*u.extra, u.height, "back")
		u.box(69, start, 466, 734-start, 17, 0x16283f, 0x59758f)
		for i, s := range u.addresses[u.scroll:] {
			if i >= 7 {
				break
			}
			y := start + i*70
			u.txt(99, y+35, 311, 21, s, fg)
			if s == u.localAddr {
				u.ic("check-cyan-180", 492, y+35, 24)
			}
			u.hot(69, y, 466, 70, "ip:"+s)
		}
		return
	}
	u.shade(-u.extra, 0, 1586+2*u.extra, u.height, 0x020817, 202)
	if u.dialog == "access" {
		u.permissions()
		return
	}
	if u.dialog == "exit" {
		y := (u.height - 520) / 2
		u.panel(453, y, 680, 520)
		u.dot(793, y+78, 40, 0x19263b)
		u.ic("power-error-180", 793, y+78, 39)
		u.ct(793, y+166, 586, 30, "退出 FileTransfer？", fg)
		u.ct(793, y+227, 592, 21, fmt.Sprintf("%d 个未结束任务将保留进度。", len(u.v.Tasks)-u.ended()), fg)
		u.ct(793, y+268, 600, 18, "下次连接原设备后继续，手动暂停的任务保持暂停。", sub)
		u.btn(501, y+321, 584, 62, "保存并退出", "", "danger", "quit")
		u.btn(501, y+397, 584, 62, "取消", "", "", "back")
		return
	}
	y := (u.height - 392) / 2
	u.panel(431, y, 724, 392)
	title, line, note, act, cmd, ico := "恢复失败", "请先连接原设备。", "原进度已保留，切换主页设备不会更改此任务的对端。", "设备管理", "devices", "unlink-warning-180"
	switch u.dialog {
	case "clear":
		title = "清空已结束的记录？"
		line = fmt.Sprintf("将移除 %d 条已结束记录，保留 %d 条进行中任务。", u.ended(), len(u.v.Tasks)-u.ended())
		note = "本机文件和对端记录不受影响。"
		act = "清空记录"
		cmd = "erase"
		ico = "trash2-error-180"
	default:
		if t := u.find(u.task); t != nil {
			line = "请先连接原设备 " + t.Name
		}
	}
	u.ic(ico, 493, y+65, 36)
	u.bold(530, y+64, 570, 29, title, fg)
	u.txt(481, y+144, 630, 22, line, fg)
	u.txt(481, y+194, 630, 20, note, sub)
	u.btn(678, y+291, 189, 56, either(u.dialog == "offline" && u.page == "detail", "返回详情", "取消"), "", "", "back")
	u.btn(884, y+291, 223, 56, act, "", either(cmd == "devices", "primary", "danger"), cmd)
}
func (u *ui) drop() {
	u.shade(-u.extra, 0, 1586+2*u.extra, u.height, 0x020817, 210)
	u.fillAlpha(26-u.extra, 26, 1534+2*u.extra, u.height-52, 32, 0x0b5966, 40)
	for x := 51 - u.extra; x < 1535+u.extra; x += 27 {
		u.fill(x, 26, 16, 3, 1, cyan)
		u.fill(x, u.height-29, 16, 3, 1, cyan)
	}
	for y := 51; y < u.height-52; y += 27 {
		u.fill(26-u.extra, y, 3, 16, 1, cyan)
		u.fill(1557+u.extra, y, 3, 16, 1, cyan)
	}
	u.picture("effects/flow-wave", 29, 197, 1528, 450)
	u.halo(793, 486, 382, "cyan")
	switch len(u.dragCovers) {
	case 0:
		u.pic("folder/generic.png", 793, 394, 207)
	case 1:
		u.pic(u.dragCovers[0], 793, 394, 207)
	default:
		u.pic(u.dragCovers[0], 713, 394, 207)
		u.pic(u.dragCovers[1], 875, 405, 162)
	}
	u.ct(793, 579, 962, 48, "松手即可发送", fg)
	d := u.selected()
	u.ct(793, 653, 1200, 25, "发送至 "+d.Name+"    ·    "+d.Addr, cyan)
	u.ct(793, 718, 1120, 21, either(u.dragCount > 0, count(u.dragCount)+" 个项目", "所有项目")+"将作为一个任务发送，移出窗口即可取消。", sub)
}

func (u *ui) permissions() {
	y := (u.height - 548) / 2
	u.panel(384, y, 818, 548)
	u.ic("lock-keyhole-cyan-180", 445, y+65, 35)
	u.bold(488, y+65, 623, 28, "FileTransfer 访问权限", fg)
	u.txt(432, y+129, 716, 20, "需要以下权限才能连接设备并保存收到的文件。", sub)
	u.line(432, y+170, 722)
	for i, ok := range []bool{u.folderOK, u.networkOK} {
		cy := y + 235 + i*125
		icon := either(i == 0, "folder-", "network-") + either(ok, "success", "warning") + "-180"
		u.ic(icon, 450, cy, 31)
		u.bold(493, cy-17, 385, 23, either(i == 0, either(u.folder == "~/Downloads", "下载文件夹", "接收文件夹"), "本地网络"), fg)
		u.txt(493, cy+19, 395, 18, either(i == 0, "读取和写入接收的文件", "连接同一局域网内的设备"), sub)
		if ok {
			u.ic("circle-check-success-180", 1030, cy, 23)
			u.txt(1050, cy, 102, 20, "已允许", green)
		} else {
			u.btn(926, cy-28, 224, 56, either(i == 0, "选择文件夹…", "打开系统设置…"), "", "", either(i == 0, "directory", "privacy"))
		}
		u.line(432, cy+59, 722)
	}
	u.txt(432, y+477, 338, 18, "更改权限后请重新检查。", sub)
	u.btn(778, y+449, 158, 56, "返回设置", "", "", "back")
	u.btn(951, y+449, 199, 56, "重新检查", "", "primary", "recheck")
}
