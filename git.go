package main

import (
	"fmt"
	"strings"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
)

// GitRepository interface for git operations
type GitRepository interface {
	GetRemoteURL(remoteName string) (string, error)
	GetCurrentBranch() (string, error)
	GetDefaultBranch(remoteName string) (string, error)
	ListRemotes() ([]string, error)
}

// GoGitRepository implements GitRepository using go-git
type GoGitRepository struct {
	repo *git.Repository
}

// NewGoGitRepository creates a new GoGitRepository
func NewGoGitRepository(path string) (*GoGitRepository, error) {
	repo, err := git.PlainOpenWithOptions(path, &git.PlainOpenOptions{
		DetectDotGit: true,
	})
	if err != nil {
		return nil, fmt.Errorf("not a git repository: %w", err)
	}
	
	return &GoGitRepository{repo: repo}, nil
}

// GetRemoteURL gets the URL for a specific remote
func (g *GoGitRepository) GetRemoteURL(remoteName string) (string, error) {
	remote, err := g.repo.Remote(remoteName)
	if err != nil {
		// Try to list available remotes for better error message
		remotes, _ := g.ListRemotes()
		if len(remotes) > 0 {
			return "", fmt.Errorf("remote '%s' not found. Available remotes: %s", remoteName, strings.Join(remotes, ", "))
		}
		return "", fmt.Errorf("remote '%s' not found", remoteName)
	}
	
	urls := remote.Config().URLs
	if len(urls) == 0 {
		return "", fmt.Errorf("remote '%s' has no URLs configured", remoteName)
	}
	
	return urls[0], nil
}

// GetCurrentBranch gets the current branch name
func (g *GoGitRepository) GetCurrentBranch() (string, error) {
	headRef, err := g.repo.Head()
	if err != nil {
		return "", fmt.Errorf("failed to get HEAD reference: %w", err)
	}
	
	// Check if we're in detached HEAD state
	if !headRef.Name().IsBranch() {
		// Try to find a branch that points to this commit
		refs, err := g.repo.References()
		if err != nil {
			return "", fmt.Errorf("in detached HEAD state and cannot list references: %w", err)
		}
		
		headHash := headRef.Hash()
		err = refs.ForEach(func(ref *plumbing.Reference) error {
			if ref.Name().IsBranch() && ref.Hash() == headHash {
				// Found a branch pointing to HEAD
				return fmt.Errorf("found branch")
			}
			return nil
		})
		
		if err != nil && err.Error() == "found branch" {
			// We found a branch, but we already returned it in ForEach
			return "", fmt.Errorf("in detached HEAD state at commit %s", headRef.Hash().String()[:7])
		}
		
		return "", fmt.Errorf("in detached HEAD state at commit %s", headRef.Hash().String()[:7])
	}
	
	return headRef.Name().Short(), nil
}

// GetDefaultBranch gets the default branch for a remote
func (g *GoGitRepository) GetDefaultBranch(remoteName string) (string, error) {
	remote, err := g.repo.Remote(remoteName)
	if err != nil {
		return "", fmt.Errorf("remote '%s' not found: %w", remoteName, err)
	}
	
	// Try to get the default branch from remote refs
	refs, err := remote.List(&git.ListOptions{})
	if err != nil {
		// If we can't connect to remote, fall back to common defaults
		return "main", nil
	}
	
	// Look for HEAD symbolic ref
	for _, ref := range refs {
		if ref.Name().String() == "HEAD" {
			// HEAD usually points to refs/heads/main or refs/heads/master
			target := ref.Target()
			if target.IsBranch() {
				return target.Short(), nil
			}
		}
	}
	
	// Fall back to checking common default branch names
	commonDefaults := []string{"main", "master", "develop", "development"}
	for _, ref := range refs {
		if ref.Name().IsBranch() {
			branchName := ref.Name().Short()
			for _, defaultName := range commonDefaults {
				if branchName == defaultName {
					return defaultName, nil
				}
			}
		}
	}
	
	// Ultimate fallback
	return "main", nil
}

// ListRemotes lists all configured remotes
func (g *GoGitRepository) ListRemotes() ([]string, error) {
	remotes, err := g.repo.Remotes()
	if err != nil {
		return nil, fmt.Errorf("failed to list remotes: %w", err)
	}
	
	var names []string
	for _, remote := range remotes {
		names = append(names, remote.Config().Name)
	}
	
	return names, nil
}