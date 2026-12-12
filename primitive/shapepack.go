package primitive

import (
	"fmt"
	"math"
	"strings"

	"github.com/fogleman/gg"
	"github.com/golang/freetype/raster"
)

// IconKind selects the outline drawn by an IconShape.
type IconKind int

const (
	IconStar IconKind = iota
	IconHexagon
	IconHeart
)

// heartSamples is the number of vertices used to approximate the heart curve.
const heartSamples = 28

// IconShape is a rotatable, scalable outline shape (star, hexagon or heart).
// It is described by a centre, a radius, a rotation in degrees and, for stars,
// the ratio between the inner and outer radius.
type IconShape struct {
	Worker *Worker
	Kind   IconKind
	X, Y   float64
	R      float64
	Angle  float64
	Inner  float64 // star only: inner radius / outer radius
}

func NewRandomIcon(worker *Worker, kind IconKind) *IconShape {
	rnd := worker.Rnd
	x, y := worker.SamplePositionFloat()
	scale := worker.FeatureScaleFactor(int(x), int(y))
	dim := float64(worker.W+worker.H) / 2
	span := math.Max(6.0, dim*0.12*scale)
	s := &IconShape{
		Worker: worker,
		Kind:   kind,
		X:      x,
		Y:      y,
		R:      rnd.Float64()*span + 3,
		Inner:  0.38 + rnd.Float64()*0.2,
	}
	switch kind {
	case IconHeart:
		s.Angle = rnd.Float64()*60 - 30 // keep hearts mostly upright
	case IconHexagon:
		s.Angle = rnd.Float64() * 60
	default:
		s.Angle = rnd.Float64() * 72
	}
	return s
}

// Points returns the outline vertices in model coordinates.
func (s *IconShape) Points() ([]float64, []float64) {
	var xs, ys []float64
	sin, cos := math.Sincos(radians(s.Angle))
	add := func(px, py float64) {
		xs = append(xs, s.X+px*cos-py*sin)
		ys = append(ys, s.Y+px*sin+py*cos)
	}
	switch s.Kind {
	case IconHexagon:
		for i := 0; i < 6; i++ {
			a := float64(i) * math.Pi / 3
			add(s.R*math.Cos(a), s.R*math.Sin(a))
		}
	case IconHeart:
		// Classic heart curve, normalised so its half-width is ~R.
		k := s.R / 17
		for i := 0; i < heartSamples; i++ {
			t := 2 * math.Pi * float64(i) / heartSamples
			st := math.Sin(t)
			hx := 16 * st * st * st
			hy := 13*math.Cos(t) - 5*math.Cos(2*t) - 2*math.Cos(3*t) - math.Cos(4*t)
			add(hx*k, -(hy+2.5)*k) // shift so the shape is centred on (X, Y)
		}
	default: // star
		inner := s.R * s.Inner
		for i := 0; i < 10; i++ {
			a := float64(i)*math.Pi/5 - math.Pi/2
			r := s.R
			if i%2 == 1 {
				r = inner
			}
			add(r*math.Cos(a), r*math.Sin(a))
		}
	}
	return xs, ys
}

func (s *IconShape) Draw(dc *gg.Context, scale float64) {
	xs, ys := s.Points()
	dc.NewSubPath()
	for i := range xs {
		dc.LineTo(xs[i], ys[i])
	}
	dc.ClosePath()
	dc.Fill()
}

func (s *IconShape) SVG(attrs string) string {
	xs, ys := s.Points()
	points := make([]string, len(xs))
	for i := range xs {
		points[i] = fmt.Sprintf("%.2f,%.2f", xs[i], ys[i])
	}
	return fmt.Sprintf("<polygon %s points=\"%s\" />", attrs, strings.Join(points, " "))
}

func (s *IconShape) Copy() Shape {
	a := *s
	return &a
}

func (s *IconShape) Mutate() {
	w := float64(s.Worker.W)
	h := float64(s.Worker.H)
	rnd := s.Worker.Rnd
	step := s.Worker.MutationStepFor(16, int(s.X), int(s.Y))
	maxR := math.Max(8, (w+h)/2*0.35)
	switch rnd.Intn(4) {
	case 0:
		s.X = clamp(s.X+rnd.NormFloat64()*step, 0, w-1)
		s.Y = clamp(s.Y+rnd.NormFloat64()*step, 0, h-1)
	case 1:
		s.R = clamp(s.R+rnd.NormFloat64()*step*0.5, 2, maxR)
	case 2:
		s.Angle += rnd.NormFloat64() * 12
		if s.Kind == IconHeart {
			s.Angle = clamp(s.Angle, -45, 45)
		}
	case 3:
		if s.Kind == IconStar {
			s.Inner = clamp(s.Inner+rnd.NormFloat64()*0.06, 0.25, 0.75)
		} else {
			s.R = clamp(s.R+rnd.NormFloat64()*step*0.5, 2, maxR)
		}
	}
}

func (s *IconShape) Rasterize() []Scanline {
	xs, ys := s.Points()
	var path raster.Path
	for i := 0; i <= len(xs); i++ {
		f := fixp(xs[i%len(xs)], ys[i%len(xs)])
		if i == 0 {
			path.Start(f)
		} else {
			path.Add1(f)
		}
	}
	return cropScanlines(fillPath(s.Worker, path), s.Worker.W, s.Worker.H)
}
