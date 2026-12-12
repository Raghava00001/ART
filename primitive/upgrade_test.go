package primitive

import (
	"image"
	"image/color"
	"math/rand"
	"reflect"
	"testing"
)

func gradientImage(w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{uint8(x * 255 / w), uint8(y * 255 / h), 120, 255})
		}
	}
	return img
}

func TestIconShapesRasterize(t *testing.T) {
	worker := NewWorker(gradientImage(96, 96))
	for _, kind := range []IconKind{IconStar, IconHexagon, IconHeart} {
		s := NewRandomIcon(worker, kind)
		s.X, s.Y, s.R = 48, 48, 20
		lines := s.Rasterize()
		if len(lines) == 0 {
			t.Fatalf("icon kind %d produced no scanlines", kind)
		}
		for _, l := range lines {
			if l.Y < 0 || l.Y >= 96 || l.X1 < 0 || l.X2 >= 96 {
				t.Fatalf("icon kind %d scanline out of bounds: %+v", kind, l)
			}
		}
		for i := 0; i < 200; i++ {
			s.Mutate()
		}
		s.Rasterize() // must not panic after mutation
	}
}

func TestShapeEncodeDecodeRoundTrip(t *testing.T) {
	worker := NewWorker(gradientImage(80, 60))
	types := []ShapeType{
		ShapeTypeTriangle, ShapeTypeRectangle, ShapeTypeEllipse, ShapeTypeCircle,
		ShapeTypeRotatedRectangle, ShapeTypeQuadratic, ShapeTypeRotatedEllipse,
		ShapeTypePolygon, ShapeTypeCubic, ShapeTypeStar, ShapeTypeHexagon, ShapeTypeHeart,
	}
	for _, st := range types {
		for i := 0; i < 20; i++ {
			orig := worker.RandomState(st, 128).Shape
			want := append([]Scanline(nil), orig.Rasterize()...)
			enc, err := EncodeShape(orig)
			if err != nil {
				t.Fatalf("type %d: encode: %v", st, err)
			}
			dec, err := DecodeShape(worker, enc)
			if err != nil {
				t.Fatalf("type %d: decode %q: %v", st, enc, err)
			}
			got := dec.Rasterize()
			if len(want) != len(got) || (len(want) > 0 && !reflect.DeepEqual(want, got)) {
				t.Fatalf("type %d: decoded shape rasterises differently (%q)", st, enc)
			}
		}
	}
}

func TestDecodeShapeRejectsBadInput(t *testing.T) {
	worker := NewWorker(gradientImage(10, 10))
	for _, bad := range []string{"", "triangle", "triangle:1,2", "polygon:4,1,1,2", "nope:1", "icon:9,1,1,1,1,1", "cubic:a,b"} {
		if _, err := DecodeShape(worker, bad); err == nil {
			t.Errorf("expected error for %q", bad)
		}
	}
}

func TestParsePalette(t *testing.T) {
	p, err := ParsePalette("#ff0000, 00ff00", "#00f")
	if err != nil {
		t.Fatal(err)
	}
	if len(p) != 3 || p[2] != (Color{0, 0, 255, 255}) {
		t.Fatalf("unexpected palette %+v", p)
	}
	if _, err := ParsePalette("#12345"); err == nil {
		t.Error("expected error for 5-digit colour")
	}
	if got := p.Nearest(250, 30, 10); got.R != 255 || got.G != 0 {
		t.Errorf("nearest to red-ish = %+v", got)
	}
}

func TestPaletteModeUsesOnlyPaletteColours(t *testing.T) {
	palette, _ := ParsePalette("#1b1b3a,#ff6b6b,#ffd93d,#6bcbef")
	model := NewModel(gradientImage(64, 64), Color{128, 128, 128, 255}, 128, 2)
	model.SetPalette(palette)
	model.SetSeed(42)
	allowed := map[[3]int]bool{}
	for _, c := range palette {
		allowed[[3]int{c.R, c.G, c.B}] = true
	}
	if !allowed[[3]int{model.Background.R, model.Background.G, model.Background.B}] {
		t.Fatalf("background %+v not snapped to palette", model.Background)
	}
	for i := 0; i < 15; i++ {
		model.StepParams(ShapeTypeStar, 128, 0, 40, 20, 2)
	}
	for i, c := range model.Colors {
		if !allowed[[3]int{c.R, c.G, c.B}] {
			t.Fatalf("shape %d colour %+v is not in the palette", i, c)
		}
	}
}

