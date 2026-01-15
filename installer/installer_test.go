package installer

import (
	"testing"

	"github.com/spf13/afero"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/vercel-labs/add-skill/agent"
	"github.com/vercel-labs/add-skill/skill"
)

func TestInstall(t *testing.T) {
	t.Run("installs skill to project directory", func(t *testing.T) {
		fs := afero.NewMemMapFs()

		// Create source skill
		_ = fs.MkdirAll("/source/my-skill", 0755)
		_ = afero.WriteFile(fs, "/source/my-skill/SKILL.md", []byte("# Skill"), 0644)
		_ = afero.WriteFile(fs, "/source/my-skill/README.md", []byte("# README"), 0644)

		s := &skill.Skill{
			Name:        "my-skill",
			Description: "Test skill",
			Path:        "/source/my-skill",
		}

		inst := New(fs, "/home/user")
		result := inst.Install(s, agent.ClaudeCode, Options{
			Cwd: "/project",
		})

		require.True(t, result.Success)
		assert.Equal(t, "/project/.claude/skills/my-skill", result.Path)

		// Verify files were copied
		exists, _ := afero.Exists(fs, "/project/.claude/skills/my-skill/SKILL.md")
		assert.True(t, exists)
		exists, _ = afero.Exists(fs, "/project/.claude/skills/my-skill/README.md")
		assert.True(t, exists)
	})

	t.Run("installs skill globally", func(t *testing.T) {
		fs := afero.NewMemMapFs()

		_ = fs.MkdirAll("/source/my-skill", 0755)
		_ = afero.WriteFile(fs, "/source/my-skill/SKILL.md", []byte("# Skill"), 0644)

		s := &skill.Skill{
			Name:        "my-skill",
			Description: "Test skill",
			Path:        "/source/my-skill",
		}

		inst := New(fs, "/home/user")
		result := inst.Install(s, agent.ClaudeCode, Options{
			Global: true,
		})

		require.True(t, result.Success)
		assert.Equal(t, "/home/user/.claude/skills/my-skill", result.Path)
	})

	t.Run("installs to different agents", func(t *testing.T) {
		fs := afero.NewMemMapFs()

		_ = fs.MkdirAll("/source/my-skill", 0755)
		_ = afero.WriteFile(fs, "/source/my-skill/SKILL.md", []byte("# Skill"), 0644)

		s := &skill.Skill{
			Name:        "my-skill",
			Description: "Test skill",
			Path:        "/source/my-skill",
		}

		inst := New(fs, "/home/user")

		tests := []struct {
			agent    agent.AgentType
			wantPath string
		}{
			{agent.OpenCode, "/project/.opencode/skill/my-skill"},
			{agent.ClaudeCode, "/project/.claude/skills/my-skill"},
			{agent.Codex, "/project/.codex/skills/my-skill"},
			{agent.Cursor, "/project/.cursor/skills/my-skill"},
		}

		for _, tt := range tests {
			result := inst.Install(s, tt.agent, Options{Cwd: "/project"})
			assert.True(t, result.Success)
			assert.Equal(t, tt.wantPath, result.Path)
		}
	})

	t.Run("returns error when source does not exist", func(t *testing.T) {
		fs := afero.NewMemMapFs()

		s := &skill.Skill{
			Name:        "my-skill",
			Description: "Test skill",
			Path:        "/nonexistent",
		}

		inst := New(fs, "/home/user")
		result := inst.Install(s, agent.ClaudeCode, Options{Cwd: "/project"})

		assert.False(t, result.Success)
		assert.NotEmpty(t, result.Error)
	})
}

func TestIsInstalled(t *testing.T) {
	t.Run("returns true when skill exists", func(t *testing.T) {
		fs := afero.NewMemMapFs()
		_ = fs.MkdirAll("/project/.claude/skills/my-skill", 0755)

		inst := New(fs, "/home/user")
		installed := inst.IsInstalled("my-skill", agent.ClaudeCode, Options{Cwd: "/project"})

		assert.True(t, installed)
	})

	t.Run("returns false when skill does not exist", func(t *testing.T) {
		fs := afero.NewMemMapFs()

		inst := New(fs, "/home/user")
		installed := inst.IsInstalled("my-skill", agent.ClaudeCode, Options{Cwd: "/project"})

		assert.False(t, installed)
	})
}

func TestGetInstallPath(t *testing.T) {
	fs := afero.NewMemMapFs()
	inst := New(fs, "/home/user")

	t.Run("returns project path", func(t *testing.T) {
		path := inst.GetInstallPath("my-skill", agent.ClaudeCode, Options{Cwd: "/project"})
		assert.Equal(t, "/project/.claude/skills/my-skill", path)
	})

	t.Run("returns global path", func(t *testing.T) {
		path := inst.GetInstallPath("my-skill", agent.ClaudeCode, Options{Global: true})
		assert.Equal(t, "/home/user/.claude/skills/my-skill", path)
	})
}
