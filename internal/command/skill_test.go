package command

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	cliconfig "github.com/unix/unui/internal/config"
	bundledskill "github.com/unix/unui/skill"
)

func TestSkillUpdateInstallsBundledSkillForCodex(t *testing.T) {
	userHome := t.TempDir()
	configPath := filepath.Join(userHome, "config.json")
	t.Setenv("HOME", userHome)
	t.Setenv("USERPROFILE", userHome)
	t.Setenv("UNUI_CONFIG_PATH", configPath)

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := execute(
		[]string{"skill", "update", "--client", "codex", "--json"},
		&stdout,
		&stderr,
		testBuildInfo,
	)
	if exitCode != 0 {
		t.Fatalf("unexpected exit code: %d\n%s", exitCode, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr must be empty in JSON mode: %q", stderr.String())
	}

	var envelope struct {
		Data updateSkillData `json:"data"`
		OK   bool            `json:"ok"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &envelope); err != nil {
		t.Fatalf("stdout is not one JSON document: %v", err)
	}
	if !envelope.OK || envelope.Data.SkillVersion == "" {
		t.Fatalf("unexpected envelope: %#v", envelope)
	}
	if len(envelope.Data.Targets) != 1 ||
		envelope.Data.Targets[0].Client != "codex" {
		t.Fatalf("unexpected targets: %#v", envelope.Data.Targets)
	}

	path := filepath.Join(
		userHome,
		".agents",
		"skills",
		"unui",
		"SKILL.md",
	)
	payload, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read installed skill: %v", err)
	}
	if !strings.Contains(string(payload), "name: unui") {
		t.Fatalf("unexpected skill content:\n%s", payload)
	}
	values, err := (cliconfig.Store{FilePath: configPath}).Load()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	if !values.SkillVerifiedFor(testBuildInfo.Version) {
		t.Fatalf("skill verification was not saved: %#v", values)
	}
}

func TestSkillUpdateRejectsUnsupportedClient(t *testing.T) {
	userHome := t.TempDir()
	t.Setenv("HOME", userHome)
	t.Setenv("USERPROFILE", userHome)

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := execute(
		[]string{"skill", "update", "--client", "other", "--json"},
		&stdout,
		&stderr,
		testBuildInfo,
	)
	if exitCode == 0 {
		t.Fatal("expected a non-zero exit code")
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr must be empty in JSON mode: %q", stderr.String())
	}

	var envelope struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &envelope); err != nil {
		t.Fatalf("stdout is not one JSON document: %v", err)
	}
	if envelope.Error.Code != "UNSUPPORTED_CLIENT" {
		t.Fatalf("unexpected error: %#v", envelope.Error)
	}
}

func TestSkillUpdateSupportsAllClients(t *testing.T) {
	userHome := t.TempDir()
	t.Setenv("HOME", userHome)
	t.Setenv("USERPROFILE", userHome)
	t.Setenv("UNUI_CONFIG_PATH", filepath.Join(userHome, "config.json"))

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := execute(
		[]string{"skill", "update", "--client", "all", "--json"},
		&stdout,
		&stderr,
		testBuildInfo,
	)
	if exitCode != 0 {
		t.Fatalf("unexpected exit code: %d\n%s", exitCode, stderr.String())
	}

	var envelope struct {
		Data updateSkillData `json:"data"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &envelope); err != nil {
		t.Fatalf("stdout is not one JSON document: %v", err)
	}
	if len(envelope.Data.Targets) != 3 {
		t.Fatalf("unexpected targets: %#v", envelope.Data.Targets)
	}
	for _, target := range envelope.Data.Targets {
		if _, err := os.Stat(filepath.Join(target.Path, "SKILL.md")); err != nil {
			t.Fatalf("%s skill was not created: %v", target.Client, err)
		}
	}
}

func TestSkillShowPrintsBundledSkillText(t *testing.T) {
	configPath := filepath.Join(t.TempDir(), "config.json")
	t.Setenv("UNUI_CONFIG_PATH", configPath)
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := execute(
		[]string{"skill", "show", "-Y", "--no-color"},
		&stdout,
		&stderr,
		testBuildInfo,
	)
	if exitCode != 0 {
		t.Fatalf("unexpected exit code: %d\n%s", exitCode, stderr.String())
	}
	for _, expected := range []string{
		"⚠ Advanced command",
		"➜ Verification",
		"➜ Default setup",
	} {
		if !strings.Contains(stderr.String(), expected) {
			t.Fatalf("stderr is missing %q: %q", expected, stderr.String())
		}
	}
	text, err := bundledskill.Text()
	if err != nil {
		t.Fatalf("read bundled skill text: %v", err)
	}
	if stdout.String() != text {
		t.Fatalf("unexpected skill text:\n%s", stdout.String())
	}
	values, err := (cliconfig.Store{FilePath: configPath}).Load()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	if !values.SkillVerifiedFor(testBuildInfo.Version) {
		t.Fatalf("skill verification was not saved: %#v", values)
	}
}

func TestSkillShowJSONIncludesVersionAndText(t *testing.T) {
	t.Setenv("UNUI_CONFIG_PATH", filepath.Join(t.TempDir(), "config.json"))
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := execute(
		[]string{"skill", "show", "--yes", "--json"},
		&stdout,
		&stderr,
		testBuildInfo,
	)
	if exitCode != 0 {
		t.Fatalf("unexpected exit code: %d\n%s", exitCode, stderr.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr must be empty in JSON mode: %q", stderr.String())
	}

	var envelope struct {
		Data showSkillData `json:"data"`
		OK   bool          `json:"ok"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &envelope); err != nil {
		t.Fatalf("stdout is not one JSON document: %v", err)
	}
	if !envelope.OK ||
		envelope.Data.SkillVersion == "" ||
		envelope.Data.Warning == "" ||
		!strings.Contains(envelope.Data.Text, "name: unui") {
		t.Fatalf("unexpected envelope: %#v", envelope)
	}
}

func TestSkillShowJSONRequiresConfirmation(t *testing.T) {
	configPath := filepath.Join(t.TempDir(), "config.json")
	t.Setenv("UNUI_CONFIG_PATH", configPath)
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := execute(
		[]string{"skill", "show", "--json"},
		&stdout,
		&stderr,
		testBuildInfo,
	)
	if exitCode == 0 {
		t.Fatal("expected confirmation to be required")
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr must be empty in JSON mode: %q", stderr.String())
	}
	var envelope struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &envelope); err != nil {
		t.Fatalf("stdout is not one JSON document: %v", err)
	}
	if envelope.Error.Code != "CONFIRMATION_REQUIRED" {
		t.Fatalf("unexpected error: %#v", envelope.Error)
	}
	values, err := (cliconfig.Store{FilePath: configPath}).Load()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	if values.SkillVerifiedForCLIVersion != "" {
		t.Fatalf("unconfirmed skill show changed config: %#v", values)
	}
}

func TestSkillShowConfirmsManualConfigurationInteractively(t *testing.T) {
	configStore := cliconfig.Store{
		FilePath: filepath.Join(t.TempDir(), "config.json"),
	}
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	application := &app{
		buildInfo:   testBuildInfo,
		configStore: configStore,
		noColor:     true,
		stderr:      &stderr,
		stdout:      &stdout,
	}
	command := application.skillCommand()
	command.SilenceUsage = true
	command.SetArgs([]string{"show"})
	command.SetIn(strings.NewReader("y\n"))
	command.SetOut(&stdout)
	command.SetErr(&stderr)
	if err := command.Execute(); err != nil {
		t.Fatalf("execute skill show: %v", err)
	}
	if !strings.Contains(stderr.String(), "➜ Confirm") ||
		!strings.Contains(stderr.String(), manualSkillConfirmation+" [y/N]") {
		t.Fatalf("stderr is missing the confirmation prompt: %q", stderr.String())
	}
	values, err := configStore.Load()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	if !values.SkillVerifiedFor(testBuildInfo.Version) {
		t.Fatalf("skill verification was not saved: %#v", values)
	}
}

func TestSkillShowCancellationDoesNotVerify(t *testing.T) {
	configStore := cliconfig.Store{
		FilePath: filepath.Join(t.TempDir(), "config.json"),
	}
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	application := &app{
		buildInfo:   testBuildInfo,
		configStore: configStore,
		noColor:     true,
		stderr:      &stderr,
		stdout:      &stdout,
	}
	command := application.skillCommand()
	command.SilenceUsage = true
	command.SetArgs([]string{"show"})
	command.SetIn(strings.NewReader("\n"))
	command.SetOut(&stdout)
	command.SetErr(&stderr)
	err := command.Execute()
	var commandErr *commandError
	if !errors.As(err, &commandErr) ||
		commandErr.Code != "SKILL_SHOW_CANCELED" {
		t.Fatalf("unexpected cancellation error: %v", err)
	}
	if stdout.Len() != 0 {
		t.Fatalf("canceled skill show wrote stdout: %q", stdout.String())
	}
	values, loadErr := configStore.Load()
	if loadErr != nil {
		t.Fatalf("load config: %v", loadErr)
	}
	if values.SkillVerifiedForCLIVersion != "" {
		t.Fatalf("canceled skill show changed config: %#v", values)
	}
}

func TestAskRejectsMissingOrOutdatedSkillVerification(t *testing.T) {
	tests := []struct {
		name            string
		verifiedVersion string
	}{
		{name: "missing"},
		{name: "outdated", verifiedVersion: "0.0.9"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			configStore := cliconfig.Store{
				FilePath: filepath.Join(t.TempDir(), "config.json"),
			}
			t.Setenv("UNUI_CONFIG_PATH", configStore.FilePath)
			if test.verifiedVersion != "" {
				if err := configStore.SetSkillVerifiedForCLIVersion(
					test.verifiedVersion,
				); err != nil {
					t.Fatalf("verify old skill: %v", err)
				}
			}

			var stdout bytes.Buffer
			var stderr bytes.Buffer
			exitCode := execute(
				[]string{"ask", "Design a billing page", "--json"},
				&stdout,
				&stderr,
				testBuildInfo,
			)
			if exitCode == 0 {
				t.Fatal("expected outdated skill verification to fail")
			}
			if stderr.Len() != 0 {
				t.Fatalf("stderr must be empty in JSON mode: %q", stderr.String())
			}
			var envelope struct {
				Error struct {
					Code string `json:"code"`
					Hint string `json:"hint"`
				} `json:"error"`
			}
			if err := json.Unmarshal(stdout.Bytes(), &envelope); err != nil {
				t.Fatalf("stdout is not one JSON document: %v", err)
			}
			if envelope.Error.Code != "SKILL_UPDATE_REQUIRED" ||
				!strings.Contains(envelope.Error.Hint, "unui skill update") {
				t.Fatalf("unexpected error: %#v", envelope.Error)
			}
		})
	}
}
