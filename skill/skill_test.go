package skill

import (
	"testing"

	"github.com/spf13/afero"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseSkillMd(t *testing.T) {
	t.Run("parses valid SKILL.md", func(t *testing.T) {
		fs := afero.NewMemMapFs()
		content := `---
name: test-skill
description: A test skill for testing
---

# Test Skill

This is the skill content.
`
		_ = afero.WriteFile(fs, "/skills/test/SKILL.md", []byte(content), 0644)

		finder := NewFinder(fs)
		skill, err := finder.ParseSkillMd("/skills/test/SKILL.md")

		require.NoError(t, err)
		assert.Equal(t, "test-skill", skill.Name)
		assert.Equal(t, "A test skill for testing", skill.Description)
		assert.Equal(t, "/skills/test", skill.Path)
	})

	t.Run("returns error when name is missing", func(t *testing.T) {
		fs := afero.NewMemMapFs()
		content := `---
description: Missing name field
---

Content
`
		_ = afero.WriteFile(fs, "/skills/test/SKILL.md", []byte(content), 0644)

		finder := NewFinder(fs)
		_, err := finder.ParseSkillMd("/skills/test/SKILL.md")

		assert.Error(t, err)
	})

	t.Run("returns error when description is missing", func(t *testing.T) {
		fs := afero.NewMemMapFs()
		content := `---
name: no-description
---

Content
`
		_ = afero.WriteFile(fs, "/skills/test/SKILL.md", []byte(content), 0644)

		finder := NewFinder(fs)
		_, err := finder.ParseSkillMd("/skills/test/SKILL.md")

		assert.Error(t, err)
	})

	t.Run("returns error when file does not exist", func(t *testing.T) {
		fs := afero.NewMemMapFs()

		finder := NewFinder(fs)
		_, err := finder.ParseSkillMd("/nonexistent/SKILL.md")

		assert.Error(t, err)
	})
}

func TestDiscover(t *testing.T) {
	t.Run("discovers skill in direct path", func(t *testing.T) {
		fs := afero.NewMemMapFs()
		content := `---
name: direct-skill
description: Direct skill
---
Content
`
		_ = fs.MkdirAll("/repo/myskill", 0755)
		_ = afero.WriteFile(fs, "/repo/myskill/SKILL.md", []byte(content), 0644)

		finder := NewFinder(fs)
		skills, err := finder.Discover("/repo/myskill", "")

		require.NoError(t, err)
		require.Len(t, skills, 1)
		assert.Equal(t, "direct-skill", skills[0].Name)
	})

	t.Run("discovers skills in skills/ directory", func(t *testing.T) {
		fs := afero.NewMemMapFs()
		skill1 := `---
name: skill-one
description: First skill
---
`
		skill2 := `---
name: skill-two
description: Second skill
---
`
		_ = fs.MkdirAll("/repo/skills/one", 0755)
		_ = fs.MkdirAll("/repo/skills/two", 0755)
		_ = afero.WriteFile(fs, "/repo/skills/one/SKILL.md", []byte(skill1), 0644)
		_ = afero.WriteFile(fs, "/repo/skills/two/SKILL.md", []byte(skill2), 0644)

		finder := NewFinder(fs)
		skills, err := finder.Discover("/repo", "")

		require.NoError(t, err)
		assert.Len(t, skills, 2)
	})

	t.Run("discovers skills with subpath", func(t *testing.T) {
		fs := afero.NewMemMapFs()
		content := `---
name: subpath-skill
description: Skill in subpath
---
`
		_ = fs.MkdirAll("/repo/path/to/myskill", 0755)
		_ = afero.WriteFile(fs, "/repo/path/to/myskill/SKILL.md", []byte(content), 0644)

		finder := NewFinder(fs)
		skills, err := finder.Discover("/repo", "path/to/myskill")

		require.NoError(t, err)
		require.Len(t, skills, 1)
		assert.Equal(t, "subpath-skill", skills[0].Name)
	})

	t.Run("deduplicates skills by name", func(t *testing.T) {
		fs := afero.NewMemMapFs()
		content := `---
name: same-name
description: Same name skill
---
`
		_ = fs.MkdirAll("/repo/skills/a", 0755)
		_ = fs.MkdirAll("/repo/skills/b", 0755)
		_ = afero.WriteFile(fs, "/repo/skills/a/SKILL.md", []byte(content), 0644)
		_ = afero.WriteFile(fs, "/repo/skills/b/SKILL.md", []byte(content), 0644)

		finder := NewFinder(fs)
		skills, err := finder.Discover("/repo", "")

		require.NoError(t, err)
		assert.Len(t, skills, 1) // deduplicated
	})

	t.Run("returns empty when no skills found", func(t *testing.T) {
		fs := afero.NewMemMapFs()
		_ = fs.MkdirAll("/repo", 0755)

		finder := NewFinder(fs)
		skills, err := finder.Discover("/repo", "")

		require.NoError(t, err)
		assert.Empty(t, skills)
	})

	t.Run("skips node_modules and .git directories", func(t *testing.T) {
		fs := afero.NewMemMapFs()
		content := `---
name: hidden-skill
description: Should not be found
---
`
		_ = fs.MkdirAll("/repo/node_modules/pkg", 0755)
		_ = fs.MkdirAll("/repo/.git/hooks", 0755)
		_ = afero.WriteFile(fs, "/repo/node_modules/pkg/SKILL.md", []byte(content), 0644)
		_ = afero.WriteFile(fs, "/repo/.git/hooks/SKILL.md", []byte(content), 0644)

		finder := NewFinder(fs)
		skills, err := finder.Discover("/repo", "")

		require.NoError(t, err)
		assert.Empty(t, skills)
	})
}

func TestSkill_DisplayName(t *testing.T) {
	t.Run("returns name when set", func(t *testing.T) {
		s := Skill{Name: "my-skill", Path: "/path/to/skill"}
		assert.Equal(t, "my-skill", s.DisplayName())
	})

	t.Run("returns path basename when name is empty", func(t *testing.T) {
		s := Skill{Name: "", Path: "/path/to/my-skill"}
		assert.Equal(t, "my-skill", s.DisplayName())
	})
}
