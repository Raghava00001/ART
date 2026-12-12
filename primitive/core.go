package primitive

import (
	"image"
	"math"
)

// computeColor returns the colour that, blended at the given alpha over the
// current canvas, best matches the target on the given scanlines.
func computeColor(target, current *image.RGBA, lines []Scanline, alpha int) Color {
	r, g, b, ok := idealColor(target, current, lines, alpha)
	if !ok {
		return Color{}
	}
	return Color{clampInt(r, 0, 255), clampInt(g, 0, 255), clampInt(b, 0, 255), alpha}
}

// computeColorPalette is computeColor restricted to a fixed palette. The
// squared error is quadratic in the colour, so the palette entry nearest
// (in RGB) to the unclamped ideal colour is the exact best choice.
func computeColorPalette(target, current *image.RGBA, lines []Scanline, alpha int, palette Palette) Color {
	if len(palette) == 0 {
		return computeColor(target, current, lines, alpha)
	}
	r, g, b, ok := idealColor(target, current, lines, alpha)
	if !ok {
		return Color{}
	}
	c := palette.Nearest(r, g, b)
	c.A = alpha
	return c
}

// idealColor returns the unclamped least-squares colour for the scanlines.
func idealColor(target, current *image.RGBA, lines []Scanline, alpha int) (int, int, int, bool) {
	var rsum, gsum, bsum, count int64
	a := 0x101 * 255 / alpha
	for _, line := range lines {
		i := target.PixOffset(line.X1, line.Y)
		for x := line.X1; x <= line.X2; x++ {
			tr := int(target.Pix[i])
			tg := int(target.Pix[i+1])
			tb := int(target.Pix[i+2])
			cr := int(current.Pix[i])
			cg := int(current.Pix[i+1])
			cb := int(current.Pix[i+2])
			i += 4
			rsum += int64((tr-cr)*a + cr*0x101)
			gsum += int64((tg-cg)*a + cg*0x101)
			bsum += int64((tb-cb)*a + cb*0x101)
			count++
		}
	}
	if count == 0 {
		return 0, 0, 0, false
	}
	return int(rsum/count) >> 8, int(gsum/count) >> 8, int(bsum/count) >> 8, true
}

func copyLines(dst, src *image.RGBA, lines []Scanline) {
	for _, line := range lines {
		a := dst.PixOffset(line.X1, line.Y)
		b := a + (line.X2-line.X1+1)*4
		copy(dst.Pix[a:b], src.Pix[a:b])
	}
}

func drawLines(im *image.RGBA, c Color, lines []Scanline) {
	const m = 0xffff
	sr, sg, sb, sa := c.NRGBA().RGBA()
	for _, line := range lines {
		ma := line.Alpha
		a := (m - sa*ma/m) * 0x101
		i := im.PixOffset(line.X1, line.Y)
		for x := line.X1; x <= line.X2; x++ {
			dr := uint32(im.Pix[i+0])
			dg := uint32(im.Pix[i+1])
			db := uint32(im.Pix[i+2])
			da := uint32(im.Pix[i+3])
			im.Pix[i+0] = uint8((dr*a + sr*ma) / m >> 8)
			im.Pix[i+1] = uint8((dg*a + sg*ma) / m >> 8)
			im.Pix[i+2] = uint8((db*a + sb*ma) / m >> 8)
			im.Pix[i+3] = uint8((da*a + sa*ma) / m >> 8)
			i += 4
		}
	}
}

func differenceFull(a, b *image.RGBA) float64 {
	size := a.Bounds().Size()
	w, h := size.X, size.Y
	var total uint64
	for y := 0; y < h; y++ {
		i := a.PixOffset(0, y)
		for x := 0; x < w; x++ {
			ar := int(a.Pix[i])
			ag := int(a.Pix[i+1])
			ab := int(a.Pix[i+2])
			aa := int(a.Pix[i+3])
			br := int(b.Pix[i])
			bg := int(b.Pix[i+1])
			bb := int(b.Pix[i+2])
			ba := int(b.Pix[i+3])
			i += 4
			dr := ar - br
			dg := ag - bg
			db := ab - bb
			da := aa - ba
			total += uint64(dr*dr + dg*dg + db*db + da*da)
		}
	}
	return math.Sqrt(float64(total)/float64(w*h*4)) / 255
}

