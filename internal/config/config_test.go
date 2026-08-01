package config

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestStoreUsesDefaultRegistryWhenConfigIsMissing(t *testing.T) {
	configStore := Store{FilePath: filepath.Join(t.TempDir(), "config.json")}

	values, err := configStore.Load()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	if values.EffectiveRegistry() != DefaultRegistry {
		t.Fatalf("unexpected registry: %q", values.EffectiveRegistry())
	}
}

func TestStoreSetsAndResetsRegistry(t *testing.T) {
	path := filepath.Join(t.TempDir(), "unui", "config.json")
	configStore := Store{FilePath: path}

	registry, err := configStore.SetRegistry("HTTP://127.0.0.1:3001/")
	if err != nil {
		t.Fatalf("set registry: %v", err)
	}
	if registry != "http://127.0.0.1:3001" {
		t.Fatalf("unexpected normalized registry: %q", registry)
	}
	values, err := configStore.Load()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	if values.EffectiveRegistry() != registry {
		t.Fatalf("unexpected saved registry: %q", values.EffectiveRegistry())
	}

	if err := configStore.ResetRegistry(); err != nil {
		t.Fatalf("reset registry: %v", err)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("config file must be removed, got: %v", err)
	}
	values, err = configStore.Load()
	if err != nil {
		t.Fatalf("load reset config: %v", err)
	}
	if values.EffectiveRegistry() != DefaultRegistry {
		t.Fatalf("unexpected reset registry: %q", values.EffectiveRegistry())
	}
}

func TestStorePreservesExistingConfigPermissions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows does not expose POSIX file permissions")
	}
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte("{}\n"), 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}
	if err := os.Chmod(path, 0o644); err != nil {
		t.Fatalf("set config permissions: %v", err)
	}
	if _, err := (Store{FilePath: path}).SetRegistry(DefaultRegistry); err != nil {
		t.Fatalf("set registry: %v", err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat config: %v", err)
	}
	if info.Mode().Perm() != 0o644 {
		t.Fatalf("unexpected changed permissions: %o", info.Mode().Perm())
	}
}

func TestStorePreservesSkillVerificationWhenRegistryChanges(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	configStore := Store{FilePath: path}
	if err := configStore.SetSkillVerifiedForCLIVersion("0.2.0"); err != nil {
		t.Fatalf("verify skill: %v", err)
	}
	if _, err := configStore.SetRegistry("http://127.0.0.1:3001"); err != nil {
		t.Fatalf("set registry: %v", err)
	}
	if err := configStore.ResetRegistry(); err != nil {
		t.Fatalf("reset registry: %v", err)
	}

	values, err := configStore.Load()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	if values.Registry != "" ||
		values.SkillVerifiedForCLIVersion != "0.2.0" ||
		!values.SkillVerifiedFor("0.2.0") {
		t.Fatalf("unexpected saved values: %#v", values)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("config with skill verification must be preserved: %v", err)
	}
}

func TestStoreSetsThemeAndUsesDefaultWhenUnset(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	configStore := Store{FilePath: path}

	values, err := configStore.Load()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	if values.EffectiveTheme() != "default" {
		t.Fatalf("unexpected default theme: %q", values.EffectiveTheme())
	}
	if err := configStore.SetTheme("warm-gray"); err != nil {
		t.Fatalf("set theme: %v", err)
	}
	values, err = configStore.Load()
	if err != nil {
		t.Fatalf("load theme config: %v", err)
	}
	if values.Theme != "warm-gray" || values.EffectiveTheme() != "warm-gray" {
		t.Fatalf("unexpected theme config: %#v", values)
	}
	if err := configStore.SetTheme("default"); err != nil {
		t.Fatalf("activate default theme: %v", err)
	}
	values, err = configStore.Load()
	if err != nil {
		t.Fatalf("load default theme config: %v", err)
	}
	if values.Theme != "" || values.EffectiveTheme() != "default" {
		t.Fatalf("unexpected reset theme config: %#v", values)
	}
}

func TestResetRegistryPreservesConfiguredTheme(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	configStore := Store{FilePath: path}
	if err := configStore.SetTheme("warm-gray"); err != nil {
		t.Fatalf("set theme: %v", err)
	}
	if _, err := configStore.SetRegistry("http://127.0.0.1:3001"); err != nil {
		t.Fatalf("set registry: %v", err)
	}
	if err := configStore.ResetRegistry(); err != nil {
		t.Fatalf("reset registry: %v", err)
	}

	values, err := configStore.Load()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	if values.Registry != "" || values.Theme != "warm-gray" {
		t.Fatalf("unexpected config: %#v", values)
	}
}

func TestMissingSkillVerificationIsExpired(t *testing.T) {
	values := Values{}
	if values.SkillVerifiedFor("0.1.0") {
		t.Fatal("missing skill verification must not match the CLI version")
	}
}

func TestDevelopmentCLIVersionDoesNotRequireSkillVerification(t *testing.T) {
	values := Values{}
	if !values.SkillVerifiedFor(developmentVersion) {
		t.Fatal("development CLI version must not require skill verification")
	}
}

func TestStoreSkipsDevelopmentSkillVerification(t *testing.T) {
	t.Run("missing config", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "config.json")
		configStore := Store{FilePath: path}
		if err := configStore.SetSkillVerifiedForCLIVersion(
			developmentVersion,
		); err != nil {
			t.Fatalf("skip development verification: %v", err)
		}
		if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("development verification must not create config: %v", err)
		}
	})

	t.Run("existing verification", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "config.json")
		configStore := Store{FilePath: path}
		if err := configStore.SetSkillVerifiedForCLIVersion("0.2.0"); err != nil {
			t.Fatalf("verify released version: %v", err)
		}
		if err := configStore.SetSkillVerifiedForCLIVersion(
			developmentVersion,
		); err != nil {
			t.Fatalf("skip development verification: %v", err)
		}
		values, err := configStore.Load()
		if err != nil {
			t.Fatalf("load config: %v", err)
		}
		if values.SkillVerifiedForCLIVersion != "0.2.0" {
			t.Fatalf("development version replaced verification: %#v", values)
		}
	})
}

func TestStoreUsesUnuiHome(t *testing.T) {
	directory := t.TempDir()
	t.Setenv(configPathEnvironment, "")
	t.Setenv("UNUI_HOME", directory)

	actual, err := DefaultStore().Path()
	if err != nil {
		t.Fatalf("resolve config path: %v", err)
	}
	expected := filepath.Join(directory, "config.json")
	if actual != expected {
		t.Fatalf("unexpected config path: %q", actual)
	}
}

func TestStoreConfigPathEnvironmentOverridesUnuiHome(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "override.json")
	t.Setenv(configPathEnvironment, path)
	t.Setenv("UNUI_HOME", filepath.Join(directory, ".unui"))

	actual, err := DefaultStore().Path()
	if err != nil {
		t.Fatalf("resolve config path: %v", err)
	}
	if actual != path {
		t.Fatalf("unexpected config path: %q", actual)
	}
}

func TestNormalizeRegistryRejectsUnsupportedURLs(t *testing.T) {
	for _, value := range []string{
		"",
		"api.unui.cc",
		"ftp://api.unui.cc",
		"https://user:pass@api.unui.cc",
		"https://api.unui.cc?environment=local",
		"https://api.unui.cc#local",
	} {
		if _, err := NormalizeRegistry(value); !errors.Is(
			err,
			ErrInvalidRegistry,
		) {
			t.Fatalf("expected %q to be rejected, got: %v", value, err)
		}
	}
}
