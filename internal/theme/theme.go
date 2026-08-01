package theme

import (
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/unix/unui/internal/home"
)

const DefaultName = "default"

const maxNameLength = 64

var (
	ErrAlreadyExists    = errors.New("theme already exists")
	ErrDefaultImmutable = errors.New("default theme is immutable")
	ErrInvalidName      = errors.New("invalid theme name")
	ErrNotFound         = errors.New("theme not found")
	ErrNotRegular       = errors.New("theme is not a regular file")
	namePattern         = regexp.MustCompile(`^[a-z]+(?:-[a-z]+)*$`)
)

//go:embed default.css
var embedded embed.FS

type Metadata struct {
	BuiltIn bool   `json:"builtIn"`
	Name    string `json:"name"`
	Path    string `json:"path,omitempty"`
}

type Theme struct {
	Metadata
	CSS string `json:"css"`
}

type Store struct {
	DirectoryPath string
}

func DefaultStore() Store {
	return Store{}
}

func Default() (Theme, error) {
	payload, err := embedded.ReadFile("default.css")
	if err != nil {
		return Theme{}, err
	}
	return Theme{
		Metadata: Metadata{
			BuiltIn: true,
			Name:    DefaultName,
		},
		CSS: string(payload),
	}, nil
}

func ValidateName(name string) error {
	if len(name) == 0 || len(name) > maxNameLength || !namePattern.MatchString(name) {
		return ErrInvalidName
	}
	return nil
}

func (s Store) Directory() (string, error) {
	if strings.TrimSpace(s.DirectoryPath) != "" {
		return filepath.Clean(s.DirectoryPath), nil
	}
	return home.Path("themes")
}

func (s Store) Path(name string) (string, error) {
	if err := ValidateName(name); err != nil {
		return "", err
	}
	directory, err := s.Directory()
	if err != nil {
		return "", err
	}
	return filepath.Join(directory, name+".css"), nil
}

func (s Store) Read(name string) (Theme, error) {
	if err := ValidateName(name); err != nil {
		return Theme{}, err
	}
	if name == DefaultName {
		return Default()
	}
	path, err := s.Path(name)
	if err != nil {
		return Theme{}, err
	}
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return Theme{}, fmt.Errorf("%w: %s", ErrNotFound, name)
	}
	if err != nil {
		return Theme{}, err
	}
	if !info.Mode().IsRegular() {
		return Theme{}, fmt.Errorf("%w: %s", ErrNotRegular, name)
	}
	payload, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return Theme{}, fmt.Errorf("%w: %s", ErrNotFound, name)
	}
	if err != nil {
		return Theme{}, err
	}
	return Theme{
		Metadata: Metadata{
			Name: name,
			Path: path,
		},
		CSS: string(payload),
	}, nil
}

func (s Store) List() ([]Metadata, error) {
	themes := []Metadata{{BuiltIn: true, Name: DefaultName}}
	directory, err := s.Directory()
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(directory)
	if errors.Is(err, os.ErrNotExist) {
		return themes, nil
	}
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		if filepath.Ext(entry.Name()) != ".css" {
			continue
		}
		name := strings.TrimSuffix(entry.Name(), ".css")
		if name == DefaultName || ValidateName(name) != nil {
			continue
		}
		info, infoErr := entry.Info()
		if infoErr != nil {
			if errors.Is(infoErr, fs.ErrNotExist) {
				continue
			}
			return nil, infoErr
		}
		if !info.Mode().IsRegular() {
			continue
		}
		themes = append(themes, Metadata{
			Name: name,
			Path: filepath.Join(directory, entry.Name()),
		})
	}
	sort.Slice(themes, func(left, right int) bool {
		return themes[left].Name < themes[right].Name
	})
	return themes, nil
}

func (s Store) Create(name string) (Theme, error) {
	if err := ValidateName(name); err != nil {
		return Theme{}, err
	}
	if name == DefaultName {
		return Theme{}, ErrDefaultImmutable
	}
	directory, err := s.Directory()
	if err != nil {
		return Theme{}, err
	}
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return Theme{}, err
	}
	path, err := s.Path(name)
	if err != nil {
		return Theme{}, err
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if errors.Is(err, os.ErrExist) {
		return Theme{}, fmt.Errorf("%w: %s", ErrAlreadyExists, name)
	}
	if err != nil {
		return Theme{}, err
	}
	created := false
	defer func() {
		_ = file.Close()
		if !created {
			_ = os.Remove(path)
		}
	}()
	theme, err := Default()
	if err != nil {
		return Theme{}, err
	}
	if _, err := file.WriteString(theme.CSS); err != nil {
		return Theme{}, err
	}
	if err := file.Sync(); err != nil {
		return Theme{}, err
	}
	if err := file.Close(); err != nil {
		return Theme{}, err
	}
	created = true
	return Theme{
		Metadata: Metadata{
			Name: name,
			Path: path,
		},
		CSS: theme.CSS,
	}, nil
}

func (s Store) Remove(name string) error {
	if err := ValidateName(name); err != nil {
		return err
	}
	if name == DefaultName {
		return ErrDefaultImmutable
	}
	path, err := s.Path(name)
	if err != nil {
		return err
	}
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("%w: %s", ErrNotFound, name)
	}
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("%w: %s", ErrNotRegular, name)
	}
	return os.Remove(path)
}
