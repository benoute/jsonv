package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
)

// --- Types ---

type vec2 struct {
	x, y float64
}

// --- Constants ---

var amberColor = color.NRGBA{R: 217, G: 119, B: 6, A: 255} // #d97706

// Pre-sampled half-brace polyline (upper half of left brace '{', mirrored vertically).
var leftBraceUpper = buildLeftBraceUpper()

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

// --- Geometry ---

func buildLeftBraceUpper() []vec2 {
	// Upper half of a classic typographic curly brace '{', sized generously
	// for a transparent-background icon with no enclosing tile.
	c1 := sampleCubic(
		vec2{0.375, 0.125},
		vec2{0.255, 0.125},
		vec2{0.240, 0.175},
		vec2{0.240, 0.295},
		24,
	)
	c2 := sampleCubic(
		vec2{0.240, 0.295},
		vec2{0.240, 0.425},
		vec2{0.215, 0.492},
		vec2{0.105, 0.500},
		24,
	)
	return append(c1, c2[1:]...)
}

func sampleCubic(p0, p1, p2, p3 vec2, steps int) []vec2 {
	pts := make([]vec2, steps+1)
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		u := 1 - t
		pts[i] = vec2{
			x: u*u*u*p0.x + 3*u*u*t*p1.x + 3*u*t*t*p2.x + t*t*t*p3.x,
			y: u*u*u*p0.y + 3*u*u*t*p1.y + 3*u*t*t*p2.y + t*t*t*p3.y,
		}
	}
	return pts
}

func distToPolyline(px, py float64, pts []vec2) float64 {
	best := math.Inf(1)
	for i := 0; i < len(pts)-1; i++ {
		d := distToSegment(px, py, pts[i].x, pts[i].y, pts[i+1].x, pts[i+1].y)
		if d < best {
			best = d
		}
	}
	return best
}

// --- Rendering ---

func renderIcon(size int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	// 6x6 supersampling yields smooth anti-aliased curves on transparent backgrounds.
	const ss = 6

	stroke := 0.044
	if size <= 16 {
		stroke = 0.054
	}

	for y := range size {
		for x := range size {
			var rSum, gSum, bSum, aSum float64
			for sy := range ss {
				for sx := range ss {
					u := (float64(x) + (float64(sx)+0.5)/ss) / float64(size)
					v := (float64(y) + (float64(sy)+0.5)/ss) / float64(size)
					c := samplePixel(u, v, stroke)
					a := float64(c.A) / 255.0
					rSum += float64(c.R) * a
					gSum += float64(c.G) * a
					bSum += float64(c.B) * a
					aSum += a
				}
			}
			const n = ss * ss
			aAvg := aSum / n
			if aAvg <= 0 {
				continue
			}
			img.SetNRGBA(x, y, color.NRGBA{
				R: clampByte(rSum / aSum),
				G: clampByte(gSum / aSum),
				B: clampByte(bSum / aSum),
				A: clampByte(aAvg * 255.0),
			})
		}
	}
	return img
}

func samplePixel(u, v, stroke float64) color.NRGBA {
	braceDist := min(braceDistance(u, v), braceDistance(1.0-u, v))
	dotDist := min(dist(u, v, 0.5, 0.405)-0.052, dist(u, v, 0.5, 0.595)-0.052)

	// Render braces and center colon dots in solid deep amber.
	if braceDist <= stroke || dotDist <= 0 {
		return amberColor
	}

	// Subtle soft drop shadow beneath glyphs for legibility on both light and dark toolbars.
	shadowBrace := min(braceDistance(u, v-0.022), braceDistance(1.0-u, v-0.022)) - stroke
	shadowDot := min(dist(u, v-0.022, 0.5, 0.405)-0.052, dist(u, v-0.022, 0.5, 0.595)-0.052)
	shDist := min(shadowBrace, shadowDot)
	if shDist < 0.032 {
		sh := clamp01(1.0 - math.Max(0, shDist)/0.032)
		return color.NRGBA{R: 20, G: 12, B: 4, A: clampByte(sh * sh * 72)}
	}

	return color.NRGBA{}
}

func braceDistance(u, v float64) float64 {
	mv := v
	if mv > 0.5 {
		mv = 1.0 - mv
	}
	return distToPolyline(u, mv, leftBraceUpper)
}

func distToSegment(px, py, ax, ay, bx, by float64) float64 {
	dx, dy := bx-ax, by-ay
	denom := dx*dx + dy*dy
	if denom == 0 {
		return dist(px, py, ax, ay)
	}
	t := clamp01(((px-ax)*dx + (py-ay)*dy) / denom)
	return dist(px, py, ax+t*dx, ay+t*dy)
}

func dist(x1, y1, x2, y2 float64) float64 {
	return math.Hypot(x1-x2, y1-y2)
}

func clamp01(v float64) float64 {
	return math.Max(0, math.Min(1, v))
}

func clampByte(v float64) uint8 {
	if v <= 0 {
		return 0
	}
	if v >= 255 {
		return 255
	}
	return uint8(math.Round(v))
}
