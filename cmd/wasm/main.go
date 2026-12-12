//go:build js && wasm

// WebAssembly entry point for the ART Studio browser engine.
//
// Two ways to drive it from JavaScript:
//
//   - Single worker: primitiveInit(...) then call primitiveStep() until done.
//   - Multi-core:    run one copy per Web Worker, all initialised with the
//     same image and settings but different seeds. Each step, every copy runs
//     primitiveSearch(share); the caller picks the lowest energy result and
//     sends it to every copy with primitiveApply(shape, alpha, ...), which keeps
//     all copies in lock-step. primitiveFinish() returns the final SVG.
package main

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"strings"
	"syscall/js"
	"time"

	"art/primitive"

	"github.com/nfnt/resize"
)

var (
	currentModel      *primitive.Model
	rawInputImage     image.Image
	currentMode       primitive.ShapeType
	currentAlpha      int
	currentRepeat     int
	totalTargetCount  int
	completedShapes   int
	currentResolution int
	pyramidEnabled    bool
	stages            []pyramidStage
	currentStageIdx   int
	startTime         time.Time
	isEngineRunning   bool
)

type pyramidStage struct {
	res   int
	limit int
}

func argInt(args []js.Value, i, def int) int {
	if len(args) > i && args[i].Type() == js.TypeNumber {
		return args[i].Int()
	}
	return def
}

// decodeDataURL decodes a base64 data URL (or bare base64) into an image.
func decodeDataURL(dataURL string) (image.Image, error) {
	if idx := strings.Index(dataURL, ","); idx != -1 {
		dataURL = dataURL[idx+1:]
	}
	rawBytes, err := base64.StdEncoding.DecodeString(dataURL)
	if err != nil {
		return nil, fmt.Errorf("base64 decode failed: %v", err)
	}
	img, _, err := image.Decode(bytes.NewReader(rawBytes))
	if err != nil {
		return nil, fmt.Errorf("image decode failed: %v", err)
	}
	return img, nil
}

func applyMaskArg(args []js.Value, i int) {
	if len(args) > i && args[i].Type() == js.TypeString && args[i].String() != "" {
		if mask, err := decodeDataURL(args[i].String()); err == nil {
			currentModel.SetUserMask(mask)
		}
	}
}

// initEngine(imageDataURL, mode, count, alpha, repeat, resolution, pyramid, palette, seed, mask)
func initEngine(this js.Value, args []js.Value) any {
	if len(args) < 1 {
		return map[string]any{"error": "missing image data"}
	}

	img, err := decodeDataURL(args[0].String())
	if err != nil {
		return map[string]any{"error": err.Error()}
	}
	rawInputImage = img

	currentMode = primitive.ShapeType(argInt(args, 1, 1))
	totalTargetCount = argInt(args, 2, 100)
	currentAlpha = argInt(args, 3, 128)
	currentRepeat = argInt(args, 4, 1)
	currentResolution = argInt(args, 5, 256)
	pyramidEnabled = true
	if len(args) > 6 && args[6].Type() == js.TypeBoolean {
		pyramidEnabled = args[6].Bool()
	}

	var palette primitive.Palette
	if len(args) > 7 && args[7].Type() == js.TypeString && args[7].String() != "" {
		palette, err = primitive.ParsePalette(args[7].String())
		if err != nil {
			return map[string]any{"error": err.Error()}
		}
	}
	seed := int64(0)
	if len(args) > 8 && args[8].Type() == js.TypeNumber {
		seed = int64(args[8].Int())
	}

	count := totalTargetCount
	res := currentResolution

	// Setup pyramid stages
	stages = nil
	currentStageIdx = 0
	var initialInput image.Image

	if pyramidEnabled && count >= 50 {
		stage0Res := res / 4
		if stage0Res < 64 {
			stage0Res = 64
		}
		stage1Res := res / 2
		if stage1Res < 96 {
			stage1Res = 96
		}
		// Pyramid split: only the first 10% of shapes use the quarter-resolution
		// image and the next 10% the half-resolution one, so 80% of shapes are fitted
		// against full detail. Measured on the sample portrait (400 triangles) this
		// gave ~5% lower error than the previous 33%/67% split.
		l0, l1 := primitive.PyramidLimits(count)
		stages = []pyramidStage{
			{res: stage0Res, limit: l0},
			{res: stage1Res, limit: l1},
			{res: res, limit: count},
		}
		initialInput = resize.Thumbnail(uint(stage0Res), uint(stage0Res), rawInputImage, resize.Bilinear)
	} else {
		initialInput = resize.Thumbnail(uint(res), uint(res), rawInputImage, resize.Bilinear)
	}

	bg := primitive.MakeColor(primitive.AverageImageColor(initialInput))

	// One Go worker per WebAssembly instance: wasm has no threads, so the
	// browser gets parallelism by running several instances in Web Workers.
	currentModel = primitive.NewModel(initialInput, bg, 1024, 1)
	if len(palette) > 0 {
		currentModel.SetPalette(palette)
	}
	if seed != 0 {
		currentModel.SetSeed(seed)
	}
	applyMaskArg(args, 9)
	completedShapes = 0
	startTime = time.Now()
	isEngineRunning = true

	bg = currentModel.Background
	return map[string]any{
		"width":  currentModel.Sw,
		"height": currentModel.Sh,
		"bg":     fmt.Sprintf("#%02x%02x%02x", bg.R, bg.G, bg.B),
		"score":  currentModel.Score,
	}
}

