package main

import (
	"bytes"
	"os"
	"testing"
)

func TestDryRunBrowserOpener(t *testing.T) {
	opener := &DryRunBrowserOpener{}
	
	// Capture stdout
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w
	
	err := opener.Open("https://example.com")
	
	w.Close()
	os.Stdout = old
	
	var buf bytes.Buffer
	buf.ReadFrom(r)
	output := buf.String()
	
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	
	if output != "Would open: https://example.com\n" {
		t.Errorf("Expected dry run output, got: %s", output)
	}
}

func TestSystemBrowserOpener(t *testing.T) {
	t.Run("Custom browser", func(t *testing.T) {
		opener := NewSystemBrowserOpener("echo")
		
		// This will run "echo https://example.com" which should succeed
		err := opener.Open("https://example.com")
		if err != nil {
			t.Errorf("Failed to use custom browser: %v", err)
		}
	})
}