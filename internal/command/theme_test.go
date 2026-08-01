package command

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	cliconfig "github.com/unix/unui/internal/config"
	"github.com/unix/unui/internal/output"
	"github.com/unix/unui/internal/theme"
)

func TestThemeShowPrintsEmbeddedDefaultCSS(t *testing.T) {
	prepareThemeTestHome(t)
	stdout, stderr, exitCode := runThemeTestCommand(t, "theme", "show", "--no-color")
	if exitCode != 0 {
		t.Fatalf("unexpected exit code %d:\n%s", exitCode, stderr)
	}
	defaultTheme, err := theme.Default()
	if err != nil {
		t.Fatalf("read default theme: %v", err)
	}
	if stdout != defaultTheme.CSS {
		t.Fatal("theme show did not print the exact embedded default CSS")
	}
	if stderr != "" {
		t.Fatalf("stderr must be empty: %q", stderr)
	}
}

func TestThemeLifecycle(t *testing.T) {
	directory := prepareThemeTestHome(t)
	stdout, stderr, exitCode := runThemeTestCommand(
		t,
		"theme",
		"new",
		"--name",
		"warm-gray",
		"--no-color",
	)
	if exitCode != 0 {
		t.Fatalf("create theme failed with %d:\n%s", exitCode, stderr)
	}
	if !strings.Contains(stdout, "Theme created") || stderr != "" {
		t.Fatalf("unexpected create output: stdout=%q stderr=%q", stdout, stderr)
	}
	path := filepath.Join(directory, "themes", "warm-gray.css")
	payload := "@theme { --color-background: oklch(0.9 0 0); }\n"
	if err := os.WriteFile(path, []byte(payload), 0o600); err != nil {
		t.Fatalf("edit theme: %v", err)
	}

	stdout, stderr, exitCode = runThemeTestCommand(
		t,
		"theme",
		"activate",
		"--name",
		"warm-gray",
		"--no-color",
	)
	if exitCode != 0 || !strings.Contains(stdout, "Theme activated") || stderr != "" {
		t.Fatalf("unexpected activate result: code=%d stdout=%q stderr=%q", exitCode, stdout, stderr)
	}
	stdout, stderr, exitCode = runThemeTestCommand(t, "theme", "show", "--no-color")
	if exitCode != 0 || stdout != payload || stderr != "" {
		t.Fatalf("unexpected show result: code=%d stdout=%q stderr=%q", exitCode, stdout, stderr)
	}
	stdout, stderr, exitCode = runThemeTestCommand(t, "theme", "--no-color")
	if exitCode != 0 || stderr != "" {
		t.Fatalf("unexpected list alias result: code=%d stderr=%q", exitCode, stderr)
	}
	if firstLine, _, _ := strings.Cut(stdout, "\n"); !strings.Contains(firstLine, "warm-gray") {
		t.Fatalf("active theme must be first:\n%s", stdout)
	}

	_, stderr, exitCode = runThemeTestCommand(
		t,
		"theme",
		"remove",
		"--name",
		"warm-gray",
		"--no-color",
	)
	if exitCode == 0 || !strings.Contains(stderr, "Active theme cannot be removed") {
		t.Fatalf("unexpected active removal result: code=%d stderr=%q", exitCode, stderr)
	}
	_, stderr, exitCode = runThemeTestCommand(
		t,
		"theme",
		"activate",
		"--name",
		"default",
		"--no-color",
	)
	if exitCode != 0 {
		t.Fatalf("activate default: code=%d stderr=%q", exitCode, stderr)
	}
	stdout, stderr, exitCode = runThemeTestCommand(
		t,
		"theme",
		"remove",
		"--name",
		"warm-gray",
		"--no-color",
	)
	if exitCode != 0 || !strings.Contains(stdout, "Theme removed") || stderr != "" {
		t.Fatalf("unexpected removal result: code=%d stdout=%q stderr=%q", exitCode, stdout, stderr)
	}
}

