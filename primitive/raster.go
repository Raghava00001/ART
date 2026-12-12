package primitive

import (
	"github.com/golang/freetype/raster"
	"golang.org/x/image/math/fixed"
	"math"
)

func fix(x float64) fixed.Int26_6 {
	return fixed.Int26_6(x * 64)
}

func fixp(x, y float64) fixed.Point26_6 {
	return fixed.Point26_6{X: fix(x), Y: fix(y)}
}

type painter struct {
	Lines []Scanline
}

func (p *painter) Paint(spans []raster.Span, done bool) {
	for _, span := range spans {
		p.Lines = append(p.Lines, Scanline{span.Y, span.X0, span.X1 - 1, span.Alpha})
	}
}

func fillPath(worker *Worker, path raster.Path) []Scanline {
	r := worker.Rasterizer
	r.Clear()
	r.UseNonZeroWinding = true
	r.AddPath(path)
	var p painter
	p.Lines = worker.Lines[:0]
	r.Rasterize(&p)
	return p.Lines
}

func strokePath(worker *Worker, path raster.Path, width fixed.Int26_6, cr raster.Capper, jr raster.Joiner) []Scanline {
	r := worker.Rasterizer
	r.Clear()
	r.UseNonZeroWinding = true
	r.AddStroke(path, width, cr, jr)
	var p painter
	p.Lines = worker.Lines[:0]
	r.Rasterize(&p)
	return p.Lines
}

// rasterizeConvex returns the pixels whose centres (x+0.5, y+0.5) lie inside
// the convex polygon (xs[i], ys[i]), on the same pixel grid as gg and the SVG
// output (pixel x covers [x, x+1]). Scanlines are not clipped to the canvas.
//
// It replaces the original primitive rasterizers for triangles and rotated
// rectangles, which included both end pixels of every row (plus whole top and
// bottom rows) or truncated coordinates toward zero. The engine therefore
// scored each shape as up to a pixel fatter than it is drawn; for the small
// shapes that make up eyes, lips and jewellery that mismatch washed out fine
// detail (measured: ~8% more real error at 1200 triangles).
func rasterizeConvex(xs, ys []float64, buf []Scanline) []Scanline {
	n := len(xs)
	minY, maxY := ys[0], ys[0]
	for _, y := range ys[1:] {
		minY = math.Min(minY, y)
		maxY = math.Max(maxY, y)
	}
	// rows whose centre y+0.5 lies in [minY, maxY)
	for y := int(math.Ceil(minY - 0.5)); float64(y)+0.5 < maxY; y++ {
		yc := float64(y) + 0.5
		lo, hi := math.Inf(1), math.Inf(-1)
		for i := 0; i < n; i++ {
			x0, y0 := xs[i], ys[i]
			x1, y1 := xs[(i+1)%n], ys[(i+1)%n]
			if (y0 <= yc && yc < y1) || (y1 <= yc && yc < y0) {
				x := x0 + (yc-y0)*(x1-x0)/(y1-y0)
				lo = math.Min(lo, x)
				hi = math.Max(hi, x)
			}
		}
		if lo > hi {
			continue
		}
		// pixels i with lo <= i+0.5 < hi
		left := int(math.Ceil(lo - 0.5))
		right := int(math.Ceil(hi-0.5)) - 1
		if left <= right {
			buf = append(buf, Scanline{y, left, right, 0xffff})
		}
	}
	return buf
}
