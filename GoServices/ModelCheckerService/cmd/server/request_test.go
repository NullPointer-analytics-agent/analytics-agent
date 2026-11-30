package main

import (
	"strings"
	"testing"
)

func TestDecodeModel(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{"internal model", `{"variables":[]}`, false},
		{"parsed model", `{"Definitions":[]}`, false},
		{"lowercase definitions", `{"definitions":[]}`, false},
		{"ambiguous format", `{"variables":[],"Definitions":[]}`, true},
		{"unknown format", `{"unknown":[]}`, true},
		{"invalid JSON", `{"variables":`, true},
		{"empty body", "", true},
		{"null body", "null", true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := decodeModel(strings.NewReader(test.input))
			if (err != nil) != test.wantErr {
				t.Fatalf("unexpected error result: %v", err)
			}
		})
	}
}
