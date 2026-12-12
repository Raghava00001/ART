package primitive

import (
	"fmt"
	"strings"
)

// Palette is a fixed set of colours that shapes are restricted to.
// An empty palette means "any colour".
type Palette []Color

// MaxPaletteColors bounds user-supplied palettes.
const MaxPaletteColors = 32

// ParsePalette parses hex colours such as "#ff0066", "0af" or "ff0066".
// Entries may be given as separate strings or comma/space separated.
func ParsePalette(entries ...string) (Palette, error) {
	var p Palette
	for _, entry := range entries {
		for _, field := range strings.FieldsFunc(entry, func(r rune) bool {
			return r == ',' || r == ' ' || r == ';' || r == '\n' || r == '\t'
		}) {
			hex := strings.TrimPrefix(strings.TrimSpace(field), "#")
			if hex == "" {
				continue
			}
			if !isHexColor(hex) {
				return nil, fmt.Errorf("invalid palette colour %q", field)
			}
			c := MakeHexColor(hex)
			c.A = 255
			p = append(p, c)
			if len(p) > MaxPaletteColors {
				return nil, fmt.Errorf("palette has more than %d colours", MaxPaletteColors)
			}
		}
	}
	return p, nil
}

func isHexColor(s string) bool {
	if len(s) != 3 && len(s) != 6 {
		return false
	}
	for _, r := range s {
		if !strings.ContainsRune("0123456789abcdefABCDEF", r) {
			return false
		}
	}
	return true
}

// Nearest returns the palette colour closest to (r, g, b) in RGB space.
// The values may lie outside 0..255.
func (p Palette) Nearest(r, g, b int) Color {
	best := p[0]
	bestD := -1
	for _, c := range p {
		dr, dg, db := c.R-r, c.G-g, c.B-b
		d := dr*dr + dg*dg + db*db
		if bestD < 0 || d < bestD {
			bestD = d
			best = c
		}
	}
	return best
}

// Snap returns the palette colour nearest to c, keeping c's alpha.
func (p Palette) Snap(c Color) Color {
	if len(p) == 0 {
		return c
	}
	n := p.Nearest(c.R, c.G, c.B)
	n.A = c.A
	return n
}
