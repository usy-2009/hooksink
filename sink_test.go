package main

import (
	"os"
	"strings"
	"testing"
)

func TestAppendRotation(t *testing.T) {
	cases := []struct {
		name      string
		maxBytes  int64
		payloads  []string
		wantFiles int
	}{
		{
			name:      "single file",
			maxBytes:  64,
			payloads:  []string{"alpha", "beta"},
			wantFiles: 1,
		},
		{
			name:      "rotates before overflow",
			maxBytes:  8,
			payloads:  []string{"1234", "5678", "90"},
			wantFiles: 2,
		},
		{
			name:      "oversized record",
			maxBytes:  4,
			payloads:  []string{"abcdef"},
			wantFiles: 1,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			snk, err := newSink(dir, tc.maxBytes)
			if err != nil {
				t.Fatalf("newSink: %v", err)
			}
			for _, payload := range tc.payloads {
				if _, err := snk.Append([]byte(payload)); err != nil {
					t.Fatalf("Append(%q): %v", payload, err)
				}
			}
			if err := snk.Close(); err != nil {
				t.Fatalf("Close: %v", err)
			}
			entries, err := os.ReadDir(dir)
			if err != nil {
				t.Fatalf("ReadDir: %v", err)
			}
			files := 0
			for _, entry := range entries {
				if strings.HasSuffix(entry.Name(), fileSuffix) {
					files++
				}
			}
			if files != tc.wantFiles {
				t.Fatalf("files = %d, want %d", files, tc.wantFiles)
			}
		})
	}
}

func TestParseIndex(t *testing.T) {
	cases := []struct {
		name string
		want int
		ok   bool
	}{
		{name: "hook-000001.log", want: 1, ok: true},
		{name: "hook-000042.log", want: 42, ok: true},
		{name: "hook-000000.log", ok: false},
		{name: "hook-abc.log", ok: false},
		{name: "other-000001.log", ok: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := parseIndex(tc.name)
			if ok != tc.ok || got != tc.want {
				t.Fatalf("parseIndex(%q) = %d, %v; want %d, %v", tc.name, got, ok, tc.want, tc.ok)
			}
		})
	}
}
