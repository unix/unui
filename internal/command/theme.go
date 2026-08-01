package command

import (
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/spf13/cobra"
	"github.com/unix/unui/internal/home"
	"github.com/unix/unui/internal/message"
	"github.com/unix/unui/internal/theme"
)

const themeWhyText = `The active unUI theme is a local fallback used when an agent assembles final preview HTML. It does not override an established Tailwind CSS project theme: unUI respects the project's existing theme first. The local theme is consulted for previews and for projects without an established Tailwind theme.`

type activeThemeState struct {
	ConfiguredName string
	Effective      theme.Theme
	Missing        bool
	Warning        string
}

type showThemeData struct {
	BuiltIn        bool   `json:"builtIn"`
	ConfiguredName string `json:"configuredName"`
	CSS            string `json:"css"`
	Fallback       bool   `json:"fallback"`
	Missing        bool   `json:"missing"`
	Name           string `json:"name"`
	Path           string `json:"path,omitempty"`
	Warning        string `json:"warning,omitempty"`
}

type listThemeItem struct {
	Active    bool   `json:"active"`
	BuiltIn   bool   `json:"builtIn"`
	Effective bool   `json:"effective"`
	Missing   bool   `json:"missing"`
	Name      string `json:"name"`
	Path      string `json:"path,omitempty"`
}

type listThemeData struct {
	ConfiguredName string          `json:"configuredName"`
	EffectiveName  string          `json:"effectiveName"`
	Themes         []listThemeItem `json:"themes"`
	Warning        string          `json:"warning,omitempty"`
}

func (a *app) themeCommand() *cobra.Command {
	command := &cobra.Command{
		Use:   "theme [command]",
		Short: "Manage local fallback themes",
		Long:  "Inspect and manage the local Tailwind theme used by the bundled unUI skill as a fallback.",
		Args:  rootArgs,
		RunE:  a.runThemeList,
	}
	command.AddCommand(
		a.themeListCommand(),
		a.themeShowCommand(),
		a.themeNewCommand(),
		a.themeRemoveCommand(),
		a.themeActivateCommand(),
		a.themeWhyCommand(),
	)
	return command
}

func (a *app) themeListCommand() *cobra.Command {
	return &cobra.Command{
		Use:     "list",
		Short:   "List local themes",
		Args:    noArgs,
		Example: "  unui theme list\n  unui theme list --json",
		RunE:    a.runThemeList,
	}
}

func (a *app) runThemeList(cmd *cobra.Command, _ []string) error {
	state, err := a.activeThemeState()
	if err != nil {
		return err
	}
	available, err := a.themeStore.List()
	if err != nil {
		return themeStoreCommandError(err)
	}
	items := make([]listThemeItem, 0, len(available)+1)
	foundConfigured := false
	for _, availableTheme := range available {
		active := availableTheme.Name == state.ConfiguredName
		if active {
			foundConfigured = true
		}
		items = append(items, listThemeItem{
			Active:    active,
			BuiltIn:   availableTheme.BuiltIn,
			Effective: availableTheme.Name == state.Effective.Name,
			Missing:   active && state.Missing,
			Name:      availableTheme.Name,
			Path:      availableTheme.Path,
		})
	}
	if !foundConfigured {
		path, _ := a.themeStore.Path(state.ConfiguredName)
		items = append(items, listThemeItem{
			Active:  true,
			Missing: true,
			Name:    state.ConfiguredName,
			Path:    path,
		})
	}
	sort.SliceStable(items, func(left, right int) bool {
		leftRank := themeListRank(items[left])
		rightRank := themeListRank(items[right])
		if leftRank != rightRank {
			return leftRank < rightRank
		}
		return items[left].Name < items[right].Name
	})
	if err := a.writeThemeWarning(cmd, state.Warning); err != nil {
		return err
	}
	return a.printer().Success(
		listThemeData{
			ConfiguredName: state.ConfiguredName,
			EffectiveName:  state.Effective.Name,
			Themes:         items,
			Warning:        state.Warning,
		},
		formatThemeList(items),
	)
}

