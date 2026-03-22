package main

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"sort"

	"github.com/disintegration/imaging"
	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

// A5 in millimetres
const (
	a5Wmm = 148.0
	a5Hmm = 210.0
)

// ExportPDF crops each half-page from the scans, scales to fit A5,
// and assembles into a PDF.
func ExportPDF(project *Project, outputPath string) error {
	// Collect all pages with their output indices
	type pageEntry struct {
		scanIdx   int
		pageIdx   int
		outputIdx int
	}
	var pages []pageEntry
	for si, scan := range project.Scans {
		for pi, page := range scan.Pages {
			if page.Enabled {
				pages = append(pages, pageEntry{si, pi, page.OutputIndex})
			}
		}
	}
	sort.Slice(pages, func(i, j int) bool {
		return pages[i].outputIdx < pages[j].outputIdx
	})

	if len(pages) == 0 {
		return fmt.Errorf("no enabled pages to export")
	}

	// Create temp directory for cropped images
	tmpDir, err := os.MkdirTemp("", "bifolia-export-*")
	if err != nil {
		return fmt.Errorf("create temp dir: %w", err)
	}
	// defer os.RemoveAll(tmpDir) // keep for debugging
	fmt.Printf("Temp images in: %s\n", tmpDir)

	// Crop each page and save as temp PNG
	var imgPaths []string
	for i, pe := range pages {
		scan := &project.Scans[pe.scanIdx]
		page := &scan.Pages[pe.pageIdx]

		imgPath := filepath.Join(project.CacheDir(), scan.File)
		splitX := scan.Pages[0].Crop.W
		cropped, err := cropPage(imgPath, scan.Content, splitX, pe.pageIdx)
		if err != nil {
			return fmt.Errorf("crop page %s: %w", page.ID, err)
		}

		outPath := filepath.Join(tmpDir, fmt.Sprintf("page-%03d.png", i))
		if err := savePNG(cropped, outPath); err != nil {
			return fmt.Errorf("save %s: %w", page.ID, err)
		}
		imgPaths = append(imgPaths, outPath)
		fmt.Printf("  %s (output %d)\n", page.ID, pe.outputIdx)
	}

	// Remove existing output file (pdfcpu appends otherwise)
	os.Remove(outputPath)

	// Assemble into A5 PDF using pdfcpu
	fmt.Printf("Assembling %d pages into %s...\n", len(imgPaths), outputPath)
	imp, err := api.Import("form:A5, pos:c, sc:1.0, bgcol:#ffffff", types.POINTS)
	if err != nil {
		return fmt.Errorf("pdfcpu import config: %w", err)
	}
	if err := api.ImportImagesFile(imgPaths, outputPath, imp, nil); err != nil {
		return fmt.Errorf("pdfcpu import: %w", err)
	}

	fmt.Printf("Exported %d pages to %s\n", len(imgPaths), outputPath)
	return nil
}

// cropPage extracts one half-page from a scan image.
// Crops to the content rect, then takes the left or right half
// based on the page index and split position.
func cropPage(imgPath string, content Rect, splitX int, pageIdx int) (image.Image, error) {
	img, err := imaging.Open(imgPath)
	if err != nil {
		return nil, err
	}

	// Crop to content rect
	contentCrop := image.Rect(
		content.X, content.Y,
		content.X+content.W, content.Y+content.H,
	)
	cropped := imaging.Crop(img, contentCrop)

	// Split position relative to content rect
	splitRel := splitX - content.X
	if splitRel < 0 {
		splitRel = 0
	}

	bounds := cropped.Bounds()
	var halfRect image.Rectangle
	if pageIdx == 0 {
		// Left page: from content left to split
		halfRect = image.Rect(0, 0, splitRel, bounds.Dy())
	} else {
		// Right page: from split to content right
		halfRect = image.Rect(splitRel, 0, bounds.Dx(), bounds.Dy())
	}

	return imaging.Crop(cropped, halfRect), nil
}

func savePNG(img image.Image, path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}
