package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/alecthomas/kingpin/v2"
	"github.com/spf13/afero"

	"github.com/vercel-labs/add-skill/agent"
	"github.com/vercel-labs/add-skill/gitutil"
	"github.com/vercel-labs/add-skill/installer"
	"github.com/vercel-labs/add-skill/skill"
	"github.com/vercel-labs/add-skill/ui"
)

const version = "1.0.0"

var (
	app = kingpin.New("add-skill", "Install skills onto coding agents (OpenCode, Claude Code, Codex, Cursor)")

	source     = app.Arg("source", "Git repo URL, GitHub shorthand (owner/repo), or direct path to skill").Required().String()
	globalFlag = app.Flag("global", "Install skill globally (user-level) instead of project-level").Short('g').Bool()
	agentFlag  = app.Flag("agent", "Specify agents to install to (opencode, claude-code, codex, cursor)").Short('a').Strings()
	skillFlag  = app.Flag("skill", "Specify skill names to install (skip selection prompt)").Short('s').Strings()
	listFlag   = app.Flag("list", "List available skills in the repository without installing").Short('l').Bool()
	yesFlag    = app.Flag("yes", "Skip confirmation prompts").Short('y').Bool()
)

func main() {
	app.Version(version)
	app.HelpFlag.Short('h')
	kingpin.MustParse(app.Parse(os.Args[1:]))

	// Setup logging
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level: slog.LevelWarn,
	}))
	slog.SetDefault(logger)

	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	ctx := context.Background()
	fs := afero.NewOsFs()
	printer := ui.NewPrinter()
	prompter := ui.NewPrompter()

	printer.Intro()

	// Get home directory
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("failed to get home directory: %w", err)
	}

	// Get current working directory
	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("failed to get current directory: %w", err)
	}

	// Parse source
	parsed, err := gitutil.ParseSource(*source)
	if err != nil {
		return fmt.Errorf("failed to parse source: %w", err)
	}
	printer.Info(fmt.Sprintf("Source: %s", ui.Cyan(parsed.URL)))
	if parsed.Subpath != "" {
		printer.Info(fmt.Sprintf("Subpath: %s", ui.Dim(parsed.Subpath)))
	}

	// Clone repository
	var tempDir string
	err = ui.RunWithSpinner(ctx, "Cloning repository...", func() error {
		var cloneErr error
		tempDir, cloneErr = gitutil.Clone(ctx, parsed.URL, nil)
		return cloneErr
	})
	if err != nil {
		return fmt.Errorf("failed to clone repository: %w", err)
	}
	defer gitutil.Cleanup(tempDir)

	// Discover skills
	var skills []*skill.Skill
	err = ui.RunWithSpinner(ctx, "Discovering skills...", func() error {
		finder := skill.NewFinder(fs)
		var discoverErr error
		skills, discoverErr = finder.Discover(tempDir, parsed.Subpath)
		return discoverErr
	})
	if err != nil {
		return fmt.Errorf("failed to discover skills: %w", err)
	}

	if len(skills) == 0 {
		printer.Error("No skills found")
		printer.Info("Skills require a SKILL.md with name and description.")
		return fmt.Errorf("no valid skills found")
	}

	printer.Success(fmt.Sprintf("Found %d skill(s)", len(skills)))

	// List mode
	if *listFlag {
		fmt.Println()
		printer.Step("Available Skills")
		for _, s := range skills {
			printer.Info(ui.Cyan(s.DisplayName()))
			printer.Message(ui.Dim(s.Description))
		}
		fmt.Println()
		printer.Info("Use --skill <name> to install specific skills")
		return nil
	}

	// Select skills
	var selectedSkills []*skill.Skill
	if len(*skillFlag) > 0 {
		// Filter by specified skill names
		selectedSkills = filterSkillsByName(skills, *skillFlag)
		if len(selectedSkills) == 0 {
			printer.Error(fmt.Sprintf("No matching skills found for: %v", *skillFlag))
			printer.Info("Available skills:")
			for _, s := range skills {
				printer.Message(fmt.Sprintf("- %s", s.DisplayName()))
			}
			return fmt.Errorf("no matching skills")
		}
		printer.Info(fmt.Sprintf("Selected: %s", formatSkillNames(selectedSkills)))
	} else if len(skills) == 1 {
		selectedSkills = skills
		printer.Info(fmt.Sprintf("Skill: %s", ui.Cyan(skills[0].DisplayName())))
		printer.Message(ui.Dim(skills[0].Description))
	} else if *yesFlag {
		selectedSkills = skills
		printer.Info(fmt.Sprintf("Installing all %d skills", len(skills)))
	} else {
		// Interactive selection
		var selectErr error
		selectedSkills, selectErr = prompter.SelectSkills(skills)
		if selectErr != nil {
			return fmt.Errorf("skill selection cancelled")
		}
	}

	// Determine target agents
	var targetAgents []agent.AgentType
	if len(*agentFlag) > 0 {
		// Parse specified agents
		for _, a := range *agentFlag {
			agentType, err := agent.ParseAgentType(a)
			if err != nil {
				printer.Error(fmt.Sprintf("Invalid agent: %s", a))
				printer.Info(fmt.Sprintf("Valid agents: %v", agent.AllAgentTypes()))
				return err
			}
			targetAgents = append(targetAgents, agentType)
		}
	} else {
		// Detect installed agents
		detector := agent.NewDetector(fs, homeDir)
		installedAgents := detector.DetectInstalled()
		printer.Info(fmt.Sprintf("Detected %d agent(s)", len(installedAgents)))

		if len(installedAgents) == 0 {
			if *yesFlag {
				targetAgents = agent.AllAgentTypes()
				printer.Info("Installing to all agents (none detected)")
			} else {
				printer.Warn("No coding agents detected. You can still install skills.")
				var selectErr error
				targetAgents, selectErr = prompter.SelectAgents(agent.AllAgentTypes(), nil)
				if selectErr != nil {
					return fmt.Errorf("agent selection cancelled")
				}
			}
		} else if len(installedAgents) == 1 || *yesFlag {
			targetAgents = installedAgents
			printer.Info(fmt.Sprintf("Installing to: %s", formatAgentNames(targetAgents)))
		} else {
			var selectErr error
			targetAgents, selectErr = prompter.SelectAgents(installedAgents, installedAgents)
			if selectErr != nil {
				return fmt.Errorf("agent selection cancelled")
			}
		}
	}

	// Determine scope
	installGlobally := *globalFlag
	if !*globalFlag && !*yesFlag {
		var scopeErr error
		installGlobally, scopeErr = prompter.SelectScope()
		if scopeErr != nil {
			return fmt.Errorf("scope selection cancelled")
		}
	}

	// Show installation summary
	inst := installer.New(fs, homeDir)
	opts := installer.Options{
		Global: installGlobally,
		Cwd:    cwd,
	}

	fmt.Println()
	printer.Step("Installation Summary")
	for _, s := range selectedSkills {
		printer.Info(ui.Cyan(s.DisplayName()))
		for _, a := range targetAgents {
			path := inst.GetInstallPath(s.DisplayName(), a, opts)
			cfg, _ := agent.GetConfig(a)
			installed := inst.IsInstalled(s.DisplayName(), a, opts)
			status := ""
			if installed {
				status = ui.Yellow(" (will overwrite)")
			}
			printer.Message(fmt.Sprintf("%s %s: %s%s", ui.IconArrow, cfg.DisplayName, ui.Dim(path), status))
		}
	}
	fmt.Println()

	// Confirm
	if !*yesFlag {
		confirmed, err := prompter.Confirm("Proceed with installation?")
		if err != nil || !confirmed {
			printer.Info("Installation cancelled")
			return nil
		}
	}

	// Install
	type installResult struct {
		skill   string
		agent   string
		success bool
		path    string
		err     string
	}
	var results []installResult

	err = ui.RunWithSpinner(ctx, "Installing skills...", func() error {
		for _, s := range selectedSkills {
			for _, a := range targetAgents {
				result := inst.Install(s, a, opts)
				cfg, _ := agent.GetConfig(a)
				results = append(results, installResult{
					skill:   s.DisplayName(),
					agent:   cfg.DisplayName,
					success: result.Success,
					path:    result.Path,
					err:     result.Error,
				})
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("installation failed: %w", err)
	}

	// Report results
	fmt.Println()
	var successful, failed []installResult
	for _, r := range results {
		if r.success {
			successful = append(successful, r)
		} else {
			failed = append(failed, r)
		}
	}

	if len(successful) > 0 {
		printer.Success(fmt.Sprintf("Successfully installed %d skill(s)", len(successful)))
		for _, r := range successful {
			printer.Message(fmt.Sprintf("%s %s %s %s", ui.IconSuccess, r.skill, ui.IconArrow, r.agent))
			printer.Message(fmt.Sprintf("  %s", ui.Dim(r.path)))
		}
	}

	if len(failed) > 0 {
		fmt.Println()
		printer.Error(fmt.Sprintf("Failed to install %d skill(s)", len(failed)))
		for _, r := range failed {
			printer.Message(fmt.Sprintf("%s %s %s %s", ui.IconError, r.skill, ui.IconArrow, r.agent))
			printer.Message(fmt.Sprintf("  %s", ui.Dim(r.err)))
		}
	}

	printer.Outro(ui.Green("Done!"))
	return nil
}

func filterSkillsByName(skills []*skill.Skill, names []string) []*skill.Skill {
	var result []*skill.Skill
	for _, s := range skills {
		for _, name := range names {
			if s.Name == name || s.DisplayName() == name {
				result = append(result, s)
				break
			}
		}
	}
	return result
}

func formatSkillNames(skills []*skill.Skill) string {
	names := make([]string, len(skills))
	for i, s := range skills {
		names[i] = ui.Cyan(s.DisplayName())
	}
	return fmt.Sprintf("%v", names)
}

func formatAgentNames(agents []agent.AgentType) string {
	names := make([]string, len(agents))
	for i, a := range agents {
		cfg, _ := agent.GetConfig(a)
		names[i] = ui.Cyan(cfg.DisplayName)
	}
	return fmt.Sprintf("%v", names)
}