func TestMissingActiveThemeFallsBackWithoutChangingConfiguration(t *testing.T) {
	directory := prepareThemeTestHome(t)
	_, stderr, exitCode := runThemeTestCommand(
		t,
		"theme",
		"new",
		"--name",
		"warm-gray",
		"--no-color",
	)
	if exitCode != 0 {
		t.Fatalf("create theme: code=%d stderr=%q", exitCode, stderr)
	}
	_, stderr, exitCode = runThemeTestCommand(
		t,
		"theme",
		"activate",
		"--name",
		"warm-gray",
		"--no-color",
	)
	if exitCode != 0 {
		t.Fatalf("activate theme: code=%d stderr=%q", exitCode, stderr)
	}
	if err := os.Remove(filepath.Join(directory, "themes", "warm-gray.css")); err != nil {
		t.Fatalf("delete active theme: %v", err)
	}

	stdout, stderr, exitCode := runThemeTestCommand(t, "theme", "show", "--no-color")
	if exitCode != 0 {
		t.Fatalf("missing theme blocked show with %d:\n%s", exitCode, stderr)
	}
	defaultTheme, err := theme.Default()
	if err != nil {
		t.Fatalf("read default theme: %v", err)
	}
	if stdout != defaultTheme.CSS {
		t.Fatal("missing active theme did not fall back to the default CSS")
	}
	if !strings.Contains(stderr, "warm-gray") || !strings.Contains(stderr, "[missing]") {
		t.Fatalf("missing theme warning was not written to stderr: %q", stderr)
	}
	values, err := (cliconfig.Store{
		FilePath: filepath.Join(directory, "config.json"),
	}).Load()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	if values.EffectiveTheme() != "warm-gray" {
		t.Fatalf("fallback changed the configured theme: %#v", values)
	}

	stdout, stderr, exitCode = runThemeTestCommand(t, "theme", "show", "--json")
	if exitCode != 0 || stderr != "" {
		t.Fatalf("unexpected JSON show result: code=%d stderr=%q", exitCode, stderr)
	}
	var envelope struct {
		OK   bool          `json:"ok"`
		Data showThemeData `json:"data"`
	}
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("decode show JSON: %v", err)
	}
	if !envelope.OK ||
		envelope.Data.ConfiguredName != "warm-gray" ||
		envelope.Data.Name != theme.DefaultName ||
		!envelope.Data.Missing ||
		!envelope.Data.Fallback ||
		envelope.Data.CSS != defaultTheme.CSS ||
		envelope.Data.Warning == "" {
		t.Fatalf("unexpected fallback JSON: %#v", envelope)
	}

	stdout, stderr, exitCode = runThemeTestCommand(t, "theme", "list", "--no-color")
	if exitCode != 0 {
		t.Fatalf("list missing theme: code=%d stderr=%q", exitCode, stderr)
	}
	lines := strings.Split(strings.TrimSpace(stdout), "\n")
	if len(lines) < 2 ||
		!strings.Contains(lines[0], "warm-gray") ||
		!strings.Contains(lines[0], "[missing]") ||
		!strings.Contains(lines[1], "default") ||
		!strings.Contains(lines[1], "[fallback]") {
		t.Fatalf("unexpected missing theme list:\n%s", stdout)
	}
	if !strings.Contains(stderr, "[missing]") {
		t.Fatalf("missing list warning was not written to stderr: %q", stderr)
	}
}

func TestThemeCommandsRejectInvalidMutations(t *testing.T) {
	prepareThemeTestHome(t)
	for _, test := range []struct {
		args     []string
		expected string
	}{
		{args: []string{"theme", "new", "--name", "Warm-gray"}, expected: "Invalid theme name"},
		{args: []string{"theme", "new", "--json"}, expected: "Theme name required"},
		{args: []string{"theme", "remove", "--name", "default"}, expected: "Default theme cannot be changed"},
		{args: []string{"theme", "activate", "--name", "missing"}, expected: "Theme not found"},
	} {
		stdout, stderr, exitCode := runThemeTestCommand(t, append(test.args, "--no-color")...)
		if exitCode == 0 {
			t.Fatalf("expected failure for %v", test.args)
		}
		combined := stdout + stderr
		if !strings.Contains(combined, test.expected) {
			t.Fatalf("%v did not contain %q: stdout=%q stderr=%q", test.args, test.expected, stdout, stderr)
		}
	}
}

func TestThemeNewPromptsForName(t *testing.T) {
	directory := t.TempDir()
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	application := &app{
		buildInfo:   testBuildInfo,
		configStore: cliconfig.Store{FilePath: filepath.Join(directory, "config.json")},
		noColor:     true,
		registry:    cliconfig.DefaultRegistry,
		stderr:      &stderr,
		stdout:      &stdout,
		themeStore:  theme.Store{DirectoryPath: filepath.Join(directory, "themes")},
	}
	root := application.rootCommand()
	root.SetArgs([]string{"theme", "new"})
	root.SetIn(strings.NewReader("warm-gray\n"))
	if err := root.Execute(); err != nil {
		t.Fatalf("create prompted theme: %v", err)
	}
	if !strings.Contains(stderr.String(), "Theme name: ") {
		t.Fatalf("missing name prompt: %q", stderr.String())
	}
	if _, err := os.Stat(filepath.Join(directory, "themes", "warm-gray.css")); err != nil {
		t.Fatalf("prompted theme was not created: %v", err)
	}
}

func TestThemeJSONWritesOneDocumentAndNoStderr(t *testing.T) {
	prepareThemeTestHome(t)
	stdout, stderr, exitCode := runThemeTestCommand(t, "theme", "list", "--json")
	if exitCode != 0 || stderr != "" {
		t.Fatalf("unexpected JSON result: code=%d stderr=%q", exitCode, stderr)
	}
	var envelope output.Envelope
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("decode JSON envelope: %v", err)
	}
	if !envelope.OK || envelope.SchemaVersion != output.SchemaVersion {
		t.Fatalf("unexpected JSON envelope: %#v", envelope)
	}
}

func TestThemeWhyExplainsProjectThemePrecedence(t *testing.T) {
	prepareThemeTestHome(t)
	stdout, stderr, exitCode := runThemeTestCommand(t, "theme", "why", "--no-color")
	if exitCode != 0 || stderr != "" {
		t.Fatalf("unexpected why result: code=%d stderr=%q", exitCode, stderr)
	}
	for _, expected := range []string{"local fallback", "does not override", "Tailwind CSS project theme", "previews"} {
		if !strings.Contains(stdout, expected) {
			t.Fatalf("theme why is missing %q: %s", expected, stdout)
		}
	}
}

func prepareThemeTestHome(t *testing.T) string {
	t.Helper()
	directory := t.TempDir()
	t.Setenv("UNUI_HOME", directory)
	t.Setenv("UNUI_CONFIG_PATH", "")
	return directory
}

func runThemeTestCommand(t *testing.T, args ...string) (string, string, int) {
	t.Helper()
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := execute(args, &stdout, &stderr, testBuildInfo)
	return stdout.String(), stderr.String(), exitCode
}
