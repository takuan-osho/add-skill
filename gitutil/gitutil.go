package gitutil

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
)

// SourceType represents the type of git source.
type SourceType string

const (
	SourceTypeGitHub SourceType = "github"
	SourceTypeGitLab SourceType = "gitlab"
	SourceTypeGit    SourceType = "git"
)

func (s SourceType) String() string {
	return string(s)
}

// ParsedSource represents a parsed git source.
type ParsedSource struct {
	Type    SourceType
	URL     string
	Subpath string
}

var (
	// GitHub URL with tree path: https://github.com/owner/repo/tree/branch/path
	githubTreeRe = regexp.MustCompile(`github\.com/([^/]+)/([^/]+)/tree/([^/]+)/(.+)`)
	// GitHub URL: https://github.com/owner/repo
	githubRepoRe = regexp.MustCompile(`github\.com/([^/]+)/([^/]+)`)

	// GitLab URL with tree path: https://gitlab.com/owner/repo/-/tree/branch/path
	gitlabTreeRe = regexp.MustCompile(`gitlab\.com/([^/]+)/([^/]+)/-/tree/([^/]+)/(.+)`)
	// GitLab URL: https://gitlab.com/owner/repo
	gitlabRepoRe = regexp.MustCompile(`gitlab\.com/([^/]+)/([^/]+)`)

	// GitHub shorthand: owner/repo or owner/repo/path/to/skill
	shorthandRe = regexp.MustCompile(`^([^/]+)/([^/]+)(?:/(.+))?$`)
)

// ParseSource parses a source string into a ParsedSource.
func ParseSource(input string) (ParsedSource, error) {
	input = strings.TrimSpace(input)

	// GitHub tree URL
	if matches := githubTreeRe.FindStringSubmatch(input); matches != nil {
		owner, repo, subpath := matches[1], matches[2], matches[4]
		return ParsedSource{
			Type:    SourceTypeGitHub,
			URL:     fmt.Sprintf("https://github.com/%s/%s.git", owner, repo),
			Subpath: subpath,
		}, nil
	}

	// GitHub repo URL
	if matches := githubRepoRe.FindStringSubmatch(input); matches != nil {
		owner, repo := matches[1], matches[2]
		repo = strings.TrimSuffix(repo, ".git")
		return ParsedSource{
			Type: SourceTypeGitHub,
			URL:  fmt.Sprintf("https://github.com/%s/%s.git", owner, repo),
		}, nil
	}

	// GitLab tree URL
	if matches := gitlabTreeRe.FindStringSubmatch(input); matches != nil {
		owner, repo, subpath := matches[1], matches[2], matches[4]
		return ParsedSource{
			Type:    SourceTypeGitLab,
			URL:     fmt.Sprintf("https://gitlab.com/%s/%s.git", owner, repo),
			Subpath: subpath,
		}, nil
	}

	// GitLab repo URL
	if matches := gitlabRepoRe.FindStringSubmatch(input); matches != nil {
		owner, repo := matches[1], matches[2]
		repo = strings.TrimSuffix(repo, ".git")
		return ParsedSource{
			Type: SourceTypeGitLab,
			URL:  fmt.Sprintf("https://gitlab.com/%s/%s.git", owner, repo),
		}, nil
	}

	// GitHub shorthand (owner/repo or owner/repo/subpath)
	if matches := shorthandRe.FindStringSubmatch(input); matches != nil && !strings.Contains(input, ":") {
		owner, repo, subpath := matches[1], matches[2], matches[3]
		return ParsedSource{
			Type:    SourceTypeGitHub,
			URL:     fmt.Sprintf("https://github.com/%s/%s.git", owner, repo),
			Subpath: subpath,
		}, nil
	}

	// Fallback: treat as generic git URL
	return ParsedSource{
		Type: SourceTypeGit,
		URL:  input,
	}, nil
}

// CloneOptions configures the clone operation.
type CloneOptions struct {
	Depth int
}

// Clone clones a repository to a temporary directory.
func Clone(ctx context.Context, url string, opts *CloneOptions) (string, error) {
	if opts == nil {
		opts = &CloneOptions{Depth: 1}
	}

	tempDir, err := os.MkdirTemp("", "add-skill-")
	if err != nil {
		return "", fmt.Errorf("failed to create temp directory: %w", err)
	}

	cloneOpts := &git.CloneOptions{
		URL:   url,
		Depth: opts.Depth,
	}

	_, err = git.PlainCloneContext(ctx, tempDir, false, cloneOpts)
	if err != nil {
		_ = os.RemoveAll(tempDir)
		return "", fmt.Errorf("failed to clone repository: %w", err)
	}

	return tempDir, nil
}

// CloneWithBranch clones a specific branch of a repository.
func CloneWithBranch(ctx context.Context, url, branch string, opts *CloneOptions) (string, error) {
	if opts == nil {
		opts = &CloneOptions{Depth: 1}
	}

	tempDir, err := os.MkdirTemp("", "add-skill-")
	if err != nil {
		return "", fmt.Errorf("failed to create temp directory: %w", err)
	}

	cloneOpts := &git.CloneOptions{
		URL:           url,
		Depth:         opts.Depth,
		ReferenceName: plumbing.NewBranchReferenceName(branch),
		SingleBranch:  true,
	}

	_, err = git.PlainCloneContext(ctx, tempDir, false, cloneOpts)
	if err != nil {
		_ = os.RemoveAll(tempDir)
		return "", fmt.Errorf("failed to clone repository: %w", err)
	}

	return tempDir, nil
}

// Cleanup removes a temporary directory.
func Cleanup(dir string) error {
	return os.RemoveAll(dir)
}
