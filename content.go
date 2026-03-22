package main

import (
	"fmt"

	"github.com/disintegration/imaging"
)

// DetectContent finds the page boundaries in each scan by detecting the
// edge shadows where the book meets the scanner glass.
func DetectContent(project *Project) error {
	for i := range project.Scans {
		scan := &project.Scans[i]
		imgPath := project.CacheDir() + "/" + scan.File
		rect, err := detectPageEdges(imgPath)
		if err != nil {
			return fmt.Errorf("content %s: %w", scan.ID, err)
		}
		scan.Content = rect
		fmt.Printf("  %s: content x=%d,y=%d %dx%d\n", scan.ID, rect.X, rect.Y, rect.W, rect.H)
	}
	return nil
}

func detectPageEdges(imgPath string) (Rect, error) {
	img, err := imaging.Open(imgPath)
	if err != nil {
		return Rect{}, err
	}
	gray := imaging.Grayscale(img)
	bounds := gray.Bounds()
	w, h := bounds.Dx(), bounds.Dy()

	pixels := make([][]uint8, h)
	for y := 0; y < h; y++ {
		pixels[y] = make([]uint8, w)
		for x := 0; x < w; x++ {
			r, _, _, _ := gray.At(x+bounds.Min.X, y+bounds.Min.Y).RGBA()
			pixels[y][x] = uint8(r >> 8)
		}
	}

	// Column min brightness (darkest pixel per column)
	colMin := make([]int, w)
	for x := 0; x < w; x++ {
		minV := 255
		for y := 0; y < h; y++ {
			if int(pixels[y][x]) < minV {
				minV = int(pixels[y][x])
			}
		}
		colMin[x] = minV
	}

	// Row min brightness — only in the outer edge strips to avoid
	// text content in the middle confusing the signal
	edgeCols := w / 10
	if edgeCols < 20 {
		edgeCols = 20
	}
	rowMin := make([]int, h)
	for y := 0; y < h; y++ {
		minV := 255
		for x := 0; x < edgeCols; x++ {
			if int(pixels[y][x]) < minV {
				minV = int(pixels[y][x])
			}
		}
		for x := w - edgeCols; x < w; x++ {
			if int(pixels[y][x]) < minV {
				minV = int(pixels[y][x])
			}
		}
		rowMin[y] = minV
	}

	// Find page edges: scan from outside inward, looking for the first
	// run of 10+ columns/rows where min brightness > threshold.
	// The page surface is bright; the edge shadow is dark.
	const threshold = 80
	const sustain = 10

	left := findPageEdge(colMin, 0, len(colMin), 1, threshold, sustain)
	right := findPageEdge(colMin, len(colMin)-1, -1, -1, threshold, sustain)
	top := findPageEdge(rowMin, 0, len(rowMin), 1, threshold, sustain)
	bottom := findPageEdge(rowMin, len(rowMin)-1, -1, -1, threshold, sustain)

	// Sanity: page edges can't be more than 25% from image border.
	// Book pages always fill most of the scanner area.
	maxMargin := w / 4
	if left > maxMargin {
		left = w / 50
	}
	if w-right > maxMargin {
		right = w - w/50
	}
	maxMarginV := h / 4
	if top > maxMarginV {
		top = h / 50
	}
	if h-bottom > maxMarginV {
		bottom = h - h/50
	}

	return Rect{X: left, Y: top, W: right - left, H: bottom - top}, nil
}

// findPageEdge scans from start toward end, returning the position where
// sustained brightness (min > threshold for sustain consecutive entries) begins.
func findPageEdge(profile []int, start, end, inc, threshold, sustain int) int {
	count := 0
	first := start

	for i := start; i != end; i += inc {
		if i < 0 || i >= len(profile) {
			break
		}
		if profile[i] >= threshold {
			if count == 0 {
				first = i
			}
			count++
			if count >= sustain {
				return first
			}
		} else {
			count = 0
		}
	}
	if count > 0 {
		return first
	}
	return start
}