// Two engine copies that apply the same shapes must stay identical: this is
// what lets the browser run several WebAssembly workers in parallel.
func TestSearchApplyKeepsCopiesInSync(t *testing.T) {
	target := gradientImage(64, 48)
	a := NewModel(target, Color{0, 0, 0, 255}, 128, 1)
	b := NewModel(target, Color{0, 0, 0, 255}, 128, 1)
	a.SetSeed(1)
	b.SetSeed(2)
	for i := 0; i < 10; i++ {
		sa := a.Search(ShapeTypeTriangle, 128, 30, 20, 1)
		sb := b.Search(ShapeTypeTriangle, 128, 30, 20, 1)
		best := sa
		if sb.Energy() < sa.Energy() {
			best = sb
		}
		enc, err := EncodeShape(best.Shape)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range []*Model{a, b} {
			s, err := DecodeShape(m.Workers[0], enc)
			if err != nil {
				t.Fatal(err)
			}
			m.AddShape(s, best.Alpha)
		}
	}
	if a.Score != b.Score || !reflect.DeepEqual(a.Current.Pix, b.Current.Pix) {
		t.Fatalf("models diverged: %f vs %f", a.Score, b.Score)
	}
}

func TestPyramidLimitsAndMatch(t *testing.T) {
	if a, b := PyramidLimits(400); a != 40 || b != 80 {
		t.Errorf("PyramidLimits(400) = %d, %d", a, b)
	}
	if a, b := PyramidLimits(30000); a != 150 || b != 300 {
		t.Errorf("PyramidLimits(30000) = %d, %d; long runs must cap the coarse stages", a, b)
	}
	if m := MatchPercent(0.0167); m < 96.9 || m > 97.1 {
		t.Errorf("MatchPercent(0.0167) = %.2f, want ~97", m)
	}
}

// The fused energy must give exactly the same score as the original
// copyLines + drawLines + differencePartial sequence.
func TestDifferenceWithShapeMatchesOriginal(t *testing.T) {
	target := image.NewRGBA(image.Rect(0, 0, 64, 48))
	rnd := rand.New(rand.NewSource(3))
	for i := range target.Pix {
		target.Pix[i] = uint8(rnd.Intn(256))
	}
	model := NewModel(target, Color{40, 80, 120, 255}, 64, 1)
	w := model.Workers[0]
	w.Init(model.Current, model.Score)
	buf := image.NewRGBA(target.Bounds())
	for i := 0; i < 300; i++ {
		s := w.RandomState(ShapeType(1+i%8), 1+rnd.Intn(255))
		lines := s.Shape.Rasterize()
		c := computeColor(model.Target, model.Current, lines, s.Alpha)
		copyLines(buf, model.Current, lines)
		drawLines(buf, c, lines)
		want := differencePartial(model.Target, model.Current, buf, model.Score, lines)
		got := differenceWithShape(model.Target, model.Current, c, lines, model.Score)
		if got != want {
			t.Fatalf("shape %d: fused %.12f != original %.12f", i, got, want)
		}
		if i%10 == 0 {
			model.Add(s.Shape, s.Alpha)
			w.Init(model.Current, model.Score)
		}
	}
}

// Bezier strokes must keep their width (relative to the image) when the
// model is rendered larger, e.g. for the 4K print export.
func TestBezierWidthScalesWithOutput(t *testing.T) {
	target := image.NewRGBA(image.Rect(0, 0, 100, 100))
	model := NewModel(target, Color{255, 255, 255, 255}, 100, 1)
	q := &Quadratic{model.Workers[0], 10, 50, 50, 50, 90, 50, 8}
	model.Add(q, 255)
	dark := func(img *image.RGBA, x int) int {
		n := 0
		for y := 0; y < img.Bounds().Dy(); y++ {
			if img.RGBAAt(x, y).R < 128 {
				n++
			}
		}
		return n
	}
	small := dark(model.RenderHighRes(100, "", false), 50)
	big := dark(model.RenderHighRes(400, "", false), 200)
	if small == 0 || big < small*3 {
		t.Fatalf("stroke is %d px thick at 100px but %d px at 400px; want ~4x", small, big)
	}
}

// renderShapesAt must line up with the engine's own canvas: redrawing the
// shapes at the same resolution should reproduce model.Current almost exactly
// (only anti-aliasing differs).
func TestRenderShapesAtMatchesCanvas(t *testing.T) {
	target := image.NewRGBA(image.Rect(0, 0, 120, 90))
	rnd := rand.New(rand.NewSource(9))
	for y := 0; y < 90; y++ {
		for x := 0; x < 120; x++ {
			target.SetRGBA(x, y, color.RGBA{uint8(x * 2), uint8(y * 2), uint8(rnd.Intn(60)), 255})
		}
	}
	model := NewModel(target, Color{128, 128, 128, 255}, 240, 1)
	w := model.Workers[0]
	for i := 0; i < 40; i++ {
		w.Init(model.Current, model.Score)
		model.Add(w.RandomState(ShapeTypeTriangle, 160).Shape, 160)
	}
	got := model.renderShapesAt(120, 90)
	if d := differenceFull(model.Current, got); d > 0.03 {
		t.Fatalf("redrawn canvas differs from engine canvas by %.4f", d)
	}
	// A half-pixel misalignment would show up as a much larger difference.
	model.Scale *= 1.02
	if d := differenceFull(model.Current, model.renderShapesAt(120, 90)); d < 0.005 {
		t.Logf("note: sensitivity check weak (%.4f)", d)
	}
}