func (a *app) themeShowCommand() *cobra.Command {
	return &cobra.Command{
		Use:     "show",
		Short:   "Print the effective local theme CSS",
		Args:    noArgs,
		Example: "  unui theme show\n  unui theme show --json",
		RunE: func(cmd *cobra.Command, _ []string) error {
			state, err := a.activeThemeState()
			if err != nil {
				return err
			}
			if err := a.writeThemeWarning(cmd, state.Warning); err != nil {
				return err
			}
			if a.json {
				return a.printer().Success(
					showThemeData{
						BuiltIn:        state.Effective.BuiltIn,
						ConfiguredName: state.ConfiguredName,
						CSS:            state.Effective.CSS,
						Fallback:       state.Missing,
						Missing:        state.Missing,
						Name:           state.Effective.Name,
						Path:           state.Effective.Path,
						Warning:        state.Warning,
					},
					"",
				)
			}
			if _, err := io.WriteString(cmd.OutOrStdout(), state.Effective.CSS); err != nil {
				return internalError("OUTPUT_FAILED", err)
			}
			return nil
		},
	}
}

func (a *app) themeNewCommand() *cobra.Command {
	var name string
	command := &cobra.Command{
		Use:   "new",
		Short: "Create a theme from the built-in default",
		Args:  noArgs,
		Example: `  unui theme new
  unui theme new --name warm-gray
  unui theme new --name warm-gray --json`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if !cmd.Flags().Changed("name") {
				if a.json {
					return newCommandError(
						"THEME_NAME_REQUIRED",
						message.ThemeNameRequired(),
						map[string]any{"option": "--name"},
					)
				}
				value, err := promptForValue(
					cmd.InOrStdin(),
					cmd.ErrOrStderr(),
					"Theme name",
				)
				if err != nil {
					return internalError("PROMPT_FAILED", err)
				}
				name = value
			}
			name = strings.TrimSpace(name)
			created, err := a.themeStore.Create(name)
			if err != nil {
				return themeMutationCommandError(err, name)
			}
			state, err := a.activeThemeState()
			if err != nil {
				return err
			}
			if err := a.writeThemeWarning(cmd, state.Warning); err != nil {
				return err
			}
			return a.printer().Success(
				map[string]any{
					"active":     false,
					"created":    true,
					"forkedFrom": theme.DefaultName,
					"name":       created.Name,
					"path":       created.Path,
					"warning":    state.Warning,
				},
				fmt.Sprintf(
					"%s\n%s",
					a.printer().Done("Theme created", home.DisplayPath(created.Path)),
					a.printer().Info("Next", "Edit the theme file, then activate it when ready."),
				),
			)
		},
	}
	command.Flags().StringVar(&name, "name", "", "theme name")
	command.Flags().SortFlags = false
	return command
}

func (a *app) themeRemoveCommand() *cobra.Command {
	var name string
	command := &cobra.Command{
		Use:     "remove",
		Short:   "Remove a local theme",
		Args:    noArgs,
		Example: "  unui theme remove --name warm-gray",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if !cmd.Flags().Changed("name") {
				return missingRequiredOptionError("--name", cmd)
			}
			name = strings.TrimSpace(name)
			if name == theme.DefaultName {
				return themeMutationCommandError(theme.ErrDefaultImmutable, name)
			}
			state, err := a.activeThemeState()
			if err != nil {
				return err
			}
			if name == state.ConfiguredName {
				if _, readErr := a.themeStore.Read(name); readErr == nil {
					return newCommandError(
						"ACTIVE_THEME_REMOVE_FORBIDDEN",
						message.ActiveThemeRemoveForbidden(name),
						map[string]any{"name": name},
					)
				}
			}
			if err := a.themeStore.Remove(name); err != nil {
				return themeMutationCommandError(err, name)
			}
			state, err = a.activeThemeState()
			if err != nil {
				return err
			}
			if err := a.writeThemeWarning(cmd, state.Warning); err != nil {
				return err
			}
			return a.printer().Success(
				map[string]any{
					"name":    name,
					"removed": true,
					"warning": state.Warning,
				},
				a.printer().Done("Theme removed", name),
			)
		},
	}
	command.Flags().StringVar(&name, "name", "", "theme name")
	command.Flags().SortFlags = false
	return command
}

func (a *app) themeActivateCommand() *cobra.Command {
	var name string
	command := &cobra.Command{
		Use:     "activate",
		Short:   "Activate a local theme",
		Args:    noArgs,
		Example: "  unui theme activate --name warm-gray",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if !cmd.Flags().Changed("name") {
				return missingRequiredOptionError("--name", cmd)
			}
			name = strings.TrimSpace(name)
			selected, err := a.themeStore.Read(name)
			if err != nil {
				return themeMutationCommandError(err, name)
			}
			if err := a.configStore.SetTheme(name); err != nil {
				return configCommandError(err)
			}
			return a.printer().Success(
				map[string]any{
					"activated": true,
					"builtIn":   selected.BuiltIn,
					"name":      selected.Name,
					"path":      selected.Path,
				},
				a.printer().Done("Theme activated", selected.Name),
			)
		},
	}
	command.Flags().StringVar(&name, "name", "", "theme name")
	command.Flags().SortFlags = false
	return command
}

