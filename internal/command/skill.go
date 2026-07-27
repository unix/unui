package command

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/unix/unui/internal/home"
	"github.com/unix/unui/internal/message"
	"github.com/unix/unui/internal/skillinstall"
	bundledskill "github.com/unix/unui/skill"
)

type updateSkillData struct {
	CLIVersion   string                `json:"cliVersion"`
	SkillVersion string                `json:"skillVersion"`
	Targets      []skillinstall.Target `json:"targets"`
}

type showSkillData struct {
	CLIVersion   string `json:"cliVersion"`
	SkillVersion string `json:"skillVersion"`
	Text         string `json:"text"`
	Warning      string `json:"warning"`
}

const manualSkillWarning = `Warning: Advanced command

` + "`unui skill show`" + ` prints the bundled skill but does not install or configure it.
Continue only if you know how to add this skill to your agent manually.

If you continue, unUI will mark the skill as verified for the current CLI version.
For the default managed setup, cancel and run ` + "`unui skill update`" + ` instead.`

const manualSkillConfirmation = "I understand how to configure the skill manually. Continue?"

func (a *app) skillCommand() *cobra.Command {
	command := &cobra.Command{
		Use:   "skill [command]",
		Short: "Manage the bundled unUI skill",
		Long:  "Create or replace the bundled unUI skill for supported coding agents, or print its available text.",
		Args:  rootArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if a.json {
				return a.printer().Help(cmd, a.buildInfo.Version)
			}
			return cmd.Help()
		},
	}
	command.AddCommand(a.updateSkillCommand(), a.showSkillCommand())
	return command
}

func (a *app) updateSkillCommand() *cobra.Command {
	var client string
	command := &cobra.Command{
		Use:   "update",
		Short: "Create or replace the bundled skill for coding agents",
		Long: "Create or replace the user-level unUI skill for Codex, Claude Code, Cursor, " +
			"or every detected supported client with the version bundled in this CLI.",
		Args: noArgs,
		Example: `  unui skill update
  unui skill update --client codex
  unui skill update --client claude --json`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			userHome, err := os.UserHomeDir()
			if err != nil {
				return internalError("SKILL_HOME_UNAVAILABLE", err)
			}
			targets, err := skillinstall.Targets(userHome, client)
			switch {
			case errors.Is(err, skillinstall.ErrUnsupportedClient):
				return newCommandError(
					"UNSUPPORTED_CLIENT",
					message.UnsupportedValue(
						"client",
						client,
						cmd.CommandPath(),
					),
					map[string]any{
						"supported": skillinstall.SupportedClients(),
						"value":     client,
					},
				)
			case errors.Is(err, skillinstall.ErrNoClientDetected):
				return newCommandError(
					"SKILL_CLIENT_NOT_DETECTED",
					message.SkillClientNotDetected(),
					map[string]any{
						"supported": skillinstall.SupportedClients(),
					},
				)
			case err != nil:
				return internalError("SKILL_CLIENT_DETECTION_FAILED", err)
			}
			bundle, err := bundledskill.Bundle()
			if err != nil {
				return internalError("SKILL_BUNDLE_UNAVAILABLE", err)
			}

			lines := make([]string, 0, len(targets))
			for _, target := range targets {
				if err := skillinstall.Install(bundle, target); err != nil {
					return newCommandError(
						"SKILL_INSTALL_FAILED",
						message.SkillInstallFailed(),
						map[string]any{
							"client": target.Client,
							"error":  err.Error(),
							"path":   target.Path,
						},
					)
				}
				lines = append(
					lines,
					a.printer().Done(
						"Skill updated",
						target.DisplayName+" · "+home.DisplayPath(target.Path),
					),
				)
			}
			if err := a.configStore.SetSkillVerifiedForCLIVersion(
				a.buildInfo.Version,
			); err != nil {
				return configCommandError(err)
			}
			return a.printer().Success(
				updateSkillData{
					CLIVersion:   a.buildInfo.Version,
					SkillVersion: a.buildInfo.Version,
					Targets:      targets,
				},
				strings.Join(lines, "\n"),
			)
		},
	}
	command.Flags().StringVar(
		&client,
		"client",
		skillinstall.ClientAuto,
		"target client: auto, codex, claude, cursor, or all",
	)
	command.Flags().SortFlags = false
	return command
}

func (a *app) showSkillCommand() *cobra.Command {
	var yes bool
	command := &cobra.Command{
		Use:   "show",
		Short: "Print the bundled skill text",
		Args:  noArgs,
		Example: `  unui skill show
  unui skill show --yes
  unui skill show --yes --json`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if a.json && !yes {
				return newCommandError(
					"CONFIRMATION_REQUIRED",
					message.ManualSkillConfirmationRequired(),
					map[string]any{"option": "--yes"},
				)
			}
			confirmation := manualSkillConfirmation
			if !a.json {
				warningPrinter := a.printer()
				warningPrinter.Stdout = cmd.ErrOrStderr()
				warning := strings.Join(
					[]string{
						warningPrinter.Warning("Advanced command"),
						"  `unui skill show` prints the bundled skill without installing or configuring it.",
						"  Continue only if you know how to add it to your agent manually.",
						"",
						warningPrinter.Info(
							"Verification",
							"Continuing marks the skill as verified for unUI CLI "+a.buildInfo.Version+".",
						),
						warningPrinter.Info(
							"Default setup",
							"Cancel and run `unui skill update` instead.",
						),
					},
					"\n",
				)
				if _, err := fmt.Fprintf(
					cmd.ErrOrStderr(),
					"%s\n\n",
					warning,
				); err != nil {
					return internalError("OUTPUT_FAILED", err)
				}
				confirmation = warningPrinter.Info(
					"Confirm",
					manualSkillConfirmation,
				)
			}
			if !yes {
				confirmed, err := promptForConfirmation(
					cmd.InOrStdin(),
					cmd.ErrOrStderr(),
					confirmation,
				)
				if err != nil {
					return internalError("PROMPT_FAILED", err)
				}
				if !confirmed {
					return newCommandError(
						"SKILL_SHOW_CANCELED",
						message.SkillShowCanceled(),
						nil,
					)
				}
			}
			text, err := bundledskill.Text()
			if err != nil {
				return internalError("SKILL_BUNDLE_UNAVAILABLE", err)
			}
			if err := a.configStore.SetSkillVerifiedForCLIVersion(
				a.buildInfo.Version,
			); err != nil {
				return configCommandError(err)
			}
			return a.printer().Success(
				showSkillData{
					CLIVersion:   a.buildInfo.Version,
					SkillVersion: a.buildInfo.Version,
					Text:         text,
					Warning:      manualSkillWarning,
				},
				strings.TrimSuffix(text, "\n"),
			)
		},
	}
	command.Flags().BoolVarP(
		&yes,
		"yes",
		"Y",
		false,
		"confirm manual skill configuration",
	)
	command.Flags().SortFlags = false
	return command
}
