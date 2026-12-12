# ART — Autonomous Geometric Vector Art Engine

[![Live Web App](https://img.shields.io/badge/Live%20Demo-Try%20ART%20Studio%20Online-00C853?style=for-the-badge&logo=googlechrome&logoColor=white)](https://raghava00001.github.io/ART/)

[![CI](https://github.com/Raghava00001/ART/actions/workflows/ci.yml/badge.svg)](https://github.com/Raghava00001/ART/actions)
[![GitHub Pages](https://github.com/Raghava00001/ART/actions/workflows/deploy-pages.yml/badge.svg)](https://raghava00001.github.io/ART/)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE.md)
[![Security: Hardened](https://img.shields.io/badge/Security-Hardened-success.svg)](SECURITY.md)
[![Tech Stack](https://img.shields.io/badge/Architecture-Tech%20Stack%20Deep%20Dive-8A2BE2.svg)](TECH_STACK.md)
[![Go Version](https://img.shields.io/badge/Go-1.26%2B-00ADD8?logo=go)](go.mod)
[![Docker](https://img.shields.io/badge/Docker-Ready-2496ED?logo=docker&logoColor=white)](Dockerfile)

**ART** is a high-performance vector synthesis engine that transforms raster images into beautiful geometric artwork and calligraphic strokes using hill-climbing stochastic optimization.

It pairs a multi-core Go simulation engine with an interactive, glassmorphic dark-mode web atelier that streams vector artwork in real-time.

> ### 🎨 Try ART Studio Online Now!
> **Experience the live interactive web studio directly in your browser:**  
> 👉 **[https://raghava00001.github.io/ART/](https://raghava00001.github.io/ART/)**  
> *Zero install required. Powered by the Go Primitive engine compiled to WebAssembly (Wasm) running at native speeds in a background Web Worker, with client-side hill-climbing optimization. Drag & drop any photo or click "Load Sample Reference" to watch vector art synthesize live!*

---

## Visual Gallery (Sample Outputs)

Here are examples of artwork synthesized directly by the ART engine from sample reference photos:

| Reference Photo | Synthesized Artwork | Mode & Details |
|:---:|:---:|:---|
| <img src="examples/monalisa.png" width="200" alt="Mona Lisa reference"/> | <img src="assets/monalisa_triangles.png" width="200" alt="Mona Lisa Triangles"/> | **Mode 1: Geometric Triangles**<br>120 primitives with sharp planar facets capturing lighting and facial contours. |
| <img src="examples/owl.png" width="200" alt="Owl reference"/> | <img src="assets/owl_beziers.png" width="200" alt="Owl Beziers"/> | **Mode 6: Variable Béziers**<br>120 calligraphic brush strokes with dynamic 0.5–16px width variation. |
| <img src="examples/pyramids.png" width="200" alt="Pyramids reference"/> | <img src="assets/pyramids_cubics.png" width="200" alt="Pyramids Cubics"/> | **Mode 9: Cubic Bézier Splines**<br>120 4-point cubic curves capturing flowing silhouettes and natural horizons. |
| <img src="examples/owl.png" width="200" alt="Owl reference"/> | <img src="assets/owl_hearts.png" width="200" alt="Owl Hearts"/> | **Mode 12: Hearts** *(new)*<br>200 hearts from the new shape pack, rotated and scaled by the optimizer. |

---

## New in v2.2: the art now matches what you see

![Reference, v2.1 and v2.2 at 1500 triangles](assets/detail_fix_comparison.jpg)
*Reference · v2.1 · v2.2, same 1500 triangles on the same grid.*

A full audit against Michael Fogleman's original engine found why fine detail (eyes, lips, jewellery) never came through. **The engine was optimising a different picture from the one it displayed:**

- **Triangles and rotated rectangles were filled about a pixel too fat.** The original rasterizer counted both end pixels of every row (plus whole top and bottom rows), so small shapes covered much more area in the engine than on screen. A new exact rasterizer samples pixel centres on the same grid the SVG uses, at the same speed.
- **Everything was drawn half a pixel off** (`translate(0.5 0.5)`), and ellipses were centred half a pixel away from where they were scored. All 13 shape types now line up with their rendering (checked by a test).
- **The multi-scale pyramid stretched the canvas pixels** when switching to a finer resolution, so later shapes were fitted against a blurry picture. It now redraws the vector shapes at the new resolution.
- **Bézier strokes were exported 4× too thin** in PNG and 4K prints (`gg` line widths ignore the zoom).
- **The edge detector read a wrong pixel** in its vertical gradient, so horizontal edges (eyelids, lips) were under-weighted.

Measured on the real rendered output (not the engine's own score):

| Sample portrait | Error before → after | Face structure (SSIM) | Time |
|:---|:---|:---|:---|
| 400 triangles | 0.0737 → **0.0692** | 0.54 → **0.60** | 1.5 s → **0.8 s** |
| Combo, opacity 255, 600 shapes | 0.0693 → **0.0670** | 0.57 → **0.62** | 3.3 s → **2.4 s** |
| 1500 triangles | 0.0662 → **0.0605** | 0.61 → **0.72** | 3.2 s → **2.4 s** |

It is also **faster**: scoring a candidate shape now takes two passes over its pixels instead of four (bit-identical result, +17–29% throughput), and an unused per-shape heatmap clear was removed. In the browser, the default 400-shape portrait takes **3.2 s** (was 6.3 s) and Ultra (1500 shapes) **12 s** (was 25 s).

The **Match %** is now honest. The old engine measured itself on that blurry, misaligned canvas and overstated its score, so similar-looking numbers now mean a visibly better picture.

**Studio UI:**
- A **Detail** control (Sketch · Balanced · Detailed · Ultra) picks the shape count, grid and search depth that measured fastest for each quality level, with a time estimate re-measured on your device after every run.
- Opacity, depth, grid and pyramid moved into **Advanced settings**, with live warnings such as "768px is more than 600 shapes can use: about 4× slower, not sharper. *Use 384px*".
- The metrics bar no longer wraps the shape counter and the export buttons scroll instead of overflowing.
- `primitive.wasm` is now version-tagged, so browsers never mix a cached old engine with a new page.

**Max Detail** (desktop app, `art -gui`): keeps adding shapes until a target match is reached. In the CLI, use `-target 97 -n 40000`.

## New in v2.1

- **Multi-core browser engine**: the live web app now runs one copy of the Go WebAssembly engine per spare CPU core. Every step, all copies search in parallel and the best shape wins, then it's applied to every copy so they stay identical. On an 8-core laptop a 220-shape portrait went from **5.3 s to 1.9 s** at the same quality.
- **Palette mode**: lock the artwork to a set of colors (Sunset, Neon, Pastel, Retro, Ocean, Mono, 6 colors picked *From Image* with k-means, or your own hex list). For each shape the engine picks the palette color with the lowest error; because the error is quadratic in the color, the nearest palette color to the ideal color is the exact best choice.
- **Shape pack**: three new primitives, **Stars**, **Hexagons** and **Hearts** (modes 10–12), in the web app, the server and the CLI.
- **Video timelapse export**: one click records the artwork being built as an MP4 (or WebM where MP4 isn't supported), 1080px, ready for Instagram or LinkedIn.
- **Precision moves**: half of all hill-climbing mutations are now small nudges (0.15× a normal move), so vertices and edges settle exactly on image contours. Measured on the sample portrait, this cuts the final error by about 3–4% at the same number of shapes (triangles 89.6% → 90.0% match), for every shape type.
- **More detail by default**: 80% of shapes are now fitted against the full-resolution image (the multi-scale pyramid uses only 10% / 10% for its coarse stages, down from 33% / 33%), and late shapes may shrink further for fine features. The web studio defaults to 400 shapes (slider up to 1500), presets were scaled up, and an Ultra level draws 1500 triangles on a 512px grid. On the sample portrait the default result went from 89.6% to 91.4% match (RMSE 0.0578 → 0.0480), and Ultra Detail reaches 93.2% in about 25 s on an 8-core laptop.
- **Refine and Focus Brush in the browser**: "+100 Detail Shapes" now continues the current artwork in the WebAssembly engine instead of starting over, and the focus brush mask is honoured there too.

## What We Built: Key Innovations & Enhancements

Compared to traditional primitive art generators, ART v2.0 introduces the following breakthroughs:

1. **Residual-Weighted Importance Sampling (CDF Error Maps)**:
   - *Problem*: Traditional generators randomly pick positions uniformly across an entire image, wasting 70%+ of compute cycles testing shapes on flat backgrounds.
   - *Our Solution*: We compute pixel-wise squared error $\Delta = |T - C|^2$ and build a 2D cumulative distribution function (CDF). Shapes spawn preferentially in high-error regions (facial contours, fine edges, and delicate textures).

2. **Calligraphic Bézier & Cubic Spline Engine**:
   - **Mode 6 (Variable Béziers)**: Quadratic curves with dynamic stroke widths (0.5–16px) for painterly brushwork.
   - **Mode 9 (Cubic Béziers)**: 4-control-point cubic curves ($P_0, P_1, P_2, P_3$) that naturally accommodate inflection points (S-curves) essential for hair, drapery, and flowing silhouettes.

3. **Coarse-to-Fine Multi-Resolution Annealing Pyramid**:
   - Accelerates macro composition at 64px before progressively shifting to 128px and 384px. Base color planes are established rapidly before compute is spent on micro-details.

4. **Zero-Dependency Single-Binary Architecture (`//go:embed`)**:
   - The entire web GUI, CSS stylesheets, client scripts, and sample portraits are embedded directly into the Go executable via Go's `embed.FS`. The resulting binary can be moved to any folder or machine and works instantly with zero external dependencies.

5. **Defense-in-Depth Upload Security**:
   - Decompression bomb mitigation via `image.DecodeConfig` (stops 50,000×50,000 px pixel bomb DoS attacks).
   - Magic-byte MIME sniffing (`http.DetectContentType`) rejecting malicious scripts and executable binaries.
   - Strict 20MB request body caps (`http.MaxBytesReader`) and zero permanent disk residue (`r.MultipartForm.RemoveAll()`).
   - Security headers: `X-Content-Type-Options: nosniff`, `X-Frame-Options: SAMEORIGIN`, and strict `Content-Security-Policy`. (See [SECURITY.md](SECURITY.md)).

6. **Interactive Glassmorphic Web Atelier (SSE Real-Time Streaming)**:
   - Live 60fps Server-Sent Events (SSE) streaming updates vector paths into the browser DOM in real time.
   - Interactive A/B split wipe divider, focal priority brush, live color palette extraction, and instant SVG/PNG/4K master exports.

7. **100% Passing Multi-OS Test Suite & GitHub CI**:
   - Unit tests covering scanline rasterizers, model convergence, multi-resolution retargeting, web endpoints, and upload security.
   - Automated GitHub Actions CI workflow running across **Ubuntu, macOS, and Windows**.

---

## Architecture Overview

```text
  ┌─────────────────────────────────────────────────────────┐
  │                    Input Reference                      │
  └───────────────────────────┬─────────────────────────────┘
                              │
               ┌──────────────▼──────────────┐
               │ Multi-Resolution Pyramid    │
               │ (64px ➔ 128px ➔ 256/384px)  │
               └──────────────┬──────────────┘
                              │
       ┌──────────────────────▼──────────────────────┐
       │ Residual-Weighted Importance Map (CDF)       │
       │ + Edge Saliency Guidance                    │
       └──────────────────────┬──────────────────────┘
                              │
               ┌──────────────▼──────────────┐
               │ Concurrent Workers (Hill-   │
               │ Climbing Stochastic Search) │
               └──────────────┬──────────────┘
                              │
       ┌──────────────────────▼──────────────────────┐
       │ Primitives (Triangles, Beziers, Cubics...)  │
       └──────────────────────┬──────────────────────┘
                              │
       ┌──────────────────────▼──────────────────────┐
       │ Outputs: SVG Vector / PNG Raster / GIF /    │
       │ Real-Time SSE Web Studio Stream             │
       └─────────────────────────────────────────────┘
```

For an in-depth breakdown of technology decisions, see [TECH_STACK.md](TECH_STACK.md).

---

## Live Cloud Deployment & Docker

You can run ART as a container or deploy it live to the cloud with zero setup:

### Deploy to Render (Free)
1. Fork or push this repository to your GitHub account: `https://github.com/Raghava00001/ART`.
2. Go to [Render.com](https://render.com) and click **New > Web Service**.
3. Select your repository `Raghava00001/ART`.
4. Render will automatically detect [`Dockerfile`](Dockerfile) and [`render.yaml`](render.yaml) and deploy your web studio live!

### Run Locally with Docker

```bash
# Build Docker image
docker build -t art-studio .

# Run container on port 8080
docker run -p 8080:8080 art-studio
```

Then visit `http://localhost:8080` in your web browser.

---

## Local Installation & Build

Build the single self-contained native executable using standard Go:

```bash
go build -v -o art.exe .
```

*Note: On Linux and macOS, the binary is compiled with `go build -v -o art .`.*

### Run Tests

Run the complete multi-package test suite:

```bash
go test -v ./...
```

---

## Usage

### 1. Interactive Web Studio

Launch the built-in browser studio:

```bash
art -gui -port 8080
```

Open `http://localhost:8080` in any web browser:
- **Drag & Drop** any photo or click the sample portrait to load instantly.
- **Select Primitives**: Choose from 13 geometric, calligraphic and icon modes (stars, hexagons, hearts).
- **Color Palette**: Restrict the artwork to a preset, image-derived or custom palette.
- **Priority Brush**: Paint over focal areas (eyes, mouth, signature lines) to concentrate detail.
- **A/B Split Wipe**: Slide the interactive divider to inspect raster vs. vector accuracy.
- **Export**: Download crisp scalable SVG vectors, transparent PNGs, upscaled 4K master prints, or an MP4/WebM video timelapse.

#### Web Studio Keyboard Shortcuts

| Shortcut | Action |
|:---|:---|
| <kbd>Enter</kbd> | Start / Stop synthesis |
| <kbd>Shift</kbd> + <kbd>Enter</kbd> | Continue / Refine current artwork |
| <kbd>Space</kbd> | Toggle Split Wipe / Vector Only view |
| <kbd>B</kbd> | Toggle Focal Priority Brush |
| <kbd>W</kbd> | Toggle Wireframe outline mode |
| <kbd>H</kbd> | Toggle Heatmap error visualization |
| <kbd>C</kbd> | Copy SVG markup to clipboard |
| <kbd>R</kbd> | Reload default reference artwork |
| <kbd>+</kbd> / <kbd>-</kbd> / <kbd>0</kbd> | Zoom In / Out / Fit to Canvas |
| <kbd>1</kbd>–<kbd>9</kbd>, <kbd>0</kbd> | Quick-switch primitive modes |
| <kbd>?</kbd> | Open Shortcuts modal dialog |

---

### 2. Command Line Interface (CLI)

```bash
art -i input.jpg -o output.png -n 150 -m 1 -r 256 -pyramid
```

To generate both a vector SVG and a high-resolution PNG simultaneously:

```bash
art -i input.jpg -o output.svg -o output.png -n 200 -m 9 -s 2048 -pyramid

# Hearts in a retro palette
art -i input.jpg -o hearts.png -n 250 -m 12 -palette "#264653,#2a9d8f,#e9c46a,#f4a261,#e76f51,#f1faee"
```

#### CLI Options Reference

| Flag | Default | Description |
|:---|:---|:---|
| `-i` | *(required)* | Path to input image |
| `-o` | *(required)* | Path to output image (`.png`, `.jpg`, `.svg`, `.gif`, can be repeated) |
| `-n` | *(required)* | Total number of primitives to generate |
| `-m` | `1` | Primitive mode (see table below) |
| `-pyramid` | `false` | Enable coarse-to-fine multi-resolution pyramid |
| `-gui` | `false` | Launch interactive web GUI studio |
| `-port` | `8080` | Web GUI server port |
| `-r` | `256` | Simulation resolution (higher values capture finer detail) |
| `-s` | `1024` | Output image render size |
| `-a` | `128` | Alpha opacity (0–255; `0` enables automatic per-shape alpha) |
| `-rep` | `0` | Extra shape refinement steps per iteration |
| `-nth` | `1` | Save every Nth frame when `%d` is in the output path |
| `-bg` | `""` | Background color hex (defaults to average image color) |
| `-target` | `0` | Stop early once the match reaches this percent (e.g. `97`); `-n` is then the maximum |
| `-palette` | `""` | Restrict colors to a palette, e.g. `"#264653,#2a9d8f,#e9c46a,#f4a261,#e76f51"` |
| `-j` | `0` | Number of parallel worker threads (default uses all CPU cores) |
| `-v` | `false` | Verbose progress logging |
| `-vv` | `false` | Extra verbose debugging output |

---

## Primitive Modes

| Mode | Shape Type | Description |
|:---:|:---|:---|
| **0** | Combo All | Dynamically mixes all available shapes |
| **1** | Triangles | Sharp geometric facets; ideal for low-poly portraits & architecture |
| **2** | Rectangles | Axis-aligned bounding boxes |
| **3** | Ellipses | Smooth elliptical splats |
| **4** | Circles | Circular pointillism / bokeh style |
| **5** | Rotated Rectangles | Oriented rectangular strokes |
| **6** | Variable Béziers | Quadratic curves with mutable 0.5–16px width for brushwork |
| **7** | Rotated Ellipses | Tilted ellipses capturing organic curvature |
| **8** | Polygons | Convex 4-sided polygonal shards |
| **9** | Cubic Béziers | 4-point cubic spline curves with calligraphic width for hair and contours |
| **10** | Stars | Rotatable five-pointed stars with a mutable inner radius |
| **11** | Hexagons | Rotatable regular hexagons, a honeycomb / mosaic look |
| **12** | Hearts | Near-upright hearts for playful portraits |

---

## Output Formats

- **Vector SVG (`.svg`)**: Clean, scalable, lossless vector artwork with grouped scale layers.
- **Raster Image (`.png` / `.jpg`)**: Crisp high-resolution raster output up to 7680px (8K).
- **Frame Sequence (`frame_%04d.png`)**: Save progressive evolution frame by frame.
- **Animated GIF (`.gif`)**: Generate animated timelapses illustrating generation from scratch.

---

## Contributing

Contributions, bug reports, and suggestions are welcome!
1. Fork the repository.
2. Create your feature branch (`git checkout -b feature/my-feature`).
3. Ensure all tests pass: `go test -v ./...`.
4. Commit your changes (`git commit -am 'Add new feature'`).
5. Push to the branch (`git push origin feature/my-feature`).
6. Open a Pull Request.

---

## License & Attribution

This project is licensed under the [MIT License](LICENSE.md).  
Core concept and scanline rasterizer inspired by [Michael Fogleman](https://github.com/fogleman/primitive).
