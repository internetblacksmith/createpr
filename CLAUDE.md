# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

CreatePR is a Go CLI tool that automates GitHub Pull Request creation by opening the GitHub compare page for the current branch in the user's browser.

## Essential Commands

### Development
- **Build:** `go build -v ./...`
- **Test:** `go test -v -race -coverprofile=coverage.out ./...`
- **Test (formatted):** `./test.sh` (uses gotestfmt for better output)
- **Clean dependencies:** `go mod tidy`
- **Run locally:** `./createpr --dry-run` (preview URL without opening)

### Release Testing
- **Local release test:** `goreleaser release --snapshot --clean`
- **Tag for release:** `git tag vX.X.X && git push origin vX.X.X`

### New CLI Options (v2.0)
- **Multi-service support:** `--service github|gitlab|bitbucket`
- **Branch specification:** `--source branch-name --base main`
- **Extended features:** `--expand --draft --template name`
- **Configuration:** `.createpr.yml` file support

## Architecture

The application now follows a modular architecture with clear separation of concerns:

### Core Components
1. **Git Operations (`git.go`):** Interface-based Git repository operations using go-git
2. **Service Abstraction (`git_service.go`):** Multi-service support for GitHub/GitLab/Bitbucket
3. **Browser Management (`browser.go`):** Cross-platform browser opening with custom browser support
4. **Configuration (`config.go`):** YAML-based configuration file support
5. **Main Application (`main.go`):** CLI argument parsing and workflow orchestration

### Key Interfaces
- `GitRepository`: Abstract git operations (remotes, branches, default branch detection)
- `GitService`: Service-specific URL parsing and PR URL construction
- `BrowserOpener`: Platform-agnostic browser opening

### Service Implementations
- **GitHubService**: GitHub PR URLs with templates, expand diff, draft support
- **GitLabService**: GitLab MR URLs with draft support
- **BitbucketService**: Bitbucket PR URLs

### Enhanced Features
- **Smart Fallbacks**: Tries other remotes if default fails
- **Branch Detection**: Handles detached HEAD, finds pointing branches
- **URL Encoding**: Proper encoding for special characters in branch names
- **Error Context**: Descriptive errors with recovery suggestions

## Testing Approach

Tests use dependency injection pattern for OS detection and command execution:
- Mock `osDetector` interface for OS detection
- Mock `cmdExecutor` interface for command execution
- Test coverage includes URL parsing, browser opening, and error scenarios

Run single test: `go test -v -run TestName`

## CI/CD Configuration

- **GitHub Actions:** Automatic testing on push/PR, linting with golangci-lint
- **GoReleaser:** Automatic multi-platform binary releases on tag push
- **Homebrew:** Publishes to `internetblacksmith/internetblacksmith` tap

## Cross-Platform Browser Commands

The tool generates OS-specific commands:
- **Windows:** `cmd /c start <URL>`
- **macOS:** `open <URL>`
- **Linux/Unix:** `xdg-open <URL>`