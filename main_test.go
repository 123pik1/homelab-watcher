package main

import (
	"strings"
	"testing"
)

func TestMakeReport(t *testing.T) {
	tests := []struct {
		name     string
		results  []checkResult
		want     string
		contains string
	}{
		{name: "Same as previous - works", results: []checkResult{{failed: false, prevFailed: false}}, want: "", contains: ""},
		{name: "Working to failed", results: []checkResult{{failed: true, prevFailed: false}}, want: "", contains: "ERROR"},
		{name: "Failed to working", results: []checkResult{{failed: false, prevFailed: true}}, want: "", contains: "SUCCEEDED"},
		{name: "Same as previous - don't work", results: []checkResult{{failed: true, prevFailed: true}}, want: "", contains: ""},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := makeReport(test.results)
			if test.contains == "" {
				if got != test.want {
					t.Errorf("makeReport(results)=%q, want %q", got, test.want)
				}
			} else {
				if !strings.Contains(got, test.contains) {
					t.Errorf("makeReport(results)=%q, should contain %q", got, test.contains)
				}
			}
		})
	}
}