// prepareStep advances the resolution pyramid and annealing progress.
// It is deterministic, so parallel instances stay identical.
func prepareStep() {
	if len(stages) > 0 && currentStageIdx+1 < len(stages) && completedShapes >= stages[currentStageIdx].limit {
		currentStageIdx++
		nextRes := stages[currentStageIdx].res
		nextTarget := resize.Thumbnail(uint(nextRes), uint(nextRes), rawInputImage, resize.Bilinear)
		currentModel.SetTarget(nextTarget)
	}
	currentModel.SetProgress(float64(completedShapes) / float64(totalTargetCount))
}

// searchBudget maps the "Search Depth" slider to candidate and climb counts.
func searchBudget() (n, age int) {
	depth := currentRepeat
	if depth < 0 {
		depth = 0
	} else if depth > 5 {
		depth = 5
	}
	return 150 + depth*150, 40 + depth*30
}

func doneResult() map[string]any {
	isEngineRunning = false
	svg := currentModel.SVG()
	return map[string]any{
		"done":     true,
		"total":    completedShapes,
		"score":    currentModel.Score,
		"duration": time.Since(startTime).Seconds(),
		"fullSVG":  svg,
		"fullSvg":  svg,
	}
}

func stepResult(prevLen int, nps float64) map[string]any {
	var svgChunks []string
	for idx := prevLen; idx < len(currentModel.Shapes); idx++ {
		shape := currentModel.Shapes[idx]
		c := currentModel.Colors[idx]
		scale := currentModel.Scale
		if idx < len(currentModel.Scales) {
			scale = currentModel.Scales[idx]
		}
		attrs := fmt.Sprintf("fill=\"#%02x%02x%02x\" fill-opacity=\"%f\"", c.R, c.G, c.B, float64(c.A)/255)
		svgChunks = append(svgChunks, fmt.Sprintf("<g transform=\"scale(%f)\">%s</g>", scale, shape.SVG(attrs)))
	}
	return map[string]any{
		"done":       false,
		"frame":      completedShapes,
		"total":      totalTargetCount,
		"score":      currentModel.Score,
		"elapsed":    time.Since(startTime).Seconds(),
		"nps":        nps,
		"svgChunk":   strings.Join(svgChunks, ""),
		"stage":      currentStageIdx,
		"resolution": currentModel.Target.Bounds().Dx(),
	}
}

// stepEngine runs one full search + add in this instance (single-worker mode).
func stepEngine(this js.Value, args []js.Value) any {
	if currentModel == nil || !isEngineRunning {
		return map[string]any{"done": true}
	}
	if completedShapes >= totalTargetCount {
		return doneResult()
	}

	prepareStep()
	n, age := searchBudget()

	prevLen := len(currentModel.Shapes)
	stepStart := time.Now()
	evals := currentModel.StepParams(currentMode, currentAlpha, 0, n, age, 2)
	nps := float64(evals) / (time.Since(stepStart).Seconds() + 0.0001)
	completedShapes = len(currentModel.Shapes)

	return stepResult(prevLen, nps)
}

