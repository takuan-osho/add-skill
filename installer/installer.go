package installer

import (
	"io"
	"path/filepath"

	"github.com/spf13/afero"

	"github.com/vercel-labs/add-skill/agent"
	"github.com/vercel-labs/add-skill/skill"
)

// Result represents the result of an installation.
type Result struct {
	Success bool
	Path    string
	Error   string
}

// Options configures the installation.
type Options struct {
	Global bool
	Cwd    string
}

// Installer handles skill installation.
type Installer struct {
	fs      afero.Fs
	homeDir string
}

// New creates a new Installer.
func New(fs afero.Fs, homeDir string) *Installer {
	return &Installer{
		fs:      fs,
		homeDir: homeDir,
	}
}

// NewDefault creates an Installer using the real filesystem.
func NewDefault(homeDir string) *Installer {
	return &Installer{
		fs:      afero.NewOsFs(),
		homeDir: homeDir,
	}
}

// Install installs a skill for the given agent.
func (i *Installer) Install(s *skill.Skill, agentType agent.AgentType, opts Options) Result {
	skillName := s.DisplayName()
	targetDir := i.GetInstallPath(skillName, agentType, opts)

	// Create target directory
	if err := i.fs.MkdirAll(targetDir, 0755); err != nil {
		return Result{
			Success: false,
			Path:    targetDir,
			Error:   err.Error(),
		}
	}

	// Copy files
	if err := i.copyDirectory(s.Path, targetDir); err != nil {
		return Result{
			Success: false,
			Path:    targetDir,
			Error:   err.Error(),
		}
	}

	return Result{
		Success: true,
		Path:    targetDir,
	}
}

// IsInstalled checks if a skill is already installed.
func (i *Installer) IsInstalled(skillName string, agentType agent.AgentType, opts Options) bool {
	path := i.GetInstallPath(skillName, agentType, opts)
	exists, _ := afero.DirExists(i.fs, path)
	return exists
}

// GetInstallPath returns the installation path for a skill.
func (i *Installer) GetInstallPath(skillName string, agentType agent.AgentType, opts Options) string {
	cfg, err := agent.GetConfig(agentType)
	if err != nil {
		return ""
	}

	var baseDir string
	if opts.Global {
		// Calculate global path using our homeDir
		baseDir = i.globalSkillsDir(agentType, cfg)
	} else {
		cwd := opts.Cwd
		if cwd == "" {
			cwd = "."
		}
		baseDir = filepath.Join(cwd, cfg.SkillsDir)
	}

	return filepath.Join(baseDir, skillName)
}

func (i *Installer) globalSkillsDir(agentType agent.AgentType, cfg agent.Config) string {
	switch agentType {
	case agent.OpenCode:
		return filepath.Join(i.homeDir, ".config/opencode/skill")
	default:
		return filepath.Join(i.homeDir, cfg.SkillsDir)
	}
}

func (i *Installer) copyDirectory(src, dst string) error {
	entries, err := afero.ReadDir(i.fs, src)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		srcPath := filepath.Join(src, entry.Name())
		dstPath := filepath.Join(dst, entry.Name())

		if entry.IsDir() {
			if err := i.fs.MkdirAll(dstPath, 0755); err != nil {
				return err
			}
			if err := i.copyDirectory(srcPath, dstPath); err != nil {
				return err
			}
		} else {
			if err := i.copyFile(srcPath, dstPath); err != nil {
				return err
			}
		}
	}

	return nil
}

func (i *Installer) copyFile(src, dst string) error {
	srcFile, err := i.fs.Open(src)
	if err != nil {
		return err
	}
	defer srcFile.Close()

	dstFile, err := i.fs.Create(dst)
	if err != nil {
		return err
	}
	defer dstFile.Close()

	_, err = io.Copy(dstFile, srcFile)
	return err
}
