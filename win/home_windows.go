package main

import (
	"fmt"
	"image"
	"path/filepath"
	"strings"
	"time"

	"filetransfer/win/artwork"
	"filetransfer/win/transfer"
	"gioui.org/io/system"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
)

func size(v int64) string {
	if v < 1024 {
		return fmt.Sprintf("%d B", v)
	}
	x := float64(v)
	for _, unit := range []string{"KB", "MB", "GB", "TB", "PB", "EB"} {
		x /= 1024
		if x < 1024 {
			return fmt.Sprintf("%.1f %s", x, unit)
		}
	}
	return ""
}
func rate(n int64) string {
	if n == 0 {
		return "0 MB/s"
	}
	return size(n) + "/s"
}
func enabled(ok bool, s string) string {
	if ok {
		return s
	}
	return ""
}
func either(ok bool, a, b string) string {
	if ok {
		return a
	}
	return b
}
func accent(ok bool, a, b ink) ink {
	if ok {
		return a
	}
	return b
}
func (u *ui) header() {
	u.grad(-u.extra, 0, 1586+2*u.extra, u.height, 0, 0x071427, 0x071122)
	u.fill(-u.extra, 0, 1586+2*u.extra, 56, 0, 0x0b1423)
	u.line(-u.extra, 55, 1586+2*u.extra)
	u.picture("brand/mark", 28-u.extra, 16, 48, 23)
	u.bold(92-u.extra, 27, 172, 26, "FileTransfer", fg)
	u.fill(271-u.extra, 15, 1, 26, 0, border)
	color := accent(u.v.Ready, green, gold)
	u.dot(304-u.extra, 28, 6, color)
	u.txt(320-u.extra, 28, 230, 19, either(u.v.Ready, "本机就绪", "本机未就绪"), color)
	if !u.block {
		z := clip.Rect(image.Rect(-u.extra, 0, 1121+u.extra, 55)).Push(u.g.Ops)
		system.ActionInputOp(system.ActionMove).Add(u.g.Ops)
		z.Pop()
	}
	if u.hot(1124+u.extra, 4, 155, 48, enabled(u.v.Ready, "devices")) {
		u.fill(1124+u.extra, 4, 155, 48, 9, 0x152940)
	}
	u.ic("monitor-smartphone-"+either(u.page == "devices", "cyan", "white")+"-180", 1155+u.extra, 28, 25)
	u.bold(1181+u.extra, 27, 96, 20, "设备管理", accent(u.v.Ready, fg, muted))
	u.fill(1290+u.extra, 15, 1, 26, 0, border)
	u.fill(1380+u.extra, 15, 1, 26, 0, border)
	for i, s := range []string{"settings", "min", "max", "close"} {
		x := []int{1335, 1422, 1485, 1550}[i] + u.extra
		if u.hot(x-31, 1, 62, 53, s) {
			u.fill(x-31, 1, 62, 53, 0, accent(i == 3, 0xb53348, 0x233a54))
		}
		if u.maximized && i == 2 {
			u.box(x-5, 18, 15, 15, 2, 0x102038, fg)
			u.box(x-10, 23, 15, 15, 2, 0x102038, fg)
		} else {
			u.ic([]string{"settings-" + either(u.page == "settings", "cyan", "white") + "-180", "minus-white-180", "square-white-180", "x-white-180"}[i], x, 28, []int{25, 22, 20, 23}[i])
		}
	}
}
func (u *ui) title(s string) {
	if u.page != "detail" && u.page != "settings" {
		u.picture("effects/flow-wave", 282, 56, 1086, 94)
		for i := 0; i < 164; i += 2 {
			a := uint8(255 - i*255/164)
			u.shade(282+i, 56, 2, 94, 0x071327, a)
			u.shade(1366-i, 56, 2, 94, 0x071226, a)
		}
	}
	u.picture("icons/back", 40, 82, 36, 32)
	u.txt(95, 97, 310, 32, s, fg)
	u.hot(26, 67, 232, 64, "back")
}
func (u *ui) home() {
	d := u.selected()
	ok := d.Online
	var rates [2]int64
	var flowing [2]bool
	live := false
	done := false
	first := true
	var otherReceiving bool
	var otherRate int64
	for _, t := range u.v.Tasks {
		if t.Peer != d.ID {
			if !t.Sent && t.State == transfer.Active {
				otherReceiving = true
				otherRate += t.Rate
			}
			continue
		}
		if t.State == transfer.Active || t.State == transfer.Pending {
			live = true
			dir := 0
			if !t.Sent {
				dir = 1
			}
			rates[dir] += t.Rate
			// Speed samples can be zero on the first frame or between chunks.
			if t.State == transfer.Active {
				flowing[dir] = true
			}
		}
		if first && t.State == transfer.Complete && u.now.Sub(t.Finished) < 4*time.Second {
			done = true
		}
		first = false
	}
	u.picture("effects/flow-wave", -u.extra, 56, 1586+2*u.extra, 338)
	if !ok || !live {
		u.shade(-u.extra, 56, 1586+2*u.extra, 338, 0x071427, uint8(map[bool]int{true: 105, false: 190}[ok]))
	}
	if ok && live {
		for i, n := range rates {
			x := 628 + 329*i
			col := accent(i == 0, cyan, violet)
			u.ic([]string{"arrow-right-cyan-230", "arrow-left-violet-230"}[i], x-27, 94, 22)
			u.bold(x-8, 94, 87, 20, []string{"发送", "接收"}[i], col)
			value, unit, _ := strings.Cut(rate(n), " ")
			u.rt(x+41, 150, 208, 57, value, fg)
			u.txt(x+51, 162, 100, 21, unit, sub)
			if flowing[i] {
				lane := 228
				if flowing[0] && flowing[1] {
					lane += 14*i - 7
				}
				u.stream(356-u.extra, 1230+u.extra, lane, x, 205, i == 0)
			}
		}
		u.fill(793, 90, 1, 85, 0, border)
	} else {
		msg, tip, col := "已连接", "发送  0 MB/s    ·    接收  0 MB/s", green
		if d.ID == "" {
			msg, tip, col = "未选择设备", "选择在线设备后即可发送", fg
		} else if !ok {
			msg, tip, col = "设备离线", "重新连接或切换到其他在线设备", gold
		} else if done {
			msg = "传输完成"
		}
		if ok && len(u.v.Tasks) > 0 && u.v.Tasks[0].Peer == d.ID && !u.v.Tasks[0].Ended() {
			msg = "等待传输"
			col = fg
		}
		if otherReceiving {
			msg, tip, col = "正在接收", rate(otherRate)+" · "+either(d.ID == "", "尚未选择发送目标", "来自其他设备"), violet
			u.stream(356-u.extra, 1230+u.extra, 246, 793, 219, false)
		}
		u.ct(793, 133, 710, 38, msg, col)
		u.ct(793, 184, 740, 20, tip, sub)
	}
	u.halo(235-u.extra, 270, 300, "cyan")
	u.pic(artwork.Device(deviceModel()), 235-u.extra, 180, 242)
	u.ct(226-u.extra, 315, 424, 24, "本机 · Windows", fg)
	u.ct(217-u.extra, 351, 208, 19, u.address(), sub)
	u.ic("copy-secondary-180", 337-u.extra, 352, 19)
	u.hot(102-u.extra, 331, 256, 43, "address")
	if d.ID != "" {
		if ok {
			u.halo(1350+u.extra, 270, 236, "cyan")
			u.pic(artwork.Device(d.Model), 1350+u.extra, 175, 213)
		} else {
			u.halo(1350+u.extra, 270, 290, "muted")
			opacity := paint.PushOpacity(u.g.Ops, .55)
			u.pic(artwork.Device(d.Model), 1350+u.extra, 175, 218)
			opacity.Pop()
		}
	} else {
		u.ic("monitor-up-empty-device-115", 1350+u.extra, 181, 95)
		u.halo(1350+u.extra, 265, 216, "muted")
	}
	u.box(1206+u.extra, 290, 288, 49, 12, 0x12243a, 0x45607b)
	u.hot(1206+u.extra, 290, 288, 49, "picker")
	if d.ID != "" {
		u.dot(1231+u.extra, 315, 5, accent(ok, green, muted))
	}
	u.ct(1347+u.extra, 314, 212, 21, either(d.ID == "", "选择设备", d.Name), fg)
	u.ic("chevron-down-white-180", 1469+u.extra, 314, 22)
	u.ct(1350+u.extra, 363, 400, 18, either(d.ID == "", "在线设备优先", d.Addr), sub)
	u.btn(533, 285, 248, 59, "发送文件", "plus-"+either(ok, "ink", "disabled")+"-200", "primary", enabled(ok, "files"))
	u.btn(805, 285, 248, 59, "发送文件夹", "folder-"+either(ok, "white", "disabled")+"-200", "", enabled(ok, "folders"))
	if ok {
		u.ct(793, 368, 628, 18, "或将文件和文件夹拖入窗口", sub)
	} else if d.ID == "" {
		u.ct(793, 368, 480, 19, "管理设备", cyan)
		u.hot(633, 345, 320, 45, "devices")
	} else {
		u.ct(793, 368, 620, 19, "重新连接 "+d.Name, cyan)
		u.hot(543, 345, 500, 45, "reconnect:"+d.ID)
	}
	u.texts(d)
	u.queue()
}
func (u *ui) texts(d transfer.Device) {
	u.panel(24-u.extra, 396, 761+u.extra, 248)
	u.panel(801, 396, 761+u.extra, 248)
	u.ic("arrow-up-right-cyan-210", 59-u.extra, 425, 24)
	u.bold(80-u.extra, 424, 280, 22, "发送文本", fg)
	u.rt(762, 425, 390, 18, either(d.ID != "", "发往 "+d.Name, "未选择设备"), sub)
	u.ic("arrow-down-left-violet-210", 836, 425, 24)
	u.bold(857, 424, 300, 22, "接收文本", fg)
	u.rt(1539+u.extra, 425, 390, 18, either(u.v.From != "", "来自 "+u.v.From, "等待接收"), sub)
	before := u.draft.Len()
	u.edit(&u.draft, 44-u.extra, 451, 721+u.extra, 121, "输入要发送的文本", 0x2b5167, "")
	if before != u.draft.Len() && !u.sending {
		u.feedback = ""
	}
	u.edit(&u.incoming, 821, 451, 721+u.extra, 121, "最新收到的文本将显示在这里", 0x494668, "")
	send := d.Online && u.draft.Len() > 0 && !u.sending
	bad := strings.HasPrefix(u.feedback, "未确认")
	u.txt(44-u.extra, 606, 567, 18, either(u.feedback == "", "保留换行，发送全部内容", u.feedback), accent(bad, red, sub))
	u.btn(639, 584, 126, 45, either(bad, "重发", "发送"), "send-"+either(send, "ink", "disabled")+"-200", "primary", enabled(send, "text"))
	u.txt(821, 606, 500, 18, "仅显示最新一条文本", sub)
	u.btn(1416+u.extra, 584, 126, 45, "复制", "copy-"+either(u.v.Text != "", "white", "disabled")+"-200", "", enabled(u.v.Text != "", "copy"))
}
func (u *ui) queue() {
	u.panel(24-u.extra, 660, 1538+2*u.extra, u.height-678)
	u.bold(47-u.extra, 695, 126, 25, "传输队列", fg)
	u.txt(174-u.extra, 696, 330, 18, "最近 100 个任务", sub)
	u.txt(1190+u.extra, 695, 90, 18, "并发文件", sub)
	u.bold(1282+u.extra, 695, 88, 20, count(u.v.Slots)+" / 10", cyan)
	u.fill(1370+u.extra, 683, 1, 24, 0, border)
	u.ic("history-white-180", 1405+u.extra, 695, 21)
	u.txt(1426+u.extra, 695, 96, 20, "历史记录", fg)
	u.ic("chevron-right-white-180", 1527+u.extra, 695, 21)
	u.hot(1382+u.extra, 665, 169, 56, "history")
	n := min(100, len(u.v.Tasks))
	rows := (u.height - 737) / 82
	if n == 0 {
		u.ic("layers-empty-queue-145", 793, 807, 54)
		u.ct(793, 867, 520, 22, "暂无传输任务", sub)
		u.ct(793, 904, 520, 18, "发送或收到的文件会显示在这里", muted)
		return
	}
	save := u.scroll
	if u.dialog == "picker" {
		u.scroll = u.prevScroll
	}
	u.limit(n, rows)
	for i := 0; i < rows && i+u.scroll < n; i++ {
		u.row(&u.v.Tasks[i+u.scroll], 766+82*i, false)
	}
	u.bar(1549+u.extra, 731, u.height-768, n, rows)
	if u.dialog == "picker" {
		u.scroll = save
	}
}
func cover(t *transfer.Task) string { f := t.Items[0]; return artwork.Cover(f.Path, f.Dir) }
func state(t *transfer.Task) (string, ink) {
	switch t.State {
	case transfer.Active:
		return rate(t.Rate), accent(t.Sent, cyan, violet)
	case transfer.Interrupted, transfer.Paused:
		return t.State, gold
	case transfer.Failed:
		return t.State, red
	case transfer.Complete:
		return t.State, green
	case transfer.Pending:
		return t.State, ice
	}
	return t.State, sub
}
func (u *ui) row(t *transfer.Task, y int, hist bool) {
	h := 76
	if hist {
		h = 87
	}
	id := t.ID
	over := u.hot(45-u.extra, y-h/2, 1496+2*u.extra, h, "task:"+id)
	u.box(45-u.extra, y-h/2, 1496+2*u.extra, h, 12, accent(over, 0x20354e, 0x15263c), 0x2a415b)
	u.pic(cover(t), 92-u.extra, y, 52)
	title := t.Title
	if len([]rune(title))*21 > 278+u.extra {
		if over && u.mouse.X < 430 && u.now.Sub(u.lastHover) > 350*time.Millisecond {
			u.tooltip = title
		}
		title = shortName(title, 278+u.extra)
	}
	u.bold(141-u.extra, y-12, 278+u.extra, 20, title, fg)
	amount := size(t.Total)
	if t.State != transfer.Complete {
		amount = size(t.Bytes) + " / " + amount
	}
	u.txt(141-u.extra, y+16, 278+u.extra, 17, amount, sub)
	u.txt(430, y, 106, 18, t.Created.Format("15:04"), sub)
	if t.State == transfer.Active {
		u.pulse(575, y, accent(t.Sent, cyan, violet))
	}
	u.ic(either(t.Sent, "arrow-up-right-cyan-220", "arrow-down-left-violet-220"), 575, y, 26)
	u.txt(603, y, 212, 20, t.Name, fg)
	msg, c := state(t)
	switch t.State {
	case transfer.Complete:
		u.ic(either(t.Sent, "circle-check-success-180", "folder-success-180"), 861, y, 21)
		u.txt(882, y, 211, 18, either(t.Sent, either(t.Album, "对方系统相册", "对方接收目录"), filepath.Base(t.Folder)), sub)
	case transfer.Queued:
		u.txt(836, y, 267, 18, either(t.Reason != "", t.Reason, "等待空闲名额"), sub)
	default:
		u.progress(836, y, 191+u.extra, t.Percent(), accent(t.State == transfer.Active, c, 0x819bb5), t.State == transfer.Active)
		u.rt(1097+u.extra, y, 67, 18, percent(t), sub)
	}
	u.bold(1130+u.extra, y, 171, 19, msg, c)
	if elapsed := u.now.Sub(t.Finished).Seconds(); t.State == transfer.Complete && elapsed >= 0 && elapsed < .6 {
		u.finishEffect(861, y, elapsed)
	}

	switch t.State {
	case transfer.Active, transfer.Queued:
		if t.Sent {
			u.btn(1325+u.extra, y-19, 91, 38, "暂停", "pause-white-200", "", "pause:"+id)
		}
	case transfer.Paused:
		if t.Sent {
			u.btn(1325+u.extra, y-19, 91, 38, "继续", "play-white-200", "", "resume:"+id)
		}
	case transfer.Interrupted, transfer.Failed:
		u.btn(1325+u.extra, y-19, 91, 38, "恢复", "refresh-cw-cyan-200", "accent", "resume:"+id)
	case transfer.Complete:
		if !t.Sent {
			u.btn(1308+u.extra, y-19, 108, 38, "打开目录", "", "", "open:"+id)
		}
	}
	if t.Ended() {
		u.ic("trash2-secondary-180", 1458+u.extra, y, 22)
		u.hot(1434+u.extra, y-23, 48, 46, "delete:"+id)
	}
	u.ic("chevron-right-secondary-180", 1509+u.extra, y, 22)
}
func percent(t *transfer.Task) string { return fmt.Sprintf("%.0f%%", t.Percent()*100) }
func matches(s, q string) bool {
	return strings.Contains(strings.ToLower(s), strings.ToLower(strings.TrimSpace(q)))
}
func (u *ui) records() {
	u.title("历史记录")
	u.bold(47-u.extra, 185, 128, 24, "全部任务", fg)
	u.txt(178-u.extra, 186, 400, 18, "按添加日期排列", sub)
	u.edit(&u.history, 894+u.extra, 157, 411, 56, "搜索文件或设备", border, "search-secondary-180")
	u.btn(1324+u.extra, 157, 218, 56, "清空已结束记录", "trash2-"+either(u.ended() > 0, "error", "disabled")+"-200", "danger", enabled(u.ended() > 0, "clear"))
	list := []*transfer.Task{}
	counts := map[string]int{}
	for i := range u.v.Tasks {
		t := &u.v.Tasks[i]
		if matches(t.Name+" "+t.Title, u.history.Text()) {
			list = append(list, t)
			counts[t.Created.Format("2006-01-02")]++
		}
	}
	n := len(list)
	if n == 0 {
		search := u.history.Len() > 0
		u.ic(either(search, "search-muted-125", "history-muted-125"), 793, 461, 74)
		u.ct(793, 552, 520, 27, either(search, "未找到匹配的任务", "暂无历史记录"), fg)
		if search {
			u.btn(696, 660, 194, 52, "清除搜索", "", "", "reset")
		} else {
			u.ct(793, 607, 690, 20, "发送或接收的文件任务会按日期显示在这里", sub)
		}
	} else {
		y := 259
		last := ""
		u.limit(n, 1)
		for _, t := range list[u.scroll:] {
			day := t.Created.Format("2006-01-02")
			if last != day {
				last = day
				s := day
				if day == u.now.Format("2006-01-02") {
					s = "今天"
				} else if day == u.now.AddDate(0, 0, -1).Format("2006-01-02") {
					s = "昨天"
				}
				if y+116 > u.height-56 {
					break
				}
				u.bold(48-u.extra, y, 164, 24, s, fg)
				u.txt(213-u.extra, y, 234, 18, count(counts[day])+" 个任务", sub)
				y += 72
			}
			if y+44 > u.height-50 {
				break
			}
			u.row(t, y, true)
			y += 98
		}
		if n > 4 {
			u.bar(1551+u.extra, 255, u.height-333, n, 1)
		}
	}
	u.ic("info-secondary-180", 59-u.extra, u.height-33, 21)
	u.txt(81-u.extra, u.height-33, 1120, 18, "仅能删除已完成或失败的任务记录，已保存的文件不会被删除。", sub)
}
func (u *ui) ended() int {
	n := 0
	for _, t := range u.v.Tasks {
		if t.Ended() {
			n++
		}
	}
	return n
}

// Keep the suffix and extension readable when the middle is elided.
func shortName(name string, width int) string {
	r := []rune(name)
	used := 0
	a, b := 0, len(r)
	for a < b {
		next := r[a]
		right := a > len(r)-b
		if right {
			next = r[b-1]
		}
		used += 21
		if next < 128 && !strings.ContainsRune("MW@", next) {
			used -= 8
		}
		if used > width {
			break
		}
		if right {
			b--
		} else {
			a++
		}
	}
	if a >= b {
		return name
	}
	return string(r[:max(0, a-1)]) + "…" + string(r[b:])
}
