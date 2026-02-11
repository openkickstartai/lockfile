package main

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

type Finding struct {
	File       string `json:"file"`
	Package    string `json:"package"`
	Version    string `json:"version"`
	Ecosystem  string `json:"ecosystem"`
	VulnID     string `json:"vuln_id,omitempty"`
	Severity   string `json:"severity,omitempty"`
}

type ScanResult struct {
	Path     string    `json:"path"`
	Findings []Finding `json:"findings"`
	Total    int       `json:"total_packages"`
}

var lockfilePatterns = map[string]string{
	"package-lock.json": "npm",
	"yarn.lock":         "npm",
	"go.sum":            "go",
	"requirements.txt":  "pip",
	"Cargo.lock":        "cargo",
	"Gemfile.lock":      "rubygems",
}

func ScanDirectory(root string) []ScanResult {
	var results []ScanResult
	filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}
		eco, ok := lockfilePatterns[info.Name()]
		if !ok {
			return nil
		}
		result := parseLockfile(path, eco)
		results = append(results, result)
		return nil
	})
	return results
}

func parseLockfile(path, ecosystem string) ScanResult {
	result := ScanResult{Path: path}
	f, err := os.Open(path)
	if err != nil {
		return result
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		result.Total++
	}
	return result
}
