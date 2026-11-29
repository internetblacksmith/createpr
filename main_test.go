package main

import (
	"testing"
)

// Legacy tests for backward compatibility
// These test the individual functions that were moved to service implementations

func TestLegacyGitHubParsing(t *testing.T) {
	service := &GitHubService{}
	
	testCases := []struct {
		name           string
		inputURL       string
		expectedURL    string
		expectError    bool
		expectedErrMsg string
	}{
		{
			name:        "Valid HTTPS URL",
			inputURL:    "https://github.com/owner/repo.git",
			expectedURL: "https://github.com/owner/repo",
			expectError: false,
		},
		{
			name:        "Valid SSH URL",
			inputURL:    "git@github.com:owner/repo.git",
			expectedURL: "https://github.com/owner/repo",
			expectError: false,
		},
		{
			name:        "Invalid URL",
			inputURL:    "invalid-url",
			expectError: true,
		},
		{
			name:        "HTTPS URL without .git",
			inputURL:    "https://github.com/owner/repo",
			expectedURL: "https://github.com/owner/repo",
			expectError: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			actualURL, err := service.ParseURL(tc.inputURL)
			if tc.expectError {
				if err == nil {
					t.Errorf("Expected error for %s, but got none", tc.inputURL)
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error for %s: %v", tc.inputURL, err)
				}
				if actualURL != tc.expectedURL {
					t.Errorf("For %s, expected URL %q, but got %q", tc.inputURL, tc.expectedURL, actualURL)
				}
			}
		})
	}
}
