# bifolia

A scan cleanup tool for turning manually scanned booklets into printable PDFs.

Bifolia — a bifolium is a single folded sheet forming two leaves of a booklet. Each scan captures one bifolium (two pages), and this tool splits, crops, and exports them as individual A5 pages.

## What it does

1. **Import** a scanned PDF (two pages per scan)
2. **Auto-detect** page edges and the fold/split line
3. **Review and adjust** in a browser UI — draggable content box and split line
4. **Export** cropped pages as an A5 PDF ready for printing

## Usage

```bash
# First run: imports PDF, starts web UI
bifolia ~/path/to/scanned.pdf

# Custom port
bifolia -addr :8091 ~/path/to/scanned.pdf

# Re-run auto-detection (overwrites manual edits)
bifolia -resplit ~/path/to/scanned.pdf

# Export A5 PDF
bifolia -export output.pdf ~/path/to/scanned.pdf
```

## Requirements

- Go 1.24+
- `pdftoppm` from [Poppler](https://poppler.freedesktop.org/) (`brew install poppler` on macOS, `poppler-utils` on Linux)

## Building

```bash
go build -o bifolia .
```

## How it works

- Scanned pages are rendered to PNG via `pdftoppm` and cached in a `.bifolia/` directory alongside the source PDF
- Page edges and fold lines are auto-detected from the scan images
- A browser UI (htmx) shows each scan with an adjustable content rectangle and split line
- All adjustments are saved to `.bifolia/project.json`
- Export crops each half-page, scales to fit A5, and assembles a PDF via pdfcpu

## Heritage

This is a derivative work of [ScanTailor Advanced](https://github.com/4lex4/scantailor-advanced/), rewritten in Go with a web UI. Licensed under GPL.
