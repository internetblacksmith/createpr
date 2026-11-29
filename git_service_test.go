package main

import (
	"strings"
	"testing"
)

func TestGitHubService(t *testing.T) {
	service := &GitHubService{}
	
	t.Run("ParseURL", func(t *testing.T) {
		tests := []struct {
			name        string
			input       string
			expected    string
			shouldError bool
		}{
			{"SSH format", "git@github.com:owner/repo.git", "https://github.com/owner/repo", false},
			{"HTTPS format", "https://github.com/owner/repo.git", "https://github.com/owner/repo", false},
			{"HTTP format", "http://github.com/owner/repo.git", "https://github.com/owner/repo", false},
			{"Without .git", "https://github.com/owner/repo", "https://github.com/owner/repo", false},
			{"Invalid format", "not-a-url", "", true},
		}
		
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				result, err := service.ParseURL(tt.input)
				if tt.shouldError {
					if err == nil {
						t.Errorf("Expected error but got none")
					}
				} else {
					if err != nil {
						t.Errorf("Unexpected error: %v", err)
					}
					if result != tt.expected {
						t.Errorf("Expected %s, got %s", tt.expected, result)
					}
				}
			})
		}
	})
	
	t.Run("BuildPRURL", func(t *testing.T) {
		tests := []struct {
			name     string
			baseURL  string
			opts     PROptions
			expected string
		}{
			{
				name:    "Simple PR",
				baseURL: "https://github.com/owner/repo",
				opts: PROptions{
					SourceBranch: "feature",
				},
				expected: "https://github.com/owner/repo/compare/feature",
			},
			{
				name:    "PR with base",
				baseURL: "https://github.com/owner/repo",
				opts: PROptions{
					SourceBranch: "feature",
					BaseBranch:   "develop",
				},
				expected: "https://github.com/owner/repo/compare/develop...feature",
			},
			{
				name:    "PR with expand",
				baseURL: "https://github.com/owner/repo",
				opts: PROptions{
					SourceBranch: "feature",
					ExpandDiff:   true,
				},
				expected: "https://github.com/owner/repo/compare/feature?expand=1",
			},
			{
				name:    "PR with template",
				baseURL: "https://github.com/owner/repo",
				opts: PROptions{
					SourceBranch: "feature",
					Template:     "bug_report.md",
				},
				expected: "https://github.com/owner/repo/compare/feature?template=bug_report.md",
			},
			{
				name:    "Branch with special chars",
				baseURL: "https://github.com/owner/repo",
				opts: PROptions{
					SourceBranch: "feature/new-thing",
					BaseBranch:   "release/1.0",
				},
				expected: "https://github.com/owner/repo/compare/release%2F1.0...feature%2Fnew-thing",
			},
		}
		
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				result := service.BuildPRURL(tt.baseURL, tt.opts)
				if result != tt.expected {
					t.Errorf("Expected %s, got %s", tt.expected, result)
				}
			})
		}
	})
	
	t.Run("IsSupported", func(t *testing.T) {
		tests := []struct {
			url      string
			expected bool
		}{
			{"git@github.com:owner/repo.git", true},
			{"https://github.com/owner/repo", true},
			{"git@gitlab.com:owner/repo.git", false},
			{"https://bitbucket.org/owner/repo", false},
		}
		
		for _, tt := range tests {
			result := service.IsSupported(tt.url)
			if result != tt.expected {
				t.Errorf("For %s, expected %v, got %v", tt.url, tt.expected, result)
			}
		}
	})
}

