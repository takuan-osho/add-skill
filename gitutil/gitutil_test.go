package gitutil

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseSource(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    ParsedSource
		wantErr bool
	}{
		{
			name:  "GitHub shorthand owner/repo",
			input: "owner/repo",
			want: ParsedSource{
				Type: SourceTypeGitHub,
				URL:  "https://github.com/owner/repo.git",
			},
		},
		{
			name:  "GitHub shorthand with subpath",
			input: "owner/repo/path/to/skill",
			want: ParsedSource{
				Type:    SourceTypeGitHub,
				URL:     "https://github.com/owner/repo.git",
				Subpath: "path/to/skill",
			},
		},
		{
			name:  "GitHub URL",
			input: "https://github.com/owner/repo",
			want: ParsedSource{
				Type: SourceTypeGitHub,
				URL:  "https://github.com/owner/repo.git",
			},
		},
		{
			name:  "GitHub URL with .git",
			input: "https://github.com/owner/repo.git",
			want: ParsedSource{
				Type: SourceTypeGitHub,
				URL:  "https://github.com/owner/repo.git",
			},
		},
		{
			name:  "GitHub tree URL",
			input: "https://github.com/owner/repo/tree/main/path/to/skill",
			want: ParsedSource{
				Type:    SourceTypeGitHub,
				URL:     "https://github.com/owner/repo.git",
				Subpath: "path/to/skill",
			},
		},
		{
			name:  "GitLab URL",
			input: "https://gitlab.com/owner/repo",
			want: ParsedSource{
				Type: SourceTypeGitLab,
				URL:  "https://gitlab.com/owner/repo.git",
			},
		},
		{
			name:  "GitLab tree URL",
			input: "https://gitlab.com/owner/repo/-/tree/main/path/to/skill",
			want: ParsedSource{
				Type:    SourceTypeGitLab,
				URL:     "https://gitlab.com/owner/repo.git",
				Subpath: "path/to/skill",
			},
		},
		{
			name:  "Generic git URL",
			input: "git@github.com:owner/repo.git",
			want: ParsedSource{
				Type: SourceTypeGit,
				URL:  "git@github.com:owner/repo.git",
			},
		},
		{
			name:  "HTTPS git URL",
			input: "https://example.com/repo.git",
			want: ParsedSource{
				Type: SourceTypeGit,
				URL:  "https://example.com/repo.git",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseSource(tt.input)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want.Type, got.Type)
			assert.Equal(t, tt.want.URL, got.URL)
			assert.Equal(t, tt.want.Subpath, got.Subpath)
		})
	}
}

func TestSourceType_String(t *testing.T) {
	assert.Equal(t, "github", SourceTypeGitHub.String())
	assert.Equal(t, "gitlab", SourceTypeGitLab.String())
	assert.Equal(t, "git", SourceTypeGit.String())
}
