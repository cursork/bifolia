package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	addr := flag.String("addr", ":8080", "listen address")
	resplit := flag.Bool("resplit", false, "re-run split detection on existing project")
	export := flag.String("export", "", "export A5 PDF to this path and exit")
	flag.Parse()

	if flag.NArg() < 1 {
		fmt.Fprintf(os.Stderr, "usage: bifolia [-addr :8080] [-resplit] [-export out.pdf] <path.pdf>\n")
		os.Exit(1)
	}
	target := flag.Arg(0)

	project, err := loadOrImport(target)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	if *resplit {
		fmt.Println("Re-detecting page edges...")
		if err := DetectContent(project); err != nil {
			fmt.Fprintf(os.Stderr, "content error: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Re-detecting page splits...")
		if err := DetectSplits(project); err != nil {
			fmt.Fprintf(os.Stderr, "split error: %v\n", err)
			os.Exit(1)
		}
		if err := project.Save(); err != nil {
			fmt.Fprintf(os.Stderr, "save error: %v\n", err)
			os.Exit(1)
		}
	}

	if *export != "" {
		fmt.Println("Exporting A5 PDF...")
		if err := ExportPDF(project, *export); err != nil {
			fmt.Fprintf(os.Stderr, "export error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	srv := NewServer(project)
	if err := srv.ListenAndServe(*addr); err != nil {
		fmt.Fprintf(os.Stderr, "server error: %v\n", err)
		os.Exit(1)
	}
}

func loadOrImport(target string) (*Project, error) {
	// If pointing at an existing .bifolia directory or project.json, load it
	if strings.HasSuffix(target, "project.json") {
		return LoadProject(filepath.Dir(target))
	}

	// Otherwise treat as a PDF path
	bifoliaDir := filepath.Join(filepath.Dir(target), ".bifolia")
	if _, err := os.Stat(filepath.Join(bifoliaDir, "project.json")); err == nil {
		fmt.Println("Loading existing project...")
		return LoadProject(bifoliaDir)
	}

	return ImportPDF(target)
}
