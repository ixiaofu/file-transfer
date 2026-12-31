package main

import (
	"image"
	"math"

	"gioui.org/f32"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
)

// Use the frame clock for every element so a slow frame doesn't slow the flow.
func (c *canvas) phase(ms int64) float64 {
	return float64(c.now.UnixMilli()%ms) / float64(ms)
}

func (c *canvas) pulse(x, y int, tone ink) {
	c.transferMotion = true
	a := 0.5 - 0.5*math.Cos(2*math.Pi*c.phase(1500))
	c.fillAlpha(x-18, y-18, 36, 36, 18, tone, uint8(16+40*a))
}

// Both directions share one meteor renderer, including reduced motion.
func (c *canvas) stream(left, right, center, arrowX, arrowY int, sent bool) {
	c.transferMotion = true
	tone, icon, period := cyan, "chevrons-right-cyan-210", int64(1550)
	if !sent {
		tone, icon, period = violet, "chevrons-left-violet-210", 2000
	}
	phase := c.phase(period)
	if !sent {
		phase = 1 - phase
	}
	if c.reduced {
		// When Reduce Motion is enabled, keep a
		// stationary activity indication without translating the artwork.
		c.pulse(arrowX, arrowY, tone)
	} else {
		arrowX += int(math.Round((phase - .5) * 24))
	}
	c.ic(icon, arrowX, arrowY, 36)
	for i := 0; i < 5; i++ {
		q := (float64(i) + .5) / 5
		if c.reduced {
			// Keep the directional silhouette and pulse without moving it.
			c.meteor(left, right, center, q, sent, tone, .52+.48*(.5-.5*math.Cos(2*math.Pi*phase)))
			continue
		}
		q = math.Mod(q+phase, 1)
		c.meteor(left, right, center, q, sent, tone, 1)
	}
}

// The tail follows the preceding points on the orbit. Its width tapers
// independently of opacity, so it stays legible on the bright background.
func (c *canvas) meteor(left, right, center int, q float64, sent bool, tone ink, intensity float64) {
	width := float64(right - left)
	dir := 1.0
	if !sent {
		dir = -1
	}
	// One trail spans 74% of the distance between successive heads.
	length := .148
	available := q
	if !sent {
		available = 1 - q
	}
	length = min(length, available)
	fade := min(1, min(q, 1-q)*18) * intensity
	if length <= 0 || fade <= 0 {
		return
	}
	head := float64(left) + width*q
	tail := head - dir*length*width
	y := func(t float64) float64 { return float64(center) - 24*math.Cos(2*math.Pi*t) }
	const samples = 14
	var spine [samples + 1]f32.Point
	for i := range spine {
		t := q - dir*length*float64(i)/samples
		spine[i] = f32.Pt(float32(float64(left)+width*t), float32(y(t)))
	}
	// Frosted outer glow, saturated tail, then a hot white spine.
	ribbon := func(radius float32, color ink, alpha float64) {
		var path clip.Path
		path.Begin(c.g.Ops)
		path.MoveTo(spine[samples])
		for i := samples - 1; i >= 0; i-- {
			p := spine[i]
			p.Y -= radius * float32(samples-i) / samples
			path.LineTo(p)
		}
		for i := 0; i <= samples; i++ {
			p := spine[i]
			p.Y += radius * float32(samples-i) / samples
			path.LineTo(p)
		}
		path.Close()
		area := clip.Outline{Path: path.End()}.Op().Push(c.g.Ops)
		a, b := color.rgb(), color.rgb()
		a.A, b.A = 0, uint8(alpha*fade)
		paint.LinearGradientOp{Stop1: f32.Pt(float32(tail), 0), Stop2: f32.Pt(float32(head), 0), Color1: a, Color2: b}.Add(c.g.Ops)
		paint.PaintOp{}.Add(c.g.Ops)
		area.Pop()
	}
	ribbon(9, tone, 52)
	ribbon(4.2, tone, 248)
	ribbon(1.65, fg, 245)
	x, cy := int(math.Round(head)), int(math.Round(y(q)))
	c.fillAlpha(x-10, cy-10, 20, 20, 10, tone, uint8(21*fade))
	c.fillAlpha(x-6, cy-6, 12, 12, 6, tone, uint8(66*fade))
	c.fillAlpha(x-4, cy-4, 8, 8, 4, tone, uint8(255*fade))
	c.fillAlpha(x-3, cy-2, 6, 4, 2, fg, uint8(255*fade))
}

// The caller clips the gradient to the filled progress bar.
func (c *canvas) highlight(from, to int, tone ink, alpha uint8) {
	a, b := tone.rgb(), tone.rgb()
	a.A, b.A = 0, alpha
	paint.LinearGradientOp{Stop1: f32.Pt(float32(from), 0), Stop2: f32.Pt(float32(to), 0), Color1: a, Color2: b}.Add(c.g.Ops)
	paint.PaintOp{}.Add(c.g.Ops)
}

func (c *canvas) progress(x, y, w int, p float32, col ink, active bool) {
	c.fill(x, y-4, w, 8, 4, 0x314762)
	n := min(w, int(float32(w)*p))
	if n <= 0 {
		return
	}
	c.fill(x, y-4, n, 8, 4, col)
	if !active || n == w {
		return
	}
	c.transferMotion = true
	phase := c.phase(1500)
	glow := .5 - .5*math.Cos(2*math.Pi*phase)
	if !c.reduced && n > 12 {
		// Clip the highlight to the bytes transferred, including rounded ends.
		area := clip.UniformRRect(image.Rect(x, y-4, x+n, y+4), 4).Push(c.g.Ops)
		span := min(64, n/2)
		head := x + int(float64(n+span)*phase)
		tail := clip.Rect(image.Rect(head-span, y-4, head, y+4)).Push(c.g.Ops)
		c.highlight(head-span, head, fg, 160)
		tail.Pop()
		area.Pop()
	}
	if n >= 8 {
		c.fillAlpha(x+n-11, y-7, 14, 14, 7, col, uint8(20+70*glow))
		c.fillAlpha(x+n-7, y-3, 6, 6, 3, fg, uint8(100+155*glow))
	}
}

func (c *canvas) finishEffect(x, y int, elapsed float64) {
	c.transferMotion = true
	if c.reduced {
		c.fillAlpha(x-16, y-16, 32, 32, 16, green, uint8(75*(1-elapsed/.6)))
		return
	}
	for j := range 8 {
		a := float64(j) * math.Pi * .25
		radius := 9 + elapsed*34
		c.dot(x+int(radius*math.Cos(a)), y+int(radius*math.Sin(a)), max(1, int(3-elapsed*4)), green)
	}
}
