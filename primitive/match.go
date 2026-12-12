package primitive

// MatchPercent converts a model score (normalised RMSE, 0 = identical) into the
// "Match %" shown in the web studio. It is a display scale, not a standard
// metric: 100 * (1 - 1.8 * RMSE).
func MatchPercent(score float64) float64 {
	return (1 - score*1.8) * 100
}

// PyramidLimits returns how many shapes are placed on the quarter- and
// half-resolution images before switching to full resolution. Normally
// 10% / 20% of the run (chosen by benchmark, see cmd/wasm/main.go), but
// capped so very long runs (Max Detail) don't waste thousands of shapes on
// blurry copies of the image.
func PyramidLimits(count int) (stage0, stage1 int) {
	stage0 = count * 10 / 100
	if stage0 > 150 {
		stage0 = 150
	}
	stage1 = count * 20 / 100
	if stage1 > 300 {
		stage1 = 300
	}
	return stage0, stage1
}
