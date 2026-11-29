// Copyright (c) 2024 Internet Blacksmith
// This source code is licensed under the MIT license found in the
// LICENSE file in the root directory of this source tree.

package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

// Version information (set by goreleaser)
var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

func main() {
	// Load configuration
	config, err := LoadConfig()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: Failed to load config: %v\n", err)
		config = &Config{DefaultRemote: "origin"}
	}
	
	// Define command-line flags
	var (
		expandDiff   = flag.Bool("expand", config.ExpandDiff, "Open PR with expanded diff view")
		baseBranch   = flag.String("base", config.DefaultBase, "Base branch for the PR (default: repository default)")
		sourceBranch = flag.String("source", "", "Source branch for the PR (default: current branch)")
		remoteName   = flag.String("remote", config.DefaultRemote, "Git remote to use (default: origin)")
		draft        = flag.Bool("draft", false, "Create a draft PR (GitHub/GitLab only)")
		template     = flag.String("template", "", "PR template to use (GitHub only)")
		dryRun       = flag.Bool("dry-run", false, "Print the URL without opening the browser")
		showVersion  = flag.Bool("version", false, "Show version information")
		browser      = flag.String("browser", config.Browser, "Browser to use (default: system default)")
		service      = flag.String("service", config.Service, "Git service to use (github, gitlab, bitbucket)")
		listRemotes  = flag.Bool("list-remotes", false, "List available git remotes")
	)
	
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "CreatePR - Open a pull request page in your browser\n\n")
		fmt.Fprintf(os.Stderr, "Usage: %s [options]\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Options:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nExamples:\n")
		fmt.Fprintf(os.Stderr, "  %s                                    # Open PR for current branch\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s --expand                           # Open with expanded diff\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s --base develop --source feature    # Specify branches\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s --remote upstream                  # Use different remote\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s --dry-run                          # Preview URL without opening\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "\nConfiguration:\n")
		fmt.Fprintf(os.Stderr, "  Create .createpr.yml in current or home directory for defaults\n")
	}
	
	flag.Parse()
	
	// Handle version flag
	if *showVersion {
		fmt.Printf("CreatePR version %s (commit: %s, built: %s)\n", version, commit, date)
		os.Exit(0)
	}
	
	// Initialize git repository
	repo, err := NewGoGitRepository(".")
	if err != nil {
		exitWithError("Failed to open git repository", err, "Make sure you're in a git repository")
	}
	
	// Handle list-remotes flag
	if *listRemotes {
		remotes, err := repo.ListRemotes()
		if err != nil {
			exitWithError("Failed to list remotes", err, "")
		}
		fmt.Println("Available remotes:")
		for _, remote := range remotes {
			url, _ := repo.GetRemoteURL(remote)
			fmt.Printf("  %s: %s\n", remote, url)
		}
		os.Exit(0)
	}
	
	// Get remote URL
	remoteURL, err := repo.GetRemoteURL(*remoteName)
	if err != nil {
		// Try to fallback to other remotes
		remotes, _ := repo.ListRemotes()
		if len(remotes) > 0 && *remoteName == config.DefaultRemote {
			// Try the first available remote
			remoteURL, err = repo.GetRemoteURL(remotes[0])
			if err == nil {
				fmt.Fprintf(os.Stderr, "Note: Using remote '%s' instead of '%s'\n", remotes[0], *remoteName)
				*remoteName = remotes[0]
			}
		}
		
		if err != nil {
			exitWithError("Failed to get remote URL", err, "Try 'createpr --list-remotes' to see available remotes")
		}
	}
	
	// Detect or use specified git service
	var gitService GitService
	if *service != "" {
		switch strings.ToLower(*service) {
		case "github":
			gitService = &GitHubService{}
		case "gitlab":
			gitService = &GitLabService{}
		case "bitbucket":
			gitService = &BitbucketService{}
		default:
			exitWithError("Unknown service", fmt.Errorf("service '%s' not supported", *service), "Supported services: github, gitlab, bitbucket")
		}
	} else {
		gitService = DetectGitService(remoteURL)
	}
	
	// Parse the remote URL
	baseURL, err := gitService.ParseURL(remoteURL)
	if err != nil {
		exitWithError("Failed to parse remote URL", err, fmt.Sprintf("Make sure the remote URL is a valid %s URL", gitService.Name()))
	}
	
	// Get source branch
	source := *sourceBranch
	if source == "" {
		source, err = repo.GetCurrentBranch()
		if err != nil {
			exitWithError("Failed to get current branch", err, "You might be in detached HEAD state. Use --source to specify a branch")
		}
	}
	
	// Get base branch if not specified
	base := *baseBranch
	if base == "" && gitService.Name() == "GitHub" {
		// For GitHub, we can try to detect the default branch
		// For other services, they handle it on their web UI
		defaultBranch, _ := repo.GetDefaultBranch(*remoteName)
		if defaultBranch != "" {
			base = defaultBranch
		}
	}
	
	// Build PR options
	prOptions := PROptions{
		SourceBranch: source,
		BaseBranch:   base,
		ExpandDiff:   *expandDiff,
		Draft:        *draft,
		Template:     *template,
	}
	
	// Build the PR URL
	prURL := gitService.BuildPRURL(baseURL, prOptions)
	
	// Select browser opener
	var browserOpener BrowserOpener
	if *dryRun {
		browserOpener = &DryRunBrowserOpener{}
	} else {
		browserOpener = NewSystemBrowserOpener(*browser)
	}
	
	// Print what we're doing
	fmt.Printf("Opening %s PR page...\n", gitService.Name())
	if base != "" {
		fmt.Printf("  Base: %s\n", base)
	}
	fmt.Printf("  Source: %s\n", source)
	if *expandDiff {
		fmt.Printf("  Options: expanded diff\n")
	}
	if *draft {
		fmt.Printf("  Options: draft PR\n")
	}
	
	// Open the browser
	fmt.Printf("\nOpening: %s\n", prURL)
	if err := browserOpener.Open(prURL); err != nil {
		exitWithError("Failed to open browser", err, "You can manually open the URL shown above")
	}
}

// exitWithError prints an error message with suggestions and exits
func exitWithError(message string, err error, suggestion string) {
	fmt.Fprintf(os.Stderr, "\n❌ %s\n", message)
	if err != nil {
		fmt.Fprintf(os.Stderr, "   Error: %v\n", err)
	}
	if suggestion != "" {
		fmt.Fprintf(os.Stderr, "\n💡 %s\n", suggestion)
	}
	os.Exit(1)
}