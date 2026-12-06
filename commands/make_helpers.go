package commands

import (
	"errors"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"go.laravel.com/str"
)

var exportedName = regexp.MustCompile(`^[A-Z][A-Za-z0-9]*$`)

func createSourceFile(path string, source string) error {
	formatted, err := format.Source([]byte(source))
	if err != nil {
		return fmt.Errorf("formatting %s: %w", path, err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	_, err = file.Write(formatted)

	return errors.Join(err, file.Close())
}

func typeName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", errors.New("name is required")
	}
	typeName := str.Studly(name)
	if !exportedName.MatchString(typeName) {
		return "", fmt.Errorf("name `%s` must start with a letter and contain only letters and digits", name)
	}

	return typeName, nil
}

func displayPath(base, path string) string {
	rel, err := filepath.Rel(base, path)
	if err != nil {
		return filepath.ToSlash(path)
	}

	return filepath.ToSlash(rel)
}

func unexported(name string) string {
	if name == "" {
		return name
	}

	return strings.ToLower(name[:1]) + name[1:]
}
