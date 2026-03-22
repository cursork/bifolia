package main

import (
	"fmt"
	"image/jpeg"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/disintegration/imaging"
)

func ImportPDF(pdfPath string) (*Project, error) {
	if _, err := exec.LookPath("pdftoppm"); err != nil {
		return nil, fmt.Errorf("pdftoppm not found: install poppler (brew install poppler)")
	}

	absPDF, err := filepath.Abs(pdfPath)
	if err != nil {
		return nil, fmt.Errorf("resolve path: %w", err)
	}

	bifoliaDir := filepath.Join(filepath.Dir(absPDF), ".bifolia")
	cacheDir := filepath.Join(bifoliaDir, "cache")
	if err := os.MkdirAll(cacheDir, 0755); err != nil {
		return nil, fmt.Errorf("create cache dir: %w", err)
	}

	// Render PDF pages to PNG at 150 DPI
	prefix := filepath.Join(cacheDir, "page")
	cmd := exec.Command("pdftoppm", "-png", "-r", "150", absPDF, prefix)
	cmd.Stderr = os.Stderr
	fmt.Println("Rendering PDF pages...")
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("pdftoppm: %w", err)
	}

	// Find rendered pages
	pages, err := filepath.Glob(filepath.Join(cacheDir, "page-*.png"))
	if err != nil {
		return nil, fmt.Errorf("glob pages: %w", err)
	}
	if len(pages) == 0 {
		return nil, fmt.Errorf("no pages rendered from %s", pdfPath)
	}
	sort.Strings(pages)

	// Generate thumbnails and build scan list
	fmt.Printf("Generating thumbnails for %d pages...\n", len(pages))
	scans := make([]Scan, 0, len(pages))
	for i, pagePath := range pages {
		pageFile := filepath.Base(pagePath)
		thumbFile := strings.Replace(pageFile, "page-", "thumb-", 1)
		thumbFile = strings.Replace(thumbFile, ".png", ".jpg", 1)
		thumbPath := filepath.Join(cacheDir, thumbFile)

		if err := generateThumbnail(pagePath, thumbPath); err != nil {
			return nil, fmt.Errorf("thumbnail for %s: %w", pageFile, err)
		}

		scans = append(scans, Scan{
			ID:    fmt.Sprintf("scan-%02d", i+1),
			File:  pageFile,
			Thumb: thumbFile,
			Pages: []Page{},
		})
	}

	p := &Project{
		Version: 1,
		Source:  absPDF,
		Scans:  scans,
		dir:    bifoliaDir,
	}
	if err := p.Save(); err != nil {
		return nil, fmt.Errorf("save project: %w", err)
	}

	fmt.Printf("Imported %d scans from %s\n", len(scans), filepath.Base(pdfPath))

	// Auto-detect page edges and splits
	fmt.Println("Detecting page edges...")
	if err := DetectContent(p); err != nil {
		return nil, fmt.Errorf("detect content: %w", err)
	}
	fmt.Println("Detecting page splits...")
	if err := DetectSplits(p); err != nil {
		return nil, fmt.Errorf("detect splits: %w", err)
	}
	if err := p.Save(); err != nil {
		return nil, fmt.Errorf("save project after detection: %w", err)
	}

	return p, nil
}

func generateThumbnail(srcPath, dstPath string) error {
	img, err := imaging.Open(srcPath)
	if err != nil {
		return err
	}
	thumb := imaging.Resize(img, 250, 0, imaging.Lanczos)
	out, err := os.Create(dstPath)
	if err != nil {
		return err
	}
	defer out.Close()
	return jpeg.Encode(out, thumb, &jpeg.Options{Quality: 85})
}
