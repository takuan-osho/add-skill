package ui

import (
	"fmt"

	"github.com/charmbracelet/huh"

	"github.com/vercel-labs/add-skill/agent"
	"github.com/vercel-labs/add-skill/skill"
)

// Prompter handles interactive prompts.
type Prompter struct {
	accessible bool
}

// NewPrompter creates a new Prompter.
func NewPrompter() *Prompter {
	return &Prompter{}
}

// SetAccessible enables accessible mode.
func (p *Prompter) SetAccessible(accessible bool) {
	p.accessible = accessible
}

// SelectSkills prompts the user to select skills.
func (p *Prompter) SelectSkills(skills []*skill.Skill) ([]*skill.Skill, error) {
	if len(skills) == 0 {
		return nil, fmt.Errorf("no skills to select")
	}

	if len(skills) == 1 {
		return skills, nil
	}

	options := make([]huh.Option[*skill.Skill], len(skills))
	for i, s := range skills {
		desc := s.Description
		if len(desc) > 60 {
			desc = desc[:57] + "..."
		}
		options[i] = huh.NewOption(
			fmt.Sprintf("%s - %s", s.DisplayName(), Dim(desc)),
			s,
		)
	}

	var selected []*skill.Skill
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewMultiSelect[*skill.Skill]().
				Title("Select skills to install").
				Options(options...).
				Value(&selected),
		),
	).WithAccessible(p.accessible)

	if err := form.Run(); err != nil {
		return nil, err
	}

	if len(selected) == 0 {
		return nil, fmt.Errorf("no skills selected")
	}

	return selected, nil
}

// SelectAgents prompts the user to select agents.
func (p *Prompter) SelectAgents(agents []agent.AgentType, preselected []agent.AgentType) ([]agent.AgentType, error) {
	if len(agents) == 0 {
		return nil, fmt.Errorf("no agents to select")
	}

	options := make([]huh.Option[agent.AgentType], len(agents))
	for i, a := range agents {
		cfg, _ := agent.GetConfig(a)
		options[i] = huh.NewOption(cfg.DisplayName, a).Selected(contains(preselected, a))
	}

	var selected []agent.AgentType
	form := huh.NewForm(
		huh.NewGroup(
			huh.NewMultiSelect[agent.AgentType]().
				Title("Select agents to install skills to").
				Options(options...).
				Value(&selected),
		),
	).WithAccessible(p.accessible)

	if err := form.Run(); err != nil {
		return nil, err
	}

	if len(selected) == 0 {
		return nil, fmt.Errorf("no agents selected")
	}

	return selected, nil
}

// SelectScope prompts the user to select installation scope.
func (p *Prompter) SelectScope() (global bool, err error) {
	options := []huh.Option[bool]{
		huh.NewOption("Project (install in current directory)", false),
		huh.NewOption("Global (install in home directory)", true),
	}

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[bool]().
				Title("Installation scope").
				Options(options...).
				Value(&global),
		),
	).WithAccessible(p.accessible)

	if err := form.Run(); err != nil {
		return false, err
	}

	return global, nil
}

// Confirm prompts the user to confirm an action.
func (p *Prompter) Confirm(message string) (bool, error) {
	var confirmed bool

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewConfirm().
				Title(message).
				Affirmative("Yes").
				Negative("No").
				Value(&confirmed),
		),
	).WithAccessible(p.accessible)

	if err := form.Run(); err != nil {
		return false, err
	}

	return confirmed, nil
}

func contains(slice []agent.AgentType, item agent.AgentType) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
