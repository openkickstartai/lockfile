package main

import "testing"

func TestCIMode(t *testing.T) {
	results := []ScanResult{}
	code := CIExitCode(results)
	if code != 0 {
		t.Errorf("expected 0 for no vulns, got %d", code)
	}
}

func TestCIModeWithVulns(t *testing.T) {
	results := []ScanResult{
		{Findings: []Finding{{Severity: "HIGH", Package: "test", VulnID: "CVE-2024-001"}}},
	}
	code := CIExitCode(results)
	if code != 1 {
		t.Errorf("expected 1 for high vulns, got %d", code)
	}
}