func differencePartial(target, before, after *image.RGBA, score float64, lines []Scanline) float64 {
	size := target.Bounds().Size()
	w, h := size.X, size.Y
	total := uint64(math.Pow(score*255, 2) * float64(w*h*4))
	for _, line := range lines {
		i := target.PixOffset(line.X1, line.Y)
		for x := line.X1; x <= line.X2; x++ {
			tr := int(target.Pix[i])
			tg := int(target.Pix[i+1])
			tb := int(target.Pix[i+2])
			ta := int(target.Pix[i+3])
			br := int(before.Pix[i])
			bg := int(before.Pix[i+1])
			bb := int(before.Pix[i+2])
			ba := int(before.Pix[i+3])
			ar := int(after.Pix[i])
			ag := int(after.Pix[i+1])
			ab := int(after.Pix[i+2])
			aa := int(after.Pix[i+3])
			i += 4
			dr1 := tr - br
			dg1 := tg - bg
			db1 := tb - bb
			da1 := ta - ba
			dr2 := tr - ar
			dg2 := tg - ag
			db2 := tb - ab
			da2 := ta - aa
			total -= uint64(dr1*dr1 + dg1*dg1 + db1*db1 + da1*da1)
			total += uint64(dr2*dr2 + dg2*dg2 + db2*db2 + da2*da2)
		}
	}
	return math.Sqrt(float64(total)/float64(w*h*4)) / 255
}

// differenceWithShape returns the score the canvas would have after blending
// colour c over lines, without changing the canvas. It is copyLines +
// drawLines + differencePartial fused into one pass with the same integer
// arithmetic, so the result is bit-identical but each candidate shape costs
// two passes over its pixels instead of four (and no scratch buffer).
func differenceWithShape(target, current *image.RGBA, c Color, lines []Scanline, score float64) float64 {
	const m = 0xffff
	size := target.Bounds().Size()
	w, h := size.X, size.Y
	total := uint64(math.Pow(score*255, 2) * float64(w*h*4))
	sr, sg, sb, sa := c.NRGBA().RGBA()
	for _, line := range lines {
		ma := line.Alpha
		a := (m - sa*ma/m) * 0x101
		pr, pg, pb, pa := sr*ma, sg*ma, sb*ma, sa*ma
		i := target.PixOffset(line.X1, line.Y)
		for x := line.X1; x <= line.X2; x++ {
			tr := int(target.Pix[i])
			tg := int(target.Pix[i+1])
			tb := int(target.Pix[i+2])
			ta := int(target.Pix[i+3])
			cr := uint32(current.Pix[i])
			cg := uint32(current.Pix[i+1])
			cb := uint32(current.Pix[i+2])
			ca := uint32(current.Pix[i+3])
			i += 4
			ar := int(uint8((cr*a + pr) / m >> 8))
			ag := int(uint8((cg*a + pg) / m >> 8))
			ab := int(uint8((cb*a + pb) / m >> 8))
			aa := int(uint8((ca*a + pa) / m >> 8))
			dr1 := tr - int(cr)
			dg1 := tg - int(cg)
			db1 := tb - int(cb)
			da1 := ta - int(ca)
			dr2 := tr - ar
			dg2 := tg - ag
			db2 := tb - ab
			da2 := ta - aa
			total -= uint64(dr1*dr1 + dg1*dg1 + db1*db1 + da1*da1)
			total += uint64(dr2*dr2 + dg2*dg2 + db2*db2 + da2*da2)
		}
	}
	return math.Sqrt(float64(total)/float64(w*h*4)) / 255
}
