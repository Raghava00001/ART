package primitive

import (
	"fmt"

	"github.com/fogleman/gg"
)

type Rectangle struct {
	Worker *Worker
	X1, Y1 int
	X2, Y2 int
}

func NewRandomRectangle(worker *Worker) *Rectangle {
	rnd := worker.Rnd
	x1, y1 := worker.SamplePosition()
	dim := (worker.W + worker.H) / 2
	span := int(float64(dim) * 0.20 * worker.FeatureScaleFactor(x1, y1))
	if span < 16 {
		span = 16
	}
	x2 := clampInt(x1+rnd.Intn(span)+4, 0, worker.W-1)
	y2 := clampInt(y1+rnd.Intn(span)+4, 0, worker.H-1)
	return &Rectangle{worker, x1, y1, x2, y2}
}

func (r *Rectangle) bounds() (x1, y1, x2, y2 int) {
	x1, y1 = r.X1, r.Y1
	x2, y2 = r.X2, r.Y2
	if x1 > x2 {
		x1, x2 = x2, x1
	}
	if y1 > y2 {
		y1, y2 = y2, y1
	}
	return
}

func (r *Rectangle) Draw(dc *gg.Context, scale float64) {
	x1, y1, x2, y2 := r.bounds()
	dc.DrawRectangle(float64(x1), float64(y1), float64(x2-x1+1), float64(y2-y1+1))
	dc.Fill()
}

func (r *Rectangle) SVG(attrs string) string {
	x1, y1, x2, y2 := r.bounds()
	w := x2 - x1 + 1
	h := y2 - y1 + 1
	return fmt.Sprintf(
		"<rect %s x=\"%d\" y=\"%d\" width=\"%d\" height=\"%d\" />",
		attrs, x1, y1, w, h)
}

func (r *Rectangle) Copy() Shape {
	a := *r
	return &a
}

func (r *Rectangle) Mutate() {
	w := r.Worker.W
	h := r.Worker.H
	rnd := r.Worker.Rnd
	step := int(r.Worker.MutationStepFor(16, r.X1, r.Y1))
	switch rnd.Intn(2) {
	case 0:
		r.X1 = clampInt(r.X1+int(rnd.NormFloat64()*float64(step)), 0, w-1)
		r.Y1 = clampInt(r.Y1+int(rnd.NormFloat64()*float64(step)), 0, h-1)
	case 1:
		r.X2 = clampInt(r.X2+int(rnd.NormFloat64()*float64(step)), 0, w-1)
		r.Y2 = clampInt(r.Y2+int(rnd.NormFloat64()*float64(step)), 0, h-1)
	}
}

func (r *Rectangle) Rasterize() []Scanline {
	x1, y1, x2, y2 := r.bounds()
	lines := r.Worker.Lines[:0]
	for y := y1; y <= y2; y++ {
		lines = append(lines, Scanline{y, x1, x2, 0xffff})
	}
	return lines
}

type RotatedRectangle struct {
	Worker *Worker
	X, Y   int
	Sx, Sy int
	Angle  int
}

func NewRandomRotatedRectangle(worker *Worker) *RotatedRectangle {
	rnd := worker.Rnd
	x, y := worker.SamplePosition()
	dim := (worker.W + worker.H) / 2
	span := int(float64(dim) * 0.18 * worker.ScaleFactor())
	if span < 14 {
		span = 14
	}
	sx := rnd.Intn(span) + 4
	sy := rnd.Intn(span) + 4
	a := rnd.Intn(360)
	r := &RotatedRectangle{worker, x, y, sx, sy, a}
	r.Mutate()
	return r
}

func (r *RotatedRectangle) Draw(dc *gg.Context, scale float64) {
	sx, sy := float64(r.Sx), float64(r.Sy)
	dc.Push()
	dc.Translate(float64(r.X), float64(r.Y))
	dc.Rotate(radians(float64(r.Angle)))
	dc.DrawRectangle(-sx/2, -sy/2, sx, sy)
	dc.Fill()
	dc.Pop()
}

func (r *RotatedRectangle) SVG(attrs string) string {
	return fmt.Sprintf(
		"<g transform=\"translate(%d %d) rotate(%d) scale(%d %d)\"><rect %s x=\"-0.5\" y=\"-0.5\" width=\"1\" height=\"1\" /></g>",
		r.X, r.Y, r.Angle, r.Sx, r.Sy, attrs)
}

func (r *RotatedRectangle) Copy() Shape {
	a := *r
	return &a
}

func (r *RotatedRectangle) Mutate() {
	w := r.Worker.W
	h := r.Worker.H
	rnd := r.Worker.Rnd
	step := int(r.Worker.MutationStepFor(16, r.X, r.Y))
	angStep := maxInt(8, int(32*r.Worker.ScaleFactor()))
	for {
		switch rnd.Intn(3) {
		case 0:
			r.X = clampInt(r.X+int(rnd.NormFloat64()*float64(step)), 0, w-1)
			r.Y = clampInt(r.Y+int(rnd.NormFloat64()*float64(step)), 0, h-1)
		case 1:
			r.Sx = clampInt(r.Sx+int(rnd.NormFloat64()*float64(step)), 1, w-1)
			r.Sy = clampInt(r.Sy+int(rnd.NormFloat64()*float64(step)), 1, h-1)
		case 2:
			r.Angle = r.Angle + int(rnd.NormFloat64()*float64(angStep))
		}
		if r.Valid() {
			break
		}
	}
}

func (r *RotatedRectangle) Valid() bool {
	a, b := r.Sx, r.Sy
	if a < b {
		a, b = b, a
	}
	aspect := float64(a) / float64(b)
	return aspect <= 5
}

func (r *RotatedRectangle) Rasterize() []Scanline {
	sx, sy := float64(r.Sx), float64(r.Sy)
	angle := radians(float64(r.Angle))
	var xs, ys [4]float64
	for i, c := range [4][2]float64{{-sx / 2, -sy / 2}, {sx / 2, -sy / 2}, {sx / 2, sy / 2}, {-sx / 2, sy / 2}} {
		rx, ry := rotate(c[0], c[1], angle)
		xs[i], ys[i] = rx+float64(r.X), ry+float64(r.Y)
	}
	lines := rasterizeConvex(xs[:], ys[:], r.Worker.Lines[:0])
	return cropScanlines(lines, r.Worker.W, r.Worker.H)
}
