package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"image"
	_ "image/png"
	"io/fs"
	"net/http"
	"os"
	"strconv"
)

//go:embed static
var staticFS embed.FS

var scansTmpl = template.Must(template.New("scans").Parse(`
{{range .}}<div class="thumb {{if .HasPages}}has-split{{end}}" hx-get="/api/scan/{{.ID}}" hx-target="#main-view" hx-swap="innerHTML">
<img src="/cache/{{.Thumb}}" alt="{{.ID}}">
<span>{{.ID}}</span>
</div>
{{end}}`))

type scanViewData struct {
	Scan
	SplitX    int
	ImgWidth  int
	ImgHeight int
}

var scanViewTmpl = template.Must(template.New("scanview").Parse(`
<div class="scan-viewer" id="scan-viewer"
     data-scan-id="{{.ID}}"
     data-img-width="{{.ImgWidth}}" data-img-height="{{.ImgHeight}}"
     data-split-x="{{.SplitX}}"
     data-content-x="{{.Content.X}}" data-content-y="{{.Content.Y}}"
     data-content-w="{{.Content.W}}" data-content-h="{{.Content.H}}">
  <div class="scan-img-container" id="scan-container">
    <img src="/cache/{{.File}}" alt="{{.ID}}" id="scan-img" draggable="false">
    <div class="dim" id="dim-top"></div>
    <div class="dim" id="dim-bottom"></div>
    <div class="dim" id="dim-left"></div>
    <div class="dim" id="dim-right"></div>
    <div class="content-border" id="content-border"></div>
    <div class="split-line" id="split-line"></div>
  </div>
  <div class="scan-info">{{.ID}}</div>
</div>`))

type Server struct {
	project *Project
	mux     *http.ServeMux
}

func NewServer(project *Project) *Server {
	s := &Server{
		project: project,
		mux:     http.NewServeMux(),
	}
	s.routes()
	return s
}

func (s *Server) findScan(id string) *Scan {
	for i := range s.project.Scans {
		if s.project.Scans[i].ID == id {
			return &s.project.Scans[i]
		}
	}
	return nil
}

func (s *Server) imgSize(scan *Scan) (int, int) {
	f, err := os.Open(s.project.CacheDir() + "/" + scan.File)
	if err != nil {
		return 0, 0
	}
	defer f.Close()
	cfg, _, err := image.DecodeConfig(f)
	if err != nil {
		return 0, 0
	}
	return cfg.Width, cfg.Height
}

func (s *Server) routes() {
	staticSub, _ := fs.Sub(staticFS, "static")
	s.mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServerFS(staticSub)))
	s.mux.Handle("GET /cache/", http.StripPrefix("/cache/", http.FileServer(http.Dir(s.project.CacheDir()))))

	s.mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		data, _ := staticFS.ReadFile("static/index.html")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(data)
	})

	s.mux.HandleFunc("GET /api/scans", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		scansTmpl.Execute(w, s.project.Scans)
	})

	s.mux.HandleFunc("GET /api/scan/{id}", func(w http.ResponseWriter, r *http.Request) {
		scan := s.findScan(r.PathValue("id"))
		if scan == nil {
			http.NotFound(w, r)
			return
		}
		splitX := 0
		if len(scan.Pages) >= 2 {
			splitX = scan.Pages[0].Crop.W
		}
		imgW, imgH := s.imgSize(scan)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		scanViewTmpl.Execute(w, scanViewData{
			Scan:      *scan,
			SplitX:    splitX,
			ImgWidth:  imgW,
			ImgHeight: imgH,
		})
	})

	s.mux.HandleFunc("POST /api/scan/{id}/split", func(w http.ResponseWriter, r *http.Request) {
		scan := s.findScan(r.PathValue("id"))
		if scan == nil || len(scan.Pages) < 2 {
			http.NotFound(w, r)
			return
		}
		r.ParseForm()
		x, err := strconv.Atoi(r.FormValue("x"))
		if err != nil {
			http.Error(w, "invalid x", http.StatusBadRequest)
			return
		}
		imgW, _ := s.imgSize(scan)
		if x < 0 {
			x = 0
		}
		if x > imgW {
			x = imgW
		}
		h := scan.Pages[0].Crop.H
		scan.Pages[0].Crop = Rect{X: 0, Y: 0, W: x, H: h}
		scan.Pages[1].Crop = Rect{X: x, Y: 0, W: imgW - x, H: h}
		s.project.Save()
		w.WriteHeader(http.StatusOK)
	})

	s.mux.HandleFunc("POST /api/scan/{id}/content", func(w http.ResponseWriter, r *http.Request) {
		scan := s.findScan(r.PathValue("id"))
		if scan == nil {
			http.NotFound(w, r)
			return
		}
		var rect Rect
		if err := json.NewDecoder(r.Body).Decode(&rect); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		scan.Content = rect
		s.project.Save()
		w.WriteHeader(http.StatusOK)
	})
}

func (s *Server) ListenAndServe(addr string) error {
	fmt.Printf("bifolia: http://localhost%s\n", addr)
	return http.ListenAndServe(addr, s.mux)
}
