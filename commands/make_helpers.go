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

// resourceNames turns "posts" or "Post" into the handler package, model type,
// route parameter, and Studly page/resource name used by the make:* scaffolds.
func resourceNames(raw string) (pkg, model, param, studly string, err error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", "", "", "", errors.New("name is required")
	}
	if strings.Contains(raw, "/") {
		return "", "", "", "", fmt.Errorf("name `%s` must be a single resource name", raw)
	}

	studly = str.Studly(raw)
	if !exportedName.MatchString(studly) {
		return "", "", "", "", fmt.Errorf("name `%s` must start with a letter and contain only letters and digits", raw)
	}

	pkg = str.Snake(str.Plural(studly))
	model = str.Singular(studly)
	param = str.Snake(model)

	return pkg, model, param, studly, nil
}
