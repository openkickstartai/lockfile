package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func PrintResults(results []ScanResult, format string) {
	switch format {
	case "json":
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		enc.Encode(results)
	case "sarif":
		printSARIF(results)
	default:
		printTable(results)
	}
}

func printTable(results []ScanResult) {
	fmt.Println("\nlockfile scan results")
	fmt.Println(strings.Repeat("-", 50))
	for _, r := range results {
		fmt.Printf("  %-30s %d packages\n", r.Path, r.Total)
		for _, f := range r.Findings {
			fmt.Printf("    [%s] %s@%s — %s\n", f.Severity, f.Package, f.Version, f.VulnID)
		}
	}
	total := 0
	for _, r := range results {
		total += len(r.Findings)
	}
	fmt.Printf("\n  %d vulnerabilities found\n", total)
}

func printSARIF(results []ScanResult) {
	// SARIF 2.1.0 output stub
	sarif := map[string]interface{}{
		"version": "2.1.0",
		"$schema": "https://raw.githubusercontent.com/oasis-tcs/sarif-spec/master/Schemata/sarif-schema-2.1.0.json",
		"runs":    []interface{}{},
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	enc.Encode(sarif)
}
