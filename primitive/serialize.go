package primitive

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"
)

// EncodeShape serialises a shape to a compact text form ("kind:v1,v2,...")
// so it can be moved between engine instances, for example between parallel
// WebAssembly workers in a browser. Floats use the shortest exact form, so a
// decoded shape rasterises identically to the original.
func EncodeShape(s Shape) (string, error) {
	var name string
	var v []float64
	switch t := s.(type) {
	case *Triangle:
		name, v = "triangle", ints(t.X1, t.Y1, t.X2, t.Y2, t.X3, t.Y3)
	case *Rectangle:
		name, v = "rectangle", ints(t.X1, t.Y1, t.X2, t.Y2)
	case *Ellipse:
		name, v = "ellipse", append(ints(t.X, t.Y, t.Rx, t.Ry), boolf(t.Circle))
	case *RotatedRectangle:
		name, v = "rotatedrect", ints(t.X, t.Y, t.Sx, t.Sy, t.Angle)
	case *Quadratic:
		name, v = "quadratic", []float64{t.X1, t.Y1, t.X2, t.Y2, t.X3, t.Y3, t.Width}
	case *RotatedEllipse:
		name, v = "rotatedellipse", []float64{t.X, t.Y, t.Rx, t.Ry, t.Angle}
	case *Polygon:
		name = "polygon"
		v = []float64{float64(t.Order), boolf(t.Convex)}
		v = append(v, t.X...)
		v = append(v, t.Y...)
	case *Cubic:
		name, v = "cubic", []float64{t.X1, t.Y1, t.X2, t.Y2, t.X3, t.Y3, t.X4, t.Y4, t.Width}
	case *IconShape:
		name, v = "icon", []float64{float64(t.Kind), t.X, t.Y, t.R, t.Angle, t.Inner}
	default:
		return "", fmt.Errorf("cannot encode shape of type %T", s)
	}
	parts := make([]string, len(v))
	for i, f := range v {
		parts[i] = strconv.FormatFloat(f, 'g', -1, 64)
	}
	return name + ":" + strings.Join(parts, ","), nil
}

// DecodeShape rebuilds a shape produced by EncodeShape and binds it to worker.
func DecodeShape(worker *Worker, data string) (Shape, error) {
	name, body, ok := strings.Cut(data, ":")
	if !ok {
		return nil, fmt.Errorf("malformed shape %q", data)
	}
	var v []float64
	if body != "" {
		for _, p := range strings.Split(body, ",") {
			f, err := strconv.ParseFloat(p, 64)
			if err != nil {
				return nil, fmt.Errorf("malformed shape value %q", p)
			}
			v = append(v, f)
		}
	}
	need := func(n int) error {
		if len(v) != n {
			return fmt.Errorf("%s: expected %d values, got %d", name, n, len(v))
		}
		return nil
	}
	i := func(k int) int { return int(v[k]) }
	switch name {
	case "triangle":
		if err := need(6); err != nil {
			return nil, err
		}
		return &Triangle{worker, i(0), i(1), i(2), i(3), i(4), i(5)}, nil
	case "rectangle":
		if err := need(4); err != nil {
			return nil, err
		}
		return &Rectangle{worker, i(0), i(1), i(2), i(3)}, nil
	case "ellipse":
		if err := need(5); err != nil {
			return nil, err
		}
		return &Ellipse{worker, i(0), i(1), i(2), i(3), v[4] != 0}, nil
	case "rotatedrect":
		if err := need(5); err != nil {
			return nil, err
		}
		return &RotatedRectangle{worker, i(0), i(1), i(2), i(3), i(4)}, nil
	case "quadratic":
		if err := need(7); err != nil {
			return nil, err
		}
		return &Quadratic{worker, v[0], v[1], v[2], v[3], v[4], v[5], v[6]}, nil
	case "rotatedellipse":
		if err := need(5); err != nil {
			return nil, err
		}
		return &RotatedEllipse{worker, v[0], v[1], v[2], v[3], v[4]}, nil
	case "polygon":
		if len(v) < 2 {
			return nil, fmt.Errorf("polygon: missing header")
		}
		order := i(0)
		if order < 3 || len(v) != 2+2*order {
			return nil, fmt.Errorf("polygon: bad vertex count")
		}
		xs := append([]float64(nil), v[2:2+order]...)
		ys := append([]float64(nil), v[2+order:]...)
		return &Polygon{worker, order, v[1] != 0, xs, ys}, nil
	case "cubic":
		if err := need(9); err != nil {
			return nil, err
		}
		return &Cubic{worker, v[0], v[1], v[2], v[3], v[4], v[5], v[6], v[7], v[8]}, nil
	case "icon":
		if err := need(6); err != nil {
			return nil, err
		}
		k := IconKind(i(0))
		if k < IconStar || k > IconHeart {
			return nil, fmt.Errorf("icon: unknown kind %d", k)
		}
		return &IconShape{worker, k, v[1], v[2], v[3], v[4], v[5]}, nil
	}
	return nil, fmt.Errorf("unknown shape type %q", name)
}

func ints(xs ...int) []float64 {
	out := make([]float64, len(xs))
	for i, x := range xs {
		out[i] = float64(x)
	}
	return out
}

func boolf(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

// Search runs the parallel candidate search and returns the best state found
// without adding it to the model. Pair with AddShape to apply the result.
func (model *Model) Search(t ShapeType, alpha, n, age, m int) *State {
	return model.runWorkers(t, alpha, n, age, m)
}

// AddShape adds a shape found by Search (possibly in another engine
// instance, after EncodeShape/DecodeShape) to the model.
func (model *Model) AddShape(shape Shape, alpha int) {
	model.Add(shape, alpha)
}

// SetSeed makes the model's random number generators deterministic. Parallel
// engine instances use different seeds so they explore different candidates.
func (model *Model) SetSeed(seed int64) {
	model.seed = seed
	model.reseedWorkers()
}

func (model *Model) reseedWorkers() {
	if model.seed == 0 {
		return
	}
	model.seedEpoch++
	for i, w := range model.Workers {
		w.Rnd = rand.New(rand.NewSource(model.seed*1000003 + int64(model.seedEpoch)*7919 + int64(i)))
	}
}
