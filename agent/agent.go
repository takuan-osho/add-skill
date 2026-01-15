package agent

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/afero"
)

// AgentType represents a supported coding agent.
type AgentType string

const (
	OpenCode  AgentType = "opencode"
	ClaudeCode AgentType = "claude-code"
	Codex     AgentType = "codex"
	Cursor    AgentType = "cursor"
)

// Config holds configuration for a coding agent.
type Config struct {
	Name           string
	DisplayName    string
	SkillsDir      string
	GlobalSkillsDir string
}

var configs = map[AgentType]Config{
	OpenCode: {
		Name:        "opencode",
		DisplayName: "OpenCode",
		SkillsDir:   ".opencode/skill",
	},
	ClaudeCode: {
		Name:        "claude-code",
		DisplayName: "Claude Code",
		SkillsDir:   ".claude/skills",
	},
	Codex: {
		Name:        "codex",
		DisplayName: "Codex",
		SkillsDir:   ".codex/skills",
	},
	Cursor: {
		Name:        "cursor",
		DisplayName: "Cursor",
		SkillsDir:   ".cursor/skills",
	},
}

func init() {
	home, err := os.UserHomeDir()
	if err != nil {
		home = ""
	}

	// Set GlobalSkillsDir for each agent
	for k, v := range configs {
		switch k {
		case OpenCode:
			v.GlobalSkillsDir = filepath.Join(home, ".config/opencode/skill")
		default:
			v.GlobalSkillsDir = filepath.Join(home, v.SkillsDir)
		}
		configs[k] = v
	}
}

// IsValid returns true if the agent type is valid.
func (a AgentType) IsValid() bool {
	_, ok := configs[a]
	return ok
}

// String returns the string representation of the agent type.
func (a AgentType) String() string {
	return string(a)
}

// GetConfig returns the configuration for the given agent type.
func GetConfig(agent AgentType) (Config, error) {
	cfg, ok := configs[agent]
	if !ok {
		return Config{}, fmt.Errorf("unknown agent type: %s", agent)
	}
	return cfg, nil
}

// AllAgentTypes returns all supported agent types.
func AllAgentTypes() []AgentType {
	return []AgentType{OpenCode, ClaudeCode, Codex, Cursor}
}

// ParseAgentType parses a string into an AgentType.
func ParseAgentType(s string) (AgentType, error) {
	lower := strings.ToLower(s)
	agent := AgentType(lower)
	if !agent.IsValid() {
		return "", fmt.Errorf("invalid agent type: %s", s)
	}
	return agent, nil
}

// Detector detects installed coding agents.
type Detector struct {
	fs      afero.Fs
	homeDir string
}

// NewDetector creates a new Detector.
func NewDetector(fs afero.Fs, homeDir string) *Detector {
	return &Detector{
		fs:      fs,
		homeDir: homeDir,
	}
}

// NewDefaultDetector creates a Detector using the real filesystem.
func NewDefaultDetector() (*Detector, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get home directory: %w", err)
	}
	return &Detector{
		fs:      afero.NewOsFs(),
		homeDir: home,
	}, nil
}

// DetectInstalled returns a list of installed agent types.
func (d *Detector) DetectInstalled() []AgentType {
	var installed []AgentType
	for _, agent := range AllAgentTypes() {
		if d.IsInstalled(agent) {
			installed = append(installed, agent)
		}
	}
	return installed
}

// IsInstalled checks if a specific agent is installed.
func (d *Detector) IsInstalled(agent AgentType) bool {
	path := d.detectPath(agent)
	exists, _ := afero.DirExists(d.fs, path)
	return exists
}

func (d *Detector) detectPath(agent AgentType) string {
	switch agent {
	case OpenCode:
		return filepath.Join(d.homeDir, ".config/opencode")
	case ClaudeCode:
		return filepath.Join(d.homeDir, ".claude")
	case Codex:
		return filepath.Join(d.homeDir, ".codex")
	case Cursor:
		return filepath.Join(d.homeDir, ".cursor")
	default:
		return ""
	}
}
