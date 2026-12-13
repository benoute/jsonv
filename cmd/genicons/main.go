package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
)

// --- Constants ---

var (
	bgColor    = color.NRGBA{R: 15, G: 23, B: 42, A: 255}   // deep slate
	accentBg   = color.NRGBA{R: 30, G: 64, B: 175, A: 255}  // rich blue gradient accent
	braceColor = color.NRGBA{R: 56, G: 189, B: 248, A: 255} // sky cyan
	dotColor   = color.NRGBA{R: 250, G: 204, B: 21, A: 255} // warm gold
)

// --- Main ---

func main() {
	outDir := filepath.Join("extension", "icons")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		panic(err)
	}

	sizes := []struct {
		name string
		size int
	}{
		{"icon16.png", 16},
		{"icon48.png", 48},
		{"icon128.png", 128},
	}

	for _, s := range sizes {
		img := renderIcon(s.size)
		f, err := os.Create(filepath.Join(outDir, s.name))
		if err != nil {
			panic(err)
		}
		if err := png.Encode(f, img); err != nil {
			_ = f.Close()
			panic(err)
		}
		if err := f.Close(); err != nil {
			panic(err)
		}
	}
}

// --- Rendering ---

func renderIcon(size int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	// 4x4 supersampling for smooth anti-aliased edges at every icon size.
	const ss = 4

	for y := range size {
		for x := range size {
			var rSum, gSum, bSum, aSum float64
			for sy := range ss {
				for sx := range ss {
					u := (float64(x) + (float64(sx)+0.5)/ss) / float64(size)
					v := (float64(y) + (float64(sy)+0.5)/ss) / float64(size)
					c := samplePixel(u, v)
					rSum += float64(c.R)
					gSum += float64(c.G)
					bSum += float64(c.B)
					aSum += float64(c.A)
				}
			}
			const n = ss * ss
			img.SetNRGBA(x, y, color.NRGBA{
				R: uint8(math.Round(rSum / n)),
				G: uint8(math.Round(gSum / n)),
				B: uint8(math.Round(bSum / n)),
				A: uint8(math.Round(aSum / n)),
			})
		}
	}
	return img
}

func samplePixel(u, v float64) color.NRGBA {
	// Rounded square mask.
	if !inRoundedRect(u, v, 0.04, 0.04, 0.96, 0.96, 0.22) {
		return color.NRGBA{}
	}

	// Subtle diagonal gradient background.
	t := math.Max(0, math.Min(1, (u*0.6+v*0.4)))
	bg := color.NRGBA{
		R: uint8(float64(bgColor.R)*(1-t) + float64(accentBg.R)*t),
		G: uint8(float64(bgColor.G)*(1-t) + float64(accentBg.G)*t),
		B: uint8(float64(bgColor.B)*(1-t) + float64(accentBg.B)*t),
		A: 255,
	}

	// Center colon dots (":") between braces.
	if dist(u, v, 0.5, 0.42) < 0.055 || dist(u, v, 0.5, 0.58) < 0.055 {
		return dotColor
	}

	// Symmetric curly braces "{ }" drawn with clean stroke segments.
	if inLeftBrace(u, v) || inLeftBrace(1.0-u, v) {
		return braceColor
	}

	return bg
}

func inLeftBrace(u, v float64) bool {
	const stroke = 0.042
	// Mirror vertically around v = 0.5.
	mv := v
	if mv > 0.5 {
		mv = 1.0 - mv
	}

	// Smooth brace composed of capsule segments with rounded joins.
	// Top serif -> upper corner -> upper stem -> inward diagonal tip.
	return distToSegment(u, mv, 0.40, 0.22, 0.31, 0.22) <= stroke ||
		distToSegment(u, mv, 0.31, 0.22, 0.31, 0.41) <= stroke ||
		distToSegment(u, mv, 0.31, 0.41, 0.21, 0.50) <= stroke
}

func distToSegment(px, py, ax, ay, bx, by float64) float64 {
	dx, dy := bx-ax, by-ay
	denom := dx*dx + dy*dy
	if denom == 0 {
		return dist(px, py, ax, ay)
	}
	t := math.Max(0, math.Min(1, ((px-ax)*dx+(py-ay)*dy)/denom))
	return dist(px, py, ax+t*dx, ay+t*dy)
}

func inRoundedRect(u, v, x0, y0, x1, y1, r float64) bool {
	if u < x0 || u > x1 || v < y0 || v > y1 {
		return false
	}
	cx := math.Max(x0+r, math.Min(u, x1-r))
	cy := math.Max(y0+r, math.Min(v, y1-r))
	return dist(u, v, cx, cy) <= r
}

func dist(x1, y1, x2, y2 float64) float64 {
	return math.Hypot(x1-x2, y1-y2)
}
