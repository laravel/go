package commands

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/str"
)

// MakeModel scaffolds a model under models/.
type MakeModel struct{}

func (*MakeModel) Name() string        { return "make:model" }
func (*MakeModel) Description() string { return "Create a model" }

func (*MakeModel) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "NAME", Description: "The model name, such as Post", Required: true}}
}

func (*MakeModel) Run(ctx context.Context, c *console.Console) error {
	name, err := typeName(c.Args[0])
	if err != nil {
		return err
	}

	base := config.From(ctx).App.BasePath
	path := filepath.Join(base, "models", str.Snake(name)+".go")
	source := fmt.Sprintf(`package models

import "time"

type %s struct {
	ID        int64     `+"`json:\"id\"`"+`
	CreatedAt time.Time `+"`json:\"created_at\"`"+`
	UpdatedAt time.Time `+"`json:\"updated_at\"`"+`
}
`, name)

	if err := createSourceFile(path, source); errors.Is(err, fs.ErrExist) {
		return fmt.Errorf("a model already exists in `%s`", displayPath(base, path))
	} else if err != nil {
		return err
	}

	c.Success("Model created at `" + displayPath(base, path) + "`.")

	return nil
}