// searchEngine(share) finds this instance's best candidate for the next shape
// without adding it. `share` is the number of parallel instances: the random
// candidate budget is split between them, and each runs one hill climb.
func searchEngine(this js.Value, args []js.Value) any {
	if currentModel == nil || !isEngineRunning {
		return map[string]any{"done": true}
	}
	if completedShapes >= totalTargetCount {
		return map[string]any{"done": true}
	}

	share := argInt(args, 0, 1)
	if share < 1 {
		share = 1
	}
	prepareStep()
	n, age := searchBudget()
	// A lone worker runs 2 climbs of n candidates each. With several workers
	// the random-candidate budget is split between them and each runs a
	// single climb, so a step costs far less wall-clock time.
	perWorker, climbs := n, 2
	if share > 1 {
		perWorker, climbs = 2*n/share, 1
		if perWorker < 40 {
			perWorker = 40
		}
	}

	start := time.Now()
	state := currentModel.Search(currentMode, currentAlpha, perWorker, age, climbs)
	encoded, err := primitive.EncodeShape(state.Shape)
	if err != nil {
		return map[string]any{"error": err.Error()}
	}
	return map[string]any{
		"done":    false,
		"shape":   encoded,
		"alpha":   state.Alpha,
		"energy":  state.Energy(),
		"evals":   state.Worker.Counter,
		"seconds": time.Since(start).Seconds(),
	}
}

// applyEngine(shapeJSON, alpha, nps) adds a shape chosen by the coordinator.
func applyEngine(this js.Value, args []js.Value) any {
	if currentModel == nil {
		return map[string]any{"error": "engine not initialised"}
	}
	if len(args) < 2 {
		return map[string]any{"error": "missing shape"}
	}
	shape, err := primitive.DecodeShape(currentModel.Workers[0], args[0].String())
	if err != nil {
		return map[string]any{"error": err.Error()}
	}
	nps := 0.0
	if len(args) > 2 && args[2].Type() == js.TypeNumber {
		nps = args[2].Float()
	}
	prevLen := len(currentModel.Shapes)
	currentModel.AddShape(shape, args[1].Int())
	completedShapes = len(currentModel.Shapes)
	return stepResult(prevLen, nps)
}

// extendEngine(extra, mask) continues the current artwork with `extra` more
// fine-detail shapes at the current (full) resolution ("Refine" button).
func extendEngine(this js.Value, args []js.Value) any {
	if currentModel == nil {
		return map[string]any{"error": "engine not initialised"}
	}
	extra := argInt(args, 0, 50)
	if extra < 1 {
		extra = 1
	}
	stages = nil // stay at the current resolution
	totalTargetCount = completedShapes + extra
	applyMaskArg(args, 1)
	startTime = time.Now()
	isEngineRunning = true
	bg := currentModel.Background
	return map[string]any{
		"width":     currentModel.Sw,
		"height":    currentModel.Sh,
		"bg":        fmt.Sprintf("#%02x%02x%02x", bg.R, bg.G, bg.B),
		"score":     currentModel.Score,
		"continued": true,
		"start":     completedShapes,
		"total":     totalTargetCount,
	}
}

func finishEngine(this js.Value, args []js.Value) any {
	if currentModel == nil {
		return map[string]any{"done": true}
	}
	return doneResult()
}

func getSvg(this js.Value, args []js.Value) any {
	if currentModel == nil {
		return ""
	}
	return currentModel.SVG()
}

func stopEngine(this js.Value, args []js.Value) any {
	isEngineRunning = false
	return true
}

func main() {
	js.Global().Set("primitiveInit", js.FuncOf(initEngine))
	js.Global().Set("primitiveStep", js.FuncOf(stepEngine))
	js.Global().Set("primitiveSearch", js.FuncOf(searchEngine))
	js.Global().Set("primitiveApply", js.FuncOf(applyEngine))
	js.Global().Set("primitiveFinish", js.FuncOf(finishEngine))
	js.Global().Set("primitiveExtend", js.FuncOf(extendEngine))
	js.Global().Set("primitiveGetSvg", js.FuncOf(getSvg))
	js.Global().Set("primitiveStop", js.FuncOf(stopEngine))

	select {}
}
