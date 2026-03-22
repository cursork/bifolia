package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type Project struct {
	Version  int    `json:"version"`
	Source   string `json:"source"`
	Scans    []Scan `json:"scans"`
	dir      string // .bifolia directory path, not serialised
}

type Scan struct {
	ID      string `json:"id"`
	File    string `json:"file"`
	Thumb   string `json:"thumb"`
	Pages   []Page `json:"pages"`
	Content Rect   `json:"content"` // content rectangle (green box)
}

type Page struct {
	ID          string  `json:"id"`
	Crop        Rect    `json:"crop"`
	Rotation    float64 `json:"rotation"`
	Enabled     bool    `json:"enabled"`
	OutputIndex int     `json:"output_index"`
}

type Rect struct {
	X int `json:"x"`
	Y int `json:"y"`
	W int `json:"w"`
	H int `json:"h"`
}


func (s Scan) HasPages() bool {
	return len(s.Pages) > 0
}

func (p *Project) CacheDir() string {
	return filepath.Join(p.dir, "cache")
}

func (p *Project) Path() string {
	return filepath.Join(p.dir, "project.json")
}

func (p *Project) Save() error {
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal project: %w", err)
	}
	return os.WriteFile(p.Path(), data, 0644)
}

func LoadProject(dir string) (*Project, error) {
	path := filepath.Join(dir, "project.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read project: %w", err)
	}
	var p Project
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("parse project: %w", err)
	}
	p.dir = dir
	return &p, nil
}
