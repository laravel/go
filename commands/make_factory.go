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

// MakeFactory scaffolds a model factory under database/factories/.
type MakeFactory struct{}

func (*MakeFactory) Name() string        { return "make:factory" }
func (*MakeFactory) Description() string { return "Create a model factory" }

func (*MakeFactory) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "NAME", Description: "The model name, such as Post", Required: true}}
}

func (*MakeFactory) Run(ctx context.Context, c *console.Console) error {
	name, err := typeName(c.Args[0])
	if err != nil {
		return err
	}

	base := config.From(ctx).App.BasePath
	path := filepath.Join(base, "database", "factories", str.Snake(name)+".go")
	source := fmt.Sprintf(`package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var %s = factory.New(func(fake *factory.Faker) models.%s {
	return models.%s{}
})
`, name, name, name)

	if err := createSourceFile(path, source); errors.Is(err, fs.ErrExist) {
		return fmt.Errorf("a factory already exists in `%s`", displayPath(base, path))
	} else if err != nil {
		return err
	}

	c.Success("Factory created at `" + displayPath(base, path) + "`.")

	return nil
}