func (a *app) themeWhyCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "why",
		Short: "Explain when the local theme is used",
		Args:  noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			state, err := a.activeThemeState()
			if err != nil {
				return err
			}
			if err := a.writeThemeWarning(cmd, state.Warning); err != nil {
				return err
			}
			return a.printer().Success(
				map[string]any{
					"configuredName": state.ConfiguredName,
					"effectiveName":  state.Effective.Name,
					"explanation":    themeWhyText,
					"missing":        state.Missing,
					"warning":        state.Warning,
				},
				themeWhyText,
			)
		},
	}
}

func (a *app) activeThemeState() (activeThemeState, error) {
	values, err := a.configStore.Load()
	if err != nil {
		return activeThemeState{}, configCommandError(err)
	}
	configuredName := values.EffectiveTheme()
	selected, err := a.themeStore.Read(configuredName)
	if err == nil {
		return activeThemeState{
			ConfiguredName: configuredName,
			Effective:      selected,
		}, nil
	}
	if configuredName == theme.DefaultName {
		return activeThemeState{}, themeStoreCommandError(err)
	}
	fallback, fallbackErr := theme.Default()
	if fallbackErr != nil {
		return activeThemeState{}, themeStoreCommandError(fallbackErr)
	}
	warning := fmt.Sprintf(
		"Active theme %q is [missing]. The default theme is used by `unui theme show`; run `unui theme activate --name <theme-name>` to switch themes.",
		configuredName,
	)
	return activeThemeState{
		ConfiguredName: configuredName,
		Effective:      fallback,
		Missing:        true,
		Warning:        warning,
	}, nil
}

func (a *app) writeThemeWarning(cmd *cobra.Command, warning string) error {
	if a.json || warning == "" {
		return nil
	}
	printer := a.printer()
	printer.Stdout = cmd.ErrOrStderr()
	if _, err := fmt.Fprintln(cmd.ErrOrStderr(), printer.Warning(warning)); err != nil {
		return internalError("OUTPUT_FAILED", err)
	}
	return nil
}

func themeListRank(item listThemeItem) int {
	if item.Active {
		return 0
	}
	if item.Effective {
		return 1
	}
	return 2
}

func formatThemeList(themes []listThemeItem) string {
	width := 0
	for _, listedTheme := range themes {
		if len(listedTheme.Name) > width {
			width = len(listedTheme.Name)
		}
	}
	lines := make([]string, 0, len(themes))
	for _, listedTheme := range themes {
		marker := " "
		status := ""
		switch {
		case listedTheme.Missing:
			marker = "●"
			status = "[missing]"
		case listedTheme.Active:
			marker = "●"
		case listedTheme.Effective:
			status = "[fallback]"
		}
		location := home.DisplayPath(listedTheme.Path)
		if listedTheme.BuiltIn {
			location = "built-in"
		}
		lines = append(lines, strings.TrimSpace(fmt.Sprintf(
			"%s %-*s  %-10s %s",
			marker,
			width,
			listedTheme.Name,
			status,
			location,
		)))
	}
	return strings.Join(lines, "\n")
}

func themeMutationCommandError(err error, name string) error {
	switch {
	case errors.Is(err, theme.ErrInvalidName):
		return newCommandError(
			"INVALID_THEME_NAME",
			message.InvalidThemeName(name),
			map[string]any{"name": name},
		)
	case errors.Is(err, theme.ErrDefaultImmutable):
		return newCommandError(
			"DEFAULT_THEME_IMMUTABLE",
			message.DefaultThemeImmutable(),
			map[string]any{"name": name},
		)
	case errors.Is(err, theme.ErrAlreadyExists):
		return newCommandError(
			"THEME_ALREADY_EXISTS",
			message.ThemeAlreadyExists(name),
			map[string]any{"name": name},
		)
	case errors.Is(err, theme.ErrNotFound), errors.Is(err, theme.ErrNotRegular):
		return newCommandError(
			"THEME_NOT_FOUND",
			message.ThemeNotFound(name),
			map[string]any{"name": name},
		)
	default:
		return themeStoreCommandError(err)
	}
}

func themeStoreCommandError(err error) error {
	return newCommandError(
		"THEME_STORE_UNAVAILABLE",
		message.ThemeStoreUnavailable(),
		map[string]any{"error": err.Error()},
	)
}
