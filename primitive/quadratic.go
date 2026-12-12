package primitive

import (
	"fmt"
	"math"
	"strings"

	"github.com/fogleman/gg"
	"github.com/golang/freetype/raster"
)

type Quadratic struct {
	Worker *Worker
	X1, Y1 float64
	X2, Y2 float64
	X3, Y3 float64
	Width  float64
}

func NewRandomQuadratic(worker *Worker) *Quadratic {
	rnd := worker.Rnd
	x1, y1 := worker.SamplePositionFloat()
	scale := worker.FeatureScaleFactor(int(x1), int(y1))
	dim := float64(worker.W+worker.H) / 2
	span := math.Max(18.0, dim*0.18*scale)
	half := span / 2
	x2 := x1 + rnd.Float64()*span - half
	y2 := y1 + rnd.Float64()*span - half
	x3 := x2 + rnd.Float64()*span - half
	y3 := y2 + rnd.Float64()*span - half
	width := math.Max(1.5, (rnd.Float64()*2.5+1.0)*scale)
	q := &Quadratic{worker, x1, y1, x2, y2, x3, y3, width}
	q.Mutate()
	return q
}

func (q *Quadratic) Draw(dc *gg.Context, scale float64) {
	dc.MoveTo(q.X1, q.Y1)
	dc.QuadraticTo(q.X2, q.Y2, q.X3, q.Y3)
	// gg strokes in device pixels (the context transform does not scale the
	// line width), so the width must be multiplied by the drawing scale.
	dc.SetLineWidth(q.Width * scale)
	dc.Stroke()
}

func (q *Quadratic) SVG(attrs string) string {
	// TODO: this is a little silly
	attrs = strings.Replace(attrs, "fill", "stroke", -1)
	return fmt.Sprintf(
		"<path %s fill=\"none\" d=\"M %f %f Q %f %f, %f %f\" stroke-width=\"%f\" />",
		attrs, q.X1, q.Y1, q.X2, q.Y2, q.X3, q.Y3, q.Width)
}

func (q *Quadratic) Copy() Shape {
	a := *q
	return &a
}

func (q *Quadratic) Mutate() {
	const m = 16
	w := q.Worker.W
	h := q.Worker.H
	rnd := q.Worker.Rnd
	step := q.Worker.MutationStepFor(16, int(q.X1), int(q.Y1))
	wStep := math.Max(0.2, q.Worker.MutationStepFor(1.0, int(q.X1), int(q.Y1)))
	for {
		switch rnd.Intn(4) {
		case 0:
			q.X1 = clamp(q.X1+rnd.NormFloat64()*step, -m, float64(w-1+m))
			q.Y1 = clamp(q.Y1+rnd.NormFloat64()*step, -m, float64(h-1+m))
		case 1:
			q.X2 = clamp(q.X2+rnd.NormFloat64()*step, -m, float64(w-1+m))
			q.Y2 = clamp(q.Y2+rnd.NormFloat64()*step, -m, float64(h-1+m))
		case 2:
			q.X3 = clamp(q.X3+rnd.NormFloat64()*step, -m, float64(w-1+m))
			q.Y3 = clamp(q.Y3+rnd.NormFloat64()*step, -m, float64(h-1+m))
		case 3:
			q.Width = clamp(q.Width+rnd.NormFloat64()*wStep, 0.5, 16)
		}
		if q.Valid() {
			break
		}
	}
}

func (q *Quadratic) Valid() bool {
	dx12 := int(q.X1 - q.X2)
	dy12 := int(q.Y1 - q.Y2)
	dx23 := int(q.X2 - q.X3)
	dy23 := int(q.Y2 - q.Y3)
	dx13 := int(q.X1 - q.X3)
	dy13 := int(q.Y1 - q.Y3)
	d12 := dx12*dx12 + dy12*dy12
	d23 := dx23*dx23 + dy23*dy23
	d13 := dx13*dx13 + dy13*dy13
	return d13 > d12 && d13 > d23
}

func (q *Quadratic) Rasterize() []Scanline {
	var path raster.Path
	p1 := fixp(q.X1, q.Y1)
	p2 := fixp(q.X2, q.Y2)
	p3 := fixp(q.X3, q.Y3)
	path.Start(p1)
	path.Add2(p2, p3)
	width := fix(q.Width)
	return strokePath(q.Worker, path, width, raster.RoundCapper, raster.RoundJoiner)
}
