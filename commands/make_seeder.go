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

// MakeSeeder scaffolds a seeder under database/seeders/.
type MakeSeeder struct{}

func (*MakeSeeder) Name() string        { return "make:seeder" }
func (*MakeSeeder) Description() string { return "Create a database seeder" }

func (*MakeSeeder) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "NAME", Description: "The seeder name, such as posts", Required: true}}
}

func (*MakeSeeder) Run(ctx context.Context, c *console.Console) error {
	name, err := typeName(c.Args[0])
	if err != nil {
		return err
	}
	fn := unexported(name)

	base := config.From(ctx).App.BasePath
	path := filepath.Join(base, "database", "seeders", str.Snake(name)+".go")
	source := fmt.Sprintf(`package seeders

import "context"

func %s(ctx context.Context) error {
	return nil
}
`, fn)

	if err := createSourceFile(path, source); errors.Is(err, fs.ErrExist) {
		return fmt.Errorf("a seeder already exists in `%s`", displayPath(base, path))
	} else if err != nil {
		return err
	}

	c.Success("Seeder created at `" + displayPath(base, path) + "`.")
	c.Info(fmt.Sprintf("Register it in database/seeders/seeders.go: {Name: %q, Run: %s}", str.Snake(name), fn))

	return nil
}
