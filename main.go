package main

import (
	"flag"
	"fmt"
	"os"
)

var version = "0.1.0"

func main() {
	scanCmd := flag.NewFlagSet("scan", flag.ExitOnError)
	format := scanCmd.String("format", "table", "output format (table, json, sarif)")

	if len(os.Args) < 2 {
		fmt.Println("usage: lockfile scan [--format table|json|sarif] [path]")
		os.Exit(1)
	}

	switch os.Args[1] {
	case "scan":
		scanCmd.Parse(os.Args[2:])
		path := "."
		if scanCmd.NArg() > 0 {
			path = scanCmd.Arg(0)
		}
		results := ScanDirectory(path)
		PrintResults(results, *format)
	case "version":
		fmt.Printf("lockfile %s\n", version)
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", os.Args[1])
		os.Exit(1)
	}
}
