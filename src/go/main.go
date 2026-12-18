package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Theme struct {
	Name       string `json:"name"`
	Primary    string `json:"primary"`
	Background string `json:"background"`
	Foreground string `json:"foreground"`
	FontFamily string `json:"fontFamily"`
	FontSize   int    `json:"fontSize"`
}

type Bootcamp struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Theme  string `json:"theme"`
	Status string `json:"status"`
	Week   string `json:"week"`
}

type BootcampList struct {
	Bootcamps   []Bootcamp `json:"bootcamps"`
	LastUpdated string     `json:"lastUpdated"`
	Source      string     `json:"source"`
}

func main() {
	fmt.Println("Bootcamp Build Tool")
	fmt.Println("==================")

	// Load bootcamp data
	bootcamps := loadBootcamps()
	if bootcamps == nil {
		fmt.Println("Error: Could not load bootcamps")
		os.Exit(1)
	}

	fmt.Printf("Found %d bootcamps\n", len(bootcamps.Bootcamps))

	// Generate static pages
	for _, bc := range bootcamps.Bootcamps {
		theme := loadTheme(bc.ID)
		if theme != nil {
			fmt.Printf("  - %s (theme: %s)\n", bc.Name, theme.Name)
		}
	}

	// Write bootcamps.json
	writeJSON("public/bootcamps.json", bootcamps)
	fmt.Println("Generated public/bootcamps.json")

	// Ensure output directories exist
	os.MkdirAll("public/dist", 0755)
	os.MkdirAll("public/bootcamp-1", 0755)
	os.MkdirAll("public/bootcamp-2", 0755)
	os.MkdirAll("public/bootcamp-3", 0755)

	fmt.Println("Build complete!")
}

func loadBootcamps() *BootcampList {
	paths := []string{
		"public/bootcamps.json",
		"/home/shai/personal/projects/Uni/bootcamp/public/bootcamps.json",
		"/home/shai/personal/projects/Uni/association/sace-hub/bootcamps.json",
	}
	var data []byte
	var err error
	for _, p := range paths {
		data, err = os.ReadFile(p)
		if err == nil {
			break
		}
	}
	if err != nil {
		fmt.Printf("Warning: Could not read bootcamps.json: %v\n", err)
		return nil
	}

	var bl BootcampList
	if err := json.Unmarshal(data, &bl); err != nil {
		fmt.Printf("Error parsing bootcamps.json: %v\n", err)
		return nil
	}
	return &bl
}

func loadTheme(bootcampID string) *Theme {
	// Try different paths
	paths := []string{
		filepath.Join("/home/shai/personal/projects/Uni/bootcamp", bootcampID, "theme.conf"),
		filepath.Join(bootcampID, "theme.conf"),
		filepath.Join("Uni", "bootcamp", bootcampID, "theme.conf"),
	}

	for _, p := range paths {
		data, err := os.ReadFile(p)
		if err == nil {
			return parseTheme(string(data))
		}
	}

	return nil
}

func parseTheme(content string) *Theme {
	theme := &Theme{}
	lines := strings.Split(content, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])
		value = strings.Trim(value, "\"")

		switch key {
		case "primary":
			theme.Primary = value
		case "background":
			theme.Background = value
		case "foreground":
			theme.Foreground = value
		case "family":
			theme.FontFamily = value
		case "size":
			fmt.Sscanf(value, "%d", &theme.FontSize)
		}
	}
	return theme
}

func writeJSON(path string, v interface{}) {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		fmt.Printf("Error marshaling JSON: %v\n", err)
		return
	}
	os.WriteFile(path, data, 0644)
}
