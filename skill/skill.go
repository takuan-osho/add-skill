package skill

import (
	"errors"
	"path/filepath"

	"github.com/adrg/frontmatter"
	"github.com/spf13/afero"
	"gopkg.in/yaml.v3"
)

// Skill represents an agent skill.
type Skill struct {
	Name        string
	Description string
	Path        string
	Metadata    map[string]string
}

// DisplayName returns the display name for the skill.
func (s *Skill) DisplayName() string {
	if s.Name != "" {
		return s.Name
	}
	return filepath.Base(s.Path)
}

// skillFrontmatter represents the YAML frontmatter in SKILL.md.
type skillFrontmatter struct {
	Name        string            `yaml:"name"`
	Description string            `yaml:"description"`
	Metadata    map[string]string `yaml:"metadata"`
}

// Finder discovers and parses skills.
type Finder struct {
	fs afero.Fs
}

// NewFinder creates a new Finder.
func NewFinder(fs afero.Fs) *Finder {
	return &Finder{fs: fs}
}

// NewDefaultFinder creates a Finder using the real filesystem.
func NewDefaultFinder() *Finder {
	return &Finder{fs: afero.NewOsFs()}
}

var skipDirs = map[string]bool{
	"node_modules": true,
	".git":         true,
	"dist":         true,
	"build":        true,
	"__pycache__":  true,
}

// ParseSkillMd parses a SKILL.md file.
func (f *Finder) ParseSkillMd(path string) (*Skill, error) {
	file, err := f.fs.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var fm skillFrontmatter
	_, err = frontmatter.Parse(file, &fm)
	if err != nil {
		return nil, err
	}

	if fm.Name == "" {
		return nil, errors.New("skill name is required")
	}
	if fm.Description == "" {
		return nil, errors.New("skill description is required")
	}

	return &Skill{
		Name:        fm.Name,
		Description: fm.Description,
		Path:        filepath.Dir(path),
		Metadata:    fm.Metadata,
	}, nil
}

// Discover discovers skills in the given base path.
func (f *Finder) Discover(basePath, subpath string) ([]*Skill, error) {
	searchPath := basePath
	if subpath != "" {
		searchPath = filepath.Join(basePath, subpath)
	}

	var skills []*Skill
	seenNames := make(map[string]bool)

	// Check if pointing directly at a skill
	if f.hasSkillMd(searchPath) {
		skill, err := f.ParseSkillMd(filepath.Join(searchPath, "SKILL.md"))
		if err == nil {
			skills = append(skills, skill)
			return skills, nil
		}
	}

	// Search priority directories
	priorityDirs := []string{
		searchPath,
		filepath.Join(searchPath, "skills"),
		filepath.Join(searchPath, "skills/.curated"),
		filepath.Join(searchPath, "skills/.experimental"),
		filepath.Join(searchPath, "skills/.system"),
		filepath.Join(searchPath, ".codex/skills"),
		filepath.Join(searchPath, ".claude/skills"),
		filepath.Join(searchPath, ".opencode/skill"),
		filepath.Join(searchPath, ".cursor/skills"),
	}

	for _, dir := range priorityDirs {
		found := f.scanDirectory(dir, seenNames)
		skills = append(skills, found...)
	}

	// Fall back to recursive search if nothing found
	if len(skills) == 0 {
		found := f.findSkillsRecursive(searchPath, 0, 5, seenNames)
		skills = append(skills, found...)
	}

	return skills, nil
}

func (f *Finder) hasSkillMd(dir string) bool {
	path := filepath.Join(dir, "SKILL.md")
	info, err := f.fs.Stat(path)
	if err != nil {
		return false
	}
	return !info.IsDir()
}

func (f *Finder) scanDirectory(dir string, seenNames map[string]bool) []*Skill {
	var skills []*Skill

	entries, err := afero.ReadDir(f.fs, dir)
	if err != nil {
		return skills
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		skillDir := filepath.Join(dir, entry.Name())
		if f.hasSkillMd(skillDir) {
			skill, err := f.ParseSkillMd(filepath.Join(skillDir, "SKILL.md"))
			if err == nil && !seenNames[skill.Name] {
				skills = append(skills, skill)
				seenNames[skill.Name] = true
			}
		}
	}

	return skills
}

func (f *Finder) findSkillsRecursive(dir string, depth, maxDepth int, seenNames map[string]bool) []*Skill {
	var skills []*Skill

	if depth > maxDepth {
		return skills
	}

	if f.hasSkillMd(dir) {
		skill, err := f.ParseSkillMd(filepath.Join(dir, "SKILL.md"))
		if err == nil && !seenNames[skill.Name] {
			skills = append(skills, skill)
			seenNames[skill.Name] = true
		}
	}

	entries, err := afero.ReadDir(f.fs, dir)
	if err != nil {
		return skills
	}

	for _, entry := range entries {
		if !entry.IsDir() || skipDirs[entry.Name()] {
			continue
		}

		subDir := filepath.Join(dir, entry.Name())
		found := f.findSkillsRecursive(subDir, depth+1, maxDepth, seenNames)
		skills = append(skills, found...)
	}

	return skills
}

// Register YAML format for frontmatter
func init() {
	frontmatter.NewFormat("---", "---", yaml.Unmarshal)
}
