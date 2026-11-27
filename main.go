// Copyright (c) 2024 Internet Blacksmith
// This source code is licensed under the MIT license found in the
// LICENSE file in the root directory of this source tree.

package main

import (
	"fmt"
	"log"
	"net/url"
	"os/exec"
	"runtime"
	"strings"

	"github.com/go-git/go-git/v5"
)

const defaultRemoteName = "origin"

// TODO: add option to open expanded dif by appending ?`expand=1` at the end of the URL
func main() {
	if err := run(); err != nil {
		log.Fatalf("createpr: %v", err)
	}
}

func run() error {
	repo, err := git.PlainOpenWithOptions(".", &git.PlainOpenOptions{
		DetectDotGit: true,
	})
	if err != nil {
		return fmt.Errorf("open git repository: %w", err)
	}

	remote, err := repo.Remote(defaultRemoteName)
	if err != nil {
		return fmt.Errorf("get remote %q: %w", defaultRemoteName, err)
	}

	remoteURL := remote.Config().URLs[0]
	githubURL, err := parseGithubURL(remoteURL)
	if err != nil {
		return fmt.Errorf("parse GitHub URL: %w", err)
	}

	headRef, err := repo.Head()
	if err != nil {
		return fmt.Errorf("get HEAD reference: %w", err)
	}
	currentBranch := headRef.Name().Short()

	newPRURL := fmt.Sprintf("%s/compare/%s", githubURL, url.PathEscape(currentBranch))

	fmt.Printf("Opening: %s\n", newPRURL)

	if err := openBrowser(newPRURL); err != nil {
		return fmt.Errorf("open browser: %w", err)
	}

	return nil
}

func parseGithubURL(remoteURL string) (string, error) {
	if strings.HasPrefix(remoteURL, "git@") {
		// SSH URL format: git@github.com:owner/repo.git
		parts := strings.SplitN(remoteURL, ":", 2)
		if len(parts) < 2 {
			return "", fmt.Errorf("invalid SSH remote URL format")
		}
		repoPath := strings.TrimSuffix(parts[1], ".git")
		return fmt.Sprintf("https://github.com/%s", repoPath), nil
	} else if strings.HasPrefix(remoteURL, "http://") || strings.HasPrefix(remoteURL, "https://") {
		// HTTP/HTTPS URL format: https://github.com/owner/repo.git
		trimmedURL := strings.TrimSuffix(remoteURL, ".git")
		return trimmedURL, nil
	} else {
		return "", fmt.Errorf("unsupported remote URL format")
	}
}

// Create a variable for the OS getter to make testing easier
var getOS = func() string {
	return runtime.GOOS
}

// Make exec.Command replaceable for testing
var execCommand = exec.Command

func openBrowser(url string) error {
	var cmd *exec.Cmd

	switch os := getOS(); os {
	case "windows":
		cmd = execCommand("cmd", "/c", "start", url)
	case "darwin":
		cmd = execCommand("open", url)
	default: // "linux", "freebsd", "openbsd", "netbsd"
		cmd = execCommand("xdg-open", url)
	}

	return cmd.Run()
}
