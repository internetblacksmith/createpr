package main

import (
	"fmt"
	"net/url"
	"strings"
)

// PROptions contains options for creating a pull request URL
type PROptions struct {
	SourceBranch string
	BaseBranch   string
	ExpandDiff   bool
	Draft        bool
	Template     string
}

// GitService interface for different git hosting services
type GitService interface {
	Name() string
	ParseURL(remoteURL string) (string, error)
	BuildPRURL(baseURL string, opts PROptions) string
	IsSupported(remoteURL string) bool
}

// GitHubService implements GitService for GitHub
type GitHubService struct{}

func (g *GitHubService) Name() string {
	return "GitHub"
}

func (g *GitHubService) IsSupported(remoteURL string) bool {
	return strings.Contains(remoteURL, "github.com")
}

func (g *GitHubService) ParseURL(remoteURL string) (string, error) {
	if strings.HasPrefix(remoteURL, "git@github.com:") {
		// SSH URL format: git@github.com:owner/repo.git
		parts := strings.SplitN(remoteURL, ":", 2)
		if len(parts) < 2 {
			return "", fmt.Errorf("invalid GitHub SSH URL format")
		}
		repoPath := strings.TrimSuffix(parts[1], ".git")
		return fmt.Sprintf("https://github.com/%s", repoPath), nil
	} else if strings.HasPrefix(remoteURL, "http://github.com") || strings.HasPrefix(remoteURL, "https://github.com") {
		// HTTP/HTTPS URL format - always convert to HTTPS for security
		trimmedURL := strings.TrimSuffix(remoteURL, ".git")
		if strings.HasPrefix(trimmedURL, "http://github.com") {
			trimmedURL = strings.Replace(trimmedURL, "http://github.com", "https://github.com", 1)
		}
		return trimmedURL, nil
	}
	return "", fmt.Errorf("unsupported GitHub URL format: %s", remoteURL)
}

func (g *GitHubService) BuildPRURL(baseURL string, opts PROptions) string {
	// GitHub PR URL format: https://github.com/owner/repo/compare/[base...]source
	compareURL := baseURL + "/compare/"
	
	if opts.BaseBranch != "" {
		compareURL += url.QueryEscape(opts.BaseBranch) + "..."
	}
	
	compareURL += url.QueryEscape(opts.SourceBranch)
	
	// Add query parameters
	params := url.Values{}
	if opts.ExpandDiff {
		params.Add("expand", "1")
	}
	if opts.Template != "" {
		params.Add("template", opts.Template)
	}
	
	if len(params) > 0 {
		compareURL += "?" + params.Encode()
	}
	
	return compareURL
}

// GitLabService implements GitService for GitLab
type GitLabService struct{}

func (g *GitLabService) Name() string {
	return "GitLab"
}

func (g *GitLabService) IsSupported(remoteURL string) bool {
	return strings.Contains(remoteURL, "gitlab.com") || strings.Contains(remoteURL, "gitlab")
}

func (g *GitLabService) ParseURL(remoteURL string) (string, error) {
	if strings.HasPrefix(remoteURL, "git@") {
		// SSH URL format: git@gitlab.com:owner/repo.git
		parts := strings.SplitN(remoteURL, ":", 2)
		if len(parts) < 2 {
			return "", fmt.Errorf("invalid GitLab SSH URL format")
		}
		host := strings.TrimPrefix(parts[0], "git@")
		repoPath := strings.TrimSuffix(parts[1], ".git")
		return fmt.Sprintf("https://%s/%s", host, repoPath), nil
	} else if strings.HasPrefix(remoteURL, "http://") || strings.HasPrefix(remoteURL, "https://") {
		// HTTP/HTTPS URL format
		trimmedURL := strings.TrimSuffix(remoteURL, ".git")
		return trimmedURL, nil
	}
	return "", fmt.Errorf("unsupported GitLab URL format: %s", remoteURL)
}

func (g *GitLabService) BuildPRURL(baseURL string, opts PROptions) string {
	// GitLab MR URL format: https://gitlab.com/owner/repo/-/merge_requests/new
	mrURL := baseURL + "/-/merge_requests/new"
	
	params := url.Values{}
	params.Add("merge_request[source_branch]", opts.SourceBranch)
	
	if opts.BaseBranch != "" {
		params.Add("merge_request[target_branch]", opts.BaseBranch)
	}
	
	if opts.Draft {
		params.Add("merge_request[draft]", "true")
	}
	
	mrURL += "?" + params.Encode()
	return mrURL
}

// BitbucketService implements GitService for Bitbucket
type BitbucketService struct{}

func (b *BitbucketService) Name() string {
	return "Bitbucket"
}

func (b *BitbucketService) IsSupported(remoteURL string) bool {
	return strings.Contains(remoteURL, "bitbucket.org")
}

func (b *BitbucketService) ParseURL(remoteURL string) (string, error) {
	if strings.HasPrefix(remoteURL, "git@bitbucket.org:") {
		// SSH URL format: git@bitbucket.org:owner/repo.git
		parts := strings.SplitN(remoteURL, ":", 2)
		if len(parts) < 2 {
			return "", fmt.Errorf("invalid Bitbucket SSH URL format")
		}
		repoPath := strings.TrimSuffix(parts[1], ".git")
		return fmt.Sprintf("https://bitbucket.org/%s", repoPath), nil
	} else if strings.HasPrefix(remoteURL, "http://bitbucket.org") || strings.HasPrefix(remoteURL, "https://bitbucket.org") {
		// HTTP/HTTPS URL format
		trimmedURL := strings.TrimSuffix(remoteURL, ".git")
		return trimmedURL, nil
	}
	return "", fmt.Errorf("unsupported Bitbucket URL format: %s", remoteURL)
}

func (b *BitbucketService) BuildPRURL(baseURL string, opts PROptions) string {
	// Bitbucket PR URL format: https://bitbucket.org/owner/repo/pull-requests/new
	prURL := baseURL + "/pull-requests/new"
	
	params := url.Values{}
	params.Add("source", opts.SourceBranch)
	
	if opts.BaseBranch != "" {
		params.Add("dest", opts.BaseBranch)
	}
	
	prURL += "?" + params.Encode()
	return prURL
}

// DetectGitService detects the git service from the remote URL
func DetectGitService(remoteURL string) GitService {
	services := []GitService{
		&GitHubService{},
		&GitLabService{},
		&BitbucketService{},
	}
	
	for _, service := range services {
		if service.IsSupported(remoteURL) {
			return service
		}
	}
	
	// Default to GitHub for backward compatibility
	return &GitHubService{}
}