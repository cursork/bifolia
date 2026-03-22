package main

import (
	"fmt"
	"math"

	"github.com/disintegration/imaging"
)

// DetectSplits runs page split detection on all scans in the project.
func DetectSplits(project *Project) error {
	for i := range project.Scans {
		scan := &project.Scans[i]
		imgPath := project.CacheDir() + "/" + scan.File
		splitX, err := detectSplit(imgPath)
		if err != nil {
			return fmt.Errorf("split %s: %w", scan.ID, err)
		}

		img, err := imaging.Open(imgPath)
		if err != nil {
			return fmt.Errorf("open %s: %w", scan.ID, err)
		}
		bounds := img.Bounds()
		w, h := bounds.Dx(), bounds.Dy()

		scan.Pages = []Page{
			{
				ID:          scan.ID + "-left",
				Crop:        Rect{X: 0, Y: 0, W: splitX, H: h},
				Rotation:    0,
				Enabled:     true,
				OutputIndex: i*2 + 1,
			},
			{
				ID:          scan.ID + "-right",
				Crop:        Rect{X: splitX, Y: 0, W: w - splitX, H: h},
				Rotation:    0,
				Enabled:     true,
				OutputIndex: i*2 + 2,
			},
		}
		fmt.Printf("  %s: split at x=%d (width=%d)\n", scan.ID, splitX, w)
	}
	return nil
}

// detectSplit finds the fold line in a two-page scan.
//
// Strategy: aggressively downsample the image so text becomes gray wash
// but the fold shadow (a full-height vertical feature) survives as a
// distinct brightness dip. Then find the darkest column near center.
//
// We collapse the image to a single horizontal brightness profile by
// averaging each column, which makes horizontal features (text lines)
// cancel out while vertical features (fold) accumulate.
func detectSplit(imgPath string) (int, error) {
	img, err := imaging.Open(imgPath)
	if err != nil {
		return 0, err
	}
	bounds := img.Bounds()
	origW := bounds.Dx()

	// Aggressively blur: resize to 200px wide using Lanczos.
	// At 200px, each column represents ~10 original columns.
	// Text (small, scattered) blurs into uniform gray.
	// Fold shadow (tall, continuous) stays visible as a brightness dip.
	const profileW = 200
	small := imaging.Resize(img, profileW, 0, imaging.Lanczos)
	small = imaging.Grayscale(small)
	sb := small.Bounds()
	sh := sb.Dy()

	// Compute mean brightness per column
	profile := make([]float64, profileW)
	for x := 0; x < profileW; x++ {
		var sum float64
		for y := 0; y < sh; y++ {
			r, _, _, _ := small.At(x+sb.Min.X, y+sb.Min.Y).RGBA()
			sum += float64(r >> 8)
		}
		profile[x] = sum / float64(sh)
	}

	// Smooth to remove remaining noise
	smoothed := smoothProfile(profile, 5)

	// Search center region for the brightest band (fold/spine gap).
	// The fold creates a white gap between the two page edges.
	searchStart := profileW * 35 / 100
	searchEnd := profileW * 65 / 100

	bestX := profileW / 2
	bestVal := 0.0
	for x := searchStart; x < searchEnd; x++ {
		if smoothed[x] > bestVal {
			bestVal = smoothed[x]
			bestX = x
		}
	}

	// Scale back to original coordinates
	splitX := int(math.Round(float64(bestX) * float64(origW) / float64(profileW)))
	return splitX, nil
}

// smoothProfile applies a box filter (moving average).
func smoothProfile(data []float64, radius int) []float64 {
	if radius < 1 {
		radius = 1
	}
	n := len(data)
	out := make([]float64, n)
	for i := 0; i < n; i++ {
		lo := i - radius
		if lo < 0 {
			lo = 0
		}
		hi := i + radius
		if hi >= n {
			hi = n - 1
		}
		var sum float64
		for j := lo; j <= hi; j++ {
			sum += data[j]
		}
		out[i] = sum / float64(hi-lo+1)
	}
	return out
}
