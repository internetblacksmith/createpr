package main

import (
	"fmt"
	"os/exec"
	"runtime"
)

// BrowserOpener interface for opening URLs in a browser
type BrowserOpener interface {
	Open(url string) error
}

// SystemBrowserOpener opens URLs using the system's default browser
type SystemBrowserOpener struct {
	customBrowser string
}

// NewSystemBrowserOpener creates a new SystemBrowserOpener
func NewSystemBrowserOpener(customBrowser string) *SystemBrowserOpener {
	return &SystemBrowserOpener{
		customBrowser: customBrowser,
	}
}

// Open opens the URL in the browser
func (b *SystemBrowserOpener) Open(url string) error {
	var cmd *exec.Cmd
	
	// Use custom browser if specified
	if b.customBrowser != "" {
		cmd = exec.Command(b.customBrowser, url)
		return cmd.Run()
	}
	
	// Use system default
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("cmd", "/c", "start", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default: // "linux", "freebsd", "openbsd", "netbsd"
		// Try xdg-open first, fall back to other options
		browsers := []string{"xdg-open", "firefox", "google-chrome", "chromium"}
		for _, browser := range browsers {
			if _, err := exec.LookPath(browser); err == nil {
				cmd = exec.Command(browser, url)
				break
			}
		}
		if cmd == nil {
			return fmt.Errorf("no suitable browser found")
		}
	}
	
	return cmd.Run()
}

// DryRunBrowserOpener just prints the URL instead of opening it
type DryRunBrowserOpener struct{}

// Open prints the URL instead of opening it
func (d *DryRunBrowserOpener) Open(url string) error {
	fmt.Printf("Would open: %s\n", url)
	return nil
}