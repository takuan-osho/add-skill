package agent

import (
	"testing"

	"github.com/spf13/afero"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAgentType_IsValid(t *testing.T) {
	tests := []struct {
		name  string
		agent AgentType
		want  bool
	}{
		{"opencode is valid", OpenCode, true},
		{"claude-code is valid", ClaudeCode, true},
		{"codex is valid", Codex, true},
		{"cursor is valid", Cursor, true},
		{"empty is invalid", AgentType(""), false},
		{"unknown is invalid", AgentType("unknown"), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.agent.IsValid()
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestAgentType_String(t *testing.T) {
	tests := []struct {
		agent AgentType
		want  string
	}{
		{OpenCode, "opencode"},
		{ClaudeCode, "claude-code"},
		{Codex, "codex"},
		{Cursor, "cursor"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.agent.String())
		})
	}
}

func TestGetConfig(t *testing.T) {
	t.Run("returns config for valid agent", func(t *testing.T) {
		cfg, err := GetConfig(ClaudeCode)
		require.NoError(t, err)
		assert.Equal(t, "Claude Code", cfg.DisplayName)
		assert.Equal(t, ".claude/skills", cfg.SkillsDir)
	})

	t.Run("returns error for invalid agent", func(t *testing.T) {
		_, err := GetConfig(AgentType("invalid"))
		assert.Error(t, err)
	})
}

func TestAllAgentTypes(t *testing.T) {
	agents := AllAgentTypes()
	assert.Len(t, agents, 4)
	assert.Contains(t, agents, OpenCode)
	assert.Contains(t, agents, ClaudeCode)
	assert.Contains(t, agents, Codex)
	assert.Contains(t, agents, Cursor)
}

func TestParseAgentType(t *testing.T) {
	tests := []struct {
		input   string
		want    AgentType
		wantErr bool
	}{
		{"opencode", OpenCode, false},
		{"claude-code", ClaudeCode, false},
		{"codex", Codex, false},
		{"cursor", Cursor, false},
		{"OPENCODE", OpenCode, false}, // case insensitive
		{"Claude-Code", ClaudeCode, false},
		{"invalid", "", true},
		{"", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, err := ParseAgentType(tt.input)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.want, got)
			}
		})
	}
}

func TestDetectInstalled(t *testing.T) {
	t.Run("detects claude-code when .claude exists", func(t *testing.T) {
		fs := afero.NewMemMapFs()
		_ = fs.MkdirAll("/home/testuser/.claude", 0755)

		detector := NewDetector(fs, "/home/testuser")
		installed := detector.DetectInstalled()

		assert.Contains(t, installed, ClaudeCode)
	})

	t.Run("detects opencode when .config/opencode exists", func(t *testing.T) {
		fs := afero.NewMemMapFs()
		_ = fs.MkdirAll("/home/testuser/.config/opencode", 0755)

		detector := NewDetector(fs, "/home/testuser")
		installed := detector.DetectInstalled()

		assert.Contains(t, installed, OpenCode)
	})

	t.Run("detects multiple agents", func(t *testing.T) {
		fs := afero.NewMemMapFs()
		_ = fs.MkdirAll("/home/testuser/.claude", 0755)
		_ = fs.MkdirAll("/home/testuser/.codex", 0755)
		_ = fs.MkdirAll("/home/testuser/.cursor", 0755)

		detector := NewDetector(fs, "/home/testuser")
		installed := detector.DetectInstalled()

		assert.Len(t, installed, 3)
		assert.Contains(t, installed, ClaudeCode)
		assert.Contains(t, installed, Codex)
		assert.Contains(t, installed, Cursor)
	})

	t.Run("returns empty when no agents installed", func(t *testing.T) {
		fs := afero.NewMemMapFs()

		detector := NewDetector(fs, "/home/testuser")
		installed := detector.DetectInstalled()

		assert.Empty(t, installed)
	})
}

func TestDetector_IsInstalled(t *testing.T) {
	fs := afero.NewMemMapFs()
	_ = fs.MkdirAll("/home/testuser/.claude", 0755)

	detector := NewDetector(fs, "/home/testuser")

	assert.True(t, detector.IsInstalled(ClaudeCode))
	assert.False(t, detector.IsInstalled(Codex))
}
