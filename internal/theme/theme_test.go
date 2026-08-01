package theme

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
)

func TestDefaultReturnsEmbeddedTheme(t *testing.T) {
	theme, err := Default()
	if err != nil {
		t.Fatalf("read default theme: %v", err)
	}
	if theme.Name != DefaultName || !theme.BuiltIn || theme.Path != "" {
		t.Fatalf("unexpected default metadata: %#v", theme.Metadata)
	}
	if theme.CSS == "" || theme.CSS[len(theme.CSS)-1] != '\n' {
		t.Fatalf("unexpected default CSS: %q", theme.CSS)
	}
}

func TestValidateName(t *testing.T) {
	for _, name := range []string{"a", "warm-gray", "abcdefghijklmnopqrstuvwxyz"} {
		if err := ValidateName(name); err != nil {
			t.Fatalf("expected %q to be valid: %v", name, err)
		}
	}
	for _, name := range []string{
		"",
		"Warm-gray",
		"warm_gray",
		"warm--gray",
		"-warm",
		"warm-",
		"warm2",
		"../warm",
		"abcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyzabcdefghijklm",
	} {
		if !errors.Is(ValidateName(name), ErrInvalidName) {
			t.Fatalf("expected %q to be invalid", name)
		}
	}
}

func TestStoreCreatesReadsListsAndRemovesTheme(t *testing.T) {
	store := Store{DirectoryPath: filepath.Join(t.TempDir(), "themes")}
	created, err := store.Create("warm-gray")
	if err != nil {
		t.Fatalf("create theme: %v", err)
	}
	defaultTheme, err := Default()
	if err != nil {
		t.Fatalf("read default theme: %v", err)
	}
	if created.CSS != defaultTheme.CSS {
		t.Fatal("created theme must fork the embedded default CSS")
	}
	info, err := os.Stat(created.Path)
	if err != nil {
		t.Fatalf("stat created theme: %v", err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Fatalf("unexpected theme permissions: %o", info.Mode().Perm())
	}

	payload := "@theme { --color-background: red; }\n"
	if err := os.WriteFile(created.Path, []byte(payload), 0o600); err != nil {
		t.Fatalf("edit theme: %v", err)
	}
	read, err := store.Read("warm-gray")
	if err != nil {
		t.Fatalf("read theme: %v", err)
	}
	if read.CSS != payload {
		t.Fatalf("unexpected theme CSS: %q", read.CSS)
	}

	listed, err := store.List()
	if err != nil {
		t.Fatalf("list themes: %v", err)
	}
	names := make([]string, 0, len(listed))
	for _, listedTheme := range listed {
		names = append(names, listedTheme.Name)
	}
	if !slices.Equal(names, []string{"default", "warm-gray"}) {
		t.Fatalf("unexpected themes: %v", names)
	}

	if err := store.Remove("warm-gray"); err != nil {
		t.Fatalf("remove theme: %v", err)
	}
	if _, err := store.Read("warm-gray"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("removed theme must not be readable: %v", err)
	}
}

func TestStoreRejectsReservedAndDuplicateThemes(t *testing.T) {
	store := Store{DirectoryPath: filepath.Join(t.TempDir(), "themes")}
	if _, err := store.Create(DefaultName); !errors.Is(err, ErrDefaultImmutable) {
		t.Fatalf("expected immutable default error: %v", err)
	}
	if err := store.Remove(DefaultName); !errors.Is(err, ErrDefaultImmutable) {
		t.Fatalf("expected immutable default error: %v", err)
	}
	if _, err := store.Create("warm-gray"); err != nil {
		t.Fatalf("create theme: %v", err)
	}
	if _, err := store.Create("warm-gray"); !errors.Is(err, ErrAlreadyExists) {
		t.Fatalf("expected duplicate theme error: %v", err)
	}
}

func TestStoreIgnoresUnusableDirectoryEntries(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink behavior requires extra privileges on Windows")
	}
	directory := filepath.Join(t.TempDir(), "themes")
	if err := os.MkdirAll(filepath.Join(directory, "nested.css"), 0o700); err != nil {
		t.Fatalf("create directory entry: %v", err)
	}
	if err := os.WriteFile(filepath.Join(directory, "UPPER.css"), []byte("ignored"), 0o600); err != nil {
		t.Fatalf("create invalid theme: %v", err)
	}
	target := filepath.Join(t.TempDir(), "target.css")
	if err := os.WriteFile(target, []byte("secret"), 0o600); err != nil {
		t.Fatalf("create symlink target: %v", err)
	}
	if err := os.Symlink(target, filepath.Join(directory, "linked.css")); err != nil {
		t.Fatalf("create symlink: %v", err)
	}

	store := Store{DirectoryPath: directory}
	listed, err := store.List()
	if err != nil {
		t.Fatalf("list themes: %v", err)
	}
	if len(listed) != 1 || listed[0].Name != DefaultName {
		t.Fatalf("unexpected themes: %#v", listed)
	}
	if _, err := store.Read("linked"); !errors.Is(err, ErrNotRegular) {
		t.Fatalf("symlink must not be readable as a theme: %v", err)
	}
}
