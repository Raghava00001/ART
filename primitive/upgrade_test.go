package primitive

import (
	"image"
	"image/color"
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