func TestGitLabService(t *testing.T) {
	service := &GitLabService{}
	
	t.Run("ParseURL", func(t *testing.T) {
		tests := []struct {
			name        string
			input       string
			expected    string
			shouldError bool
		}{
			{"SSH format", "git@gitlab.com:owner/repo.git", "https://gitlab.com/owner/repo", false},
			{"HTTPS format", "https://gitlab.com/owner/repo.git", "https://gitlab.com/owner/repo", false},
			{"Self-hosted", "git@gitlab.company.com:owner/repo.git", "https://gitlab.company.com/owner/repo", false},
			{"Invalid format", "not-a-url", "", true},
		}
		
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				result, err := service.ParseURL(tt.input)
				if tt.shouldError {
					if err == nil {
						t.Errorf("Expected error but got none")
					}
				} else {
					if err != nil {
						t.Errorf("Unexpected error: %v", err)
					}
					if result != tt.expected {
						t.Errorf("Expected %s, got %s", tt.expected, result)
					}
				}
			})
		}
	})
	
	t.Run("BuildPRURL", func(t *testing.T) {
		tests := []struct {
			name     string
			baseURL  string
			opts     PROptions
			expected string
		}{
			{
				name:    "Simple MR",
				baseURL: "https://gitlab.com/owner/repo",
				opts: PROptions{
					SourceBranch: "feature",
				},
				expected: "merge_request%5Bsource_branch%5D=feature",
			},
			{
				name:    "MR with target",
				baseURL: "https://gitlab.com/owner/repo",
				opts: PROptions{
					SourceBranch: "feature",
					BaseBranch:   "develop",
				},
				expected: "merge_request%5Btarget_branch%5D=develop",
			},
			{
				name:    "Draft MR",
				baseURL: "https://gitlab.com/owner/repo",
				opts: PROptions{
					SourceBranch: "feature",
					Draft:        true,
				},
				expected: "merge_request%5Bdraft%5D=true",
			},
		}
		
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				result := service.BuildPRURL(tt.baseURL, tt.opts)
				if !strings.Contains(result, tt.expected) {
					t.Errorf("Expected URL to contain %s, got %s", tt.expected, result)
				}
			})
		}
	})
}

func TestBitbucketService(t *testing.T) {
	service := &BitbucketService{}
	
	t.Run("ParseURL", func(t *testing.T) {
		tests := []struct {
			name        string
			input       string
			expected    string
			shouldError bool
		}{
			{"SSH format", "git@bitbucket.org:owner/repo.git", "https://bitbucket.org/owner/repo", false},
			{"HTTPS format", "https://bitbucket.org/owner/repo.git", "https://bitbucket.org/owner/repo", false},
			{"Invalid format", "not-a-url", "", true},
		}
		
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				result, err := service.ParseURL(tt.input)
				if tt.shouldError {
					if err == nil {
						t.Errorf("Expected error but got none")
					}
				} else {
					if err != nil {
						t.Errorf("Unexpected error: %v", err)
					}
					if result != tt.expected {
						t.Errorf("Expected %s, got %s", tt.expected, result)
					}
				}
			})
		}
	})
	
	t.Run("BuildPRURL", func(t *testing.T) {
		result := service.BuildPRURL("https://bitbucket.org/owner/repo", PROptions{
			SourceBranch: "feature",
			BaseBranch:   "develop",
		})
		
		if !strings.Contains(result, "source=feature") {
			t.Errorf("Expected URL to contain source=feature, got %s", result)
		}
		if !strings.Contains(result, "dest=develop") {
			t.Errorf("Expected URL to contain dest=develop, got %s", result)
		}
	})
}

func TestDetectGitService(t *testing.T) {
	tests := []struct {
		url          string
		expectedType string
	}{
		{"git@github.com:owner/repo.git", "GitHub"},
		{"https://gitlab.com/owner/repo", "GitLab"},
		{"git@bitbucket.org:owner/repo.git", "Bitbucket"},
		{"https://unknown.com/repo", "GitHub"}, // Default fallback
	}
	
	for _, tt := range tests {
		service := DetectGitService(tt.url)
		if service.Name() != tt.expectedType {
			t.Errorf("For %s, expected %s service, got %s", tt.url, tt.expectedType, service.Name())
		}
	}
}