package main

import (
	"bytes"
	"embed"
	"fmt"
	"image"
	"image/color"
	"image/png"

	"math"
	"os"

	"strings"
	"time"

	"filetransfer/mac/artwork"
	"gioui.org/f32"
	"gioui.org/font"
	"gioui.org/font/opentype"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

//go:embed design/concepts/slices/icons design/concepts/slices/effects design/concepts/slices/brand/mark*.png
var images embed.FS

type ink uint32

const (
	fg     ink = 0xf4f8ff
	sub    ink = 0xa7bcd5
	muted  ink = 0x829ab6
	border ink = 0x314967
	cyan   ink = 0x48ebe8
	violet ink = 0xc2a2ff
	green  ink = 0x59e6ad
	red    ink = 0xff918f
	gold   ink = 0xffd889
	ice    ink = 0x94c9ff
)

func (c ink) rgb() color.NRGBA { return color.NRGBA{uint8(c >> 16), uint8(c >> 8), uint8(c), 255} }

const macTypeface font.Typeface = "PingFang SC"

func theme() *material.Theme {
	t := material.NewTheme()
	t.Face = macTypeface
	// Ask CoreText for the installed family, including downloaded system fonts.
	// The UI and Watch variants in the same collection have different metrics.
	for _, path := range []string{fontPath("PingFangSC-Regular"), "/System/Library/Fonts/PingFang.ttc"} {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		collection, err := opentype.ParseCollection(data)
		if err != nil {
			continue
		}
		var faces []font.FontFace
		for _, face := range collection {
			if face.Font.Typeface == macTypeface {
				faces = append(faces, face)
			}
		}
		if len(faces) > 0 {
			t.Shaper = text.NewShaper(text.WithCollection(faces))
			break
		}
	}
	return t
}

type hit struct {
	rect   image.Rectangle
	cmd    string
	editor *widget.Editor
}
type canvas struct {
	transferMotion         bool
	g                      layout.Context
	th                     *material.Theme
	cache                  map[string]paint.ImageOp
	now                    time.Time
	mouse                  image.Point
	down, hover            string
	lastHover              time.Time
	hits                   []hit
	scroll                 int
	track                  image.Rectangle
	maxScroll, thumb, grab int
	height, extra          int
	reduced                bool
	tooltip                string
	block                  bool
}

func (c *canvas) fill(x, y, w, h, r int, col ink) {
	if w < 1 || h < 1 {
		return
	}
	paint.FillShape(c.g.Ops, col.rgb(), clip.UniformRRect(image.Rect(x, y, x+w, y+h), min(r, w/2, h/2)).Op(c.g.Ops))
}
func (c *canvas) shade(x, y, w, h int, col ink, a uint8) {
	v := col.rgb()
	v.A = a
	paint.FillShape(c.g.Ops, v, clip.Rect(image.Rect(x, y, x+w, y+h)).Op())
}
func (c *canvas) box(x, y, w, h, r int, col, edge ink) {
	if edge != 0 {
		c.fill(x, y, w, h, r, edge)
		x++
		y++
		w -= 2
		h -= 2
		r--
	}
	c.fill(x, y, w, h, r, col)
}
func (c *canvas) grad(x, y, w, h, r int, a, b ink) {
	z := clip.UniformRRect(image.Rect(x, y, x+w, y+h), r).Push(c.g.Ops)
	defer z.Pop()
	paint.LinearGradientOp{Stop1: f32.Pt(float32(x), float32(y)), Stop2: f32.Pt(float32(x), float32(y+h)), Color1: a.rgb(), Color2: b.rgb()}.Add(c.g.Ops)
	paint.PaintOp{}.Add(c.g.Ops)
}
func (c *canvas) panel(x, y, w, h int) {
	c.fill(x, y, w, h, 22, border)
	c.grad(x+1, y+1, w-2, h-2, 21, 0x182b44, 0x0f1d32)
}
func (c *canvas) line(x, y, w int)         { c.fill(x, y, w, 1, 0, border) }
func (c *canvas) dot(x, y, r int, col ink) { c.fill(x-r, y-r, r*2, r*2, r, col) }
func (c *canvas) picture(k string, x, y, w, h int) {
	if w < 1 || h < 1 {
		return
	}
	if c.cache == nil {
		c.cache = map[string]paint.ImageOp{}
	}
	p, ok := c.cache[k]
	if !ok {
		var b []byte
		if strings.HasSuffix(k, ".png") {
			b, _ = artwork.Read(k)
		} else {
			b, _ = images.ReadFile("design/concepts/slices/" + k + ".png")
		}
		img, err := png.Decode(bytes.NewReader(b))
		if err != nil {
			return
		}
		if strings.HasPrefix(k, "icons/") || k == "brand/mark" {
			// These compact monochrome/gradient icons are also shipped for high DPI.
			if src, err := images.ReadFile("design/concepts/slices/" + k + "@2x.png"); err == nil {
				if hi, err := png.Decode(bytes.NewReader(src)); err == nil {
					img = hi
				}
			}
		}
		p = paint.NewImageOp(img)
		c.cache[k] = p
	}
	tr := op.Affine(f32.Affine2D{}.Scale(f32.Point{}, f32.Pt(float32(w)/float32(p.Size().X), float32(h)/float32(p.Size().Y))).Offset(f32.Pt(float32(x), float32(y)))).Push(c.g.Ops)
	p.Add(c.g.Ops)
	paint.PaintOp{}.Add(c.g.Ops)
	tr.Pop()
}
func (c *canvas) pic(k string, x, y, d int) { c.picture(k, x-d/2, y-d/2, d, d) }
func (c *canvas) ic(k string, x, y, d int) {
	if k != "" {
		c.pic("icons/"+k, x, y, d)
	}
}
func (c *canvas) halo(x, y, w int, tone string) {
	k := fmt.Sprintf("effects/halo-%s-%d", tone, w)
	a := float32(.79 + .2*math.Sin(float64(c.now.UnixMilli())*.002094))
	if c.reduced {
		a = 1
	}
	p := paint.PushOpacity(c.g.Ops, a)
	b := int(math.Ceil(float64(w) * .77))
	h := int(math.Ceil(float64(w) * .13))
	c.picture(k, x-b, y-h, 2*b, 2*h)
	p.Pop()
}

// Position each line on a common visual centre, independent of the font's
// extra ascent and descent. Width is measured after shaping, including ellipses.
func (c *canvas) lineText(w, size int, s string, col ink, bold bool) (op.CallOp, layout.Dimensions) {
	g := c.g
	g.Constraints = layout.Constraints{Max: image.Pt(w, 2*size)}
	l := material.Label(c.th, unit.Sp(size), strings.NewReplacer("\r", " ", "\n", " ").Replace(s))
	l.MaxLines = 1
	l.Color = col.rgb()
	if bold {
		l.Font.Weight = font.SemiBold
	}
	rec := op.Record(g.Ops)
	d := l.Layout(g)
	return rec.Stop(), d
}
func (c *canvas) placeLine(call op.CallOp, d layout.Dimensions, x, y, size int) {
	baseline := d.Size.Y - d.Baseline
	offset := op.Offset(image.Pt(x, y+(size*36+50)/100-baseline)).Push(c.g.Ops)
	call.Add(c.g.Ops)
	offset.Pop()
}
func (c *canvas) label(x, y, w, size int, s string, col ink, align text.Alignment, bold bool) {
	if s == "" || w < 1 {
		return
	}
	call, d := c.lineText(w, size, s, col, bold)
	switch align {
	case text.Middle:
		x += (w - d.Size.X) / 2
	case text.End:
		x += w - d.Size.X
	}
	c.placeLine(call, d, x, y, size)
}
func (c *canvas) txt(x, y, w, z int, s string, k ink)  { c.label(x, y, w, z, s, k, text.Start, false) }
func (c *canvas) bold(x, y, w, z int, s string, k ink) { c.label(x, y, w, z, s, k, text.Start, true) }
func (c *canvas) ct(x, y, w, z int, s string, k ink) {
	c.label(x-w/2, y, w, z, s, k, text.Middle, z >= 23)
}
func (c *canvas) rt(x, y, w, z int, s string, k ink) { c.label(x-w, y, w, z, s, k, text.End, false) }
func (c *canvas) hot(x, y, w, h int, cmd string) bool {
	if c.block || cmd == "" {
		return false
	}
	r := image.Rect(x, y, x+w, y+h)
	c.hits = append(c.hits, hit{rect: r, cmd: cmd})
	if c.mouse.In(r) {
		z := clip.Rect(r).Push(c.g.Ops)
		pointer.CursorPointer.Add(c.g.Ops)
		z.Pop()
		return true
	}
	return false
}
func (c *canvas) target() hit {
	for i := len(c.hits) - 1; i >= 0; i-- {
		if c.mouse.In(c.hits[i].rect) {
			return c.hits[i]
		}
	}
	return hit{}
}
func (c *canvas) at() string { return c.target().cmd }

func (c *canvas) dragScroll() {
	span := c.track.Dy() - c.thumb
	if span > 0 && c.maxScroll > 0 {
		y := max(0, min(span, c.mouse.Y-c.track.Min.Y-c.grab))
		c.scroll = (y*c.maxScroll + span/2) / span
	}
}
func (c *canvas) pointer() string {
	var action string
	for {
		ev, ok := c.g.Event(pointer.Filter{Target: c, Kinds: pointer.Move | pointer.Drag | pointer.Press | pointer.Release | pointer.Cancel | pointer.Scroll | pointer.Leave, ScrollY: pointer.ScrollRange{Min: -10000, Max: 10000}})
		if !ok {
			break
		}
		e := ev.(pointer.Event)
		c.mouse = e.Position.Round()
		switch e.Kind {
		case pointer.Press:
			if e.Buttons.Contain(pointer.ButtonPrimary) {
				target := c.target()
				c.down = target.cmd
				if target.editor != nil {
					c.g.Execute(key.FocusCmd{Tag: target.editor})
				} else if c.down == "scrollbar" {
					c.grab = c.mouse.Y - c.track.Min.Y - c.scroll*(c.track.Dy()-c.thumb)/max(1, c.maxScroll)
					if c.grab < 0 || c.grab >= c.thumb {
						c.grab = c.thumb / 2
						c.dragScroll()
					}
				}
			}
		case pointer.Drag:
			if c.down == "scrollbar" {
				c.dragScroll()
			}
		case pointer.Release:
			if c.down != "scrollbar" && c.down == c.at() {
				action = c.down
			}
			c.down = ""
		case pointer.Cancel:
			c.down = ""
		case pointer.Leave:
			c.mouse = image.Pt(-1, -1)
		case pointer.Scroll:
			if c.target().editor != nil {
				continue
			}
			if e.Scroll.Y > 0 {
				c.scroll++
			} else if e.Scroll.Y < 0 {
				c.scroll--
			}
		}
	}
	if h := c.at(); h != c.hover {
		c.hover = h
		c.lastHover = c.now
	}
	c.hits = c.hits[:0]
	return action
}
func (c *canvas) capture() {
	// Gio transforms pointer events using the enclosing clip's coordinate
	// space. Include the full centred canvas, including both wide margins.
	pass := pointer.PassOp{}.Push(c.g.Ops)
	area := clip.Rect(image.Rect(-c.extra-1, 0, 1587+c.extra, c.height+1)).Push(c.g.Ops)
	event.Op(c.g.Ops, c)
	area.Pop()
	pass.Pop()
}
func (c *canvas) btn(x, y, w, h int, label, ico, kind, cmd string) {
	over := c.hot(x, y, w, h, cmd)
	if cmd == "" {
		kind = "disabled"
	}
	r := min(13, h/4)
	k := fg
	switch kind {
	case "primary":
		c.grad(x, y, w, h, r, 0x79fff7, 0x02d7cc)
		k = 0x032430
	case "danger":
		c.box(x, y, w, h, r, 0x412432, 0x93495c)
		k = red
	case "accent":
		c.box(x, y, w, h, r, 0x0d3745, 0x277e8c)
		k = cyan
	case "disabled":
		c.box(x, y, w, h, r, 0x152338, 0x2a3c53)
		k = 0x7388a2
	default:
		c.fill(x, y, w, h, r, 0x526985)
		c.grad(x+1, y+1, w-2, h-2, r-1, 0x293d56, 0x152840)
	}
	if over {
		if c.down == cmd {
			c.fillAlpha(x, y, w, h, r, 0x020c17, 44)
		} else {
			c.fillAlpha(x, y, w, h, r, fg, 18)
		}
	}
	z := 21
	if h < 50 {
		z = 19
	}
	if h < 40 {
		z = 17
	}
	group := 0
	if ico != "" {
		group = z + 3 + 10
	}
	call, d := c.lineText(w-group-8, z, label, k, false)
	left := x + (w-group-d.Size.X)/2
	if ico != "" {
		c.ic(ico, left+(z+3)/2, y+h/2, z+3)
	}
	c.placeLine(call, d, left+group, y+h/2, z)
}
func (c *canvas) fillAlpha(x, y, w, h, r int, k ink, a uint8) {
	col := k.rgb()
	col.A = a
	paint.FillShape(c.g.Ops, col, clip.UniformRRect(image.Rect(x, y, x+w, y+h), r).Op(c.g.Ops))
}
func (c *canvas) edit(e *widget.Editor, x, y, w, h int, hint string, edge ink, ico string) {
	c.field(e, x, y, w, h, hint, edge, ico, 0)
}
func (c *canvas) field(e *widget.Editor, x, y, w, h int, hint string, edge ink, ico string, trailing int) {
	multi := h > 90
	e.SingleLine = !multi
	if c.g.Focused(e) {
		edge = cyan
	}
	c.box(x, y, w, h, 12, 0x09172a, edge)
	pad := 18
	if multi {
		pad = 20
	}
	if ico != "" {
		c.ic(ico, x+27, y+h/2, 23)
		pad = 50
	}
	right := max(18, trailing+2)
	if !c.block {
		// The field includes the leading icon and padding. The password
		// reveal control is a separate target, outside the editable text.
		r := image.Rect(x, y, x+w-trailing, y+h)
		c.hits = append(c.hits, hit{rect: r, editor: e})
		area := clip.Rect(r).Push(c.g.Ops)
		pointer.CursorText.Add(c.g.Ops)
		area.Pop()
	}
	inner := 30
	if multi {
		inner = h - 40
		right = 20
	}
	g := c.g
	g.Constraints = layout.Exact(image.Pt(w-pad-right, inner))
	if c.block {
		g = g.Disabled()
	}
	ed := material.Editor(c.th, e, "")
	ed.TextSize = 20
	ed.LineHeight = 27
	ed.LineHeightScale = 1
	ed.Color = fg.rgb()
	ed.SelectionColor = color.NRGBA{26, 156, 176, 180}
	rec := op.Record(g.Ops)
	dims := ed.Layout(g)
	call := rec.Stop()
	top := h/2 + 7 - (dims.Size.Y - dims.Baseline)
	if multi {
		top = 20
	}
	tr := op.Offset(image.Pt(x+pad, y+top)).Push(g.Ops)
	call.Add(g.Ops)
	tr.Pop()
	if e.Len() == 0 {
		cy := y + h/2
		if multi {
			cy = y + 20 + 13
		}
		c.txt(x+pad, cy, w-pad-right, 20, hint, muted)
	}
}
func (c *canvas) bar(x, y, h, n, visible int) {
	if n <= visible {
		return
	}
	dh := max(16, h*visible/n)
	if !c.block {
		c.track = image.Rect(x-6, y, x+10, y+h)
		c.maxScroll = n - visible
		c.thumb = dh
		c.hot(x-6, y, 16, h, "scrollbar")
	}
	c.fill(x, y, 4, h, 2, 0x22334b)
	c.fill(x, y+(h-dh)*c.scroll/(n-visible), 4, dh, 2, 0x526f8b)
}
func (c *canvas) limit(n, visible int) { c.scroll = max(0, min(c.scroll, n-visible)) }
