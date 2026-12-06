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

// MakeResource scaffolds a JSON response DTO for a resource handler.
type MakeResource struct{}

func (*MakeResource) Name() string        { return "make:resource" }
func (*MakeResource) Description() string { return "Create an API response resource for a handler" }

func (*MakeResource) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "NAME", Description: "The resource name, such as posts or Post", Required: true}}
}

func (*MakeResource) Run(ctx context.Context, c *console.Console) error {
	pkg, model, _, _, err := resourceNames(c.Args[0])
	if err != nil {
		return err
	}

	base := config.From(ctx).App.BasePath
	path := filepath.Join(base, "handlers", pkg, "resource.go")
	if err := writeAPIResource(base, pkg, model); errors.Is(err, fs.ErrExist) {
		return fmt.Errorf("a resource already exists in `%s`", displayPath(base, path))
	} else if err != nil {
		return err
	}

	c.Success("Resource created at `" + displayPath(base, path) + "`.")
	c.Info("Map model fields in New" + model + "Resource, then return web.JSON(...) from handlers.")
	c.Info("Ensure models/" + str.Snake(model) + ".go exists (laravel make:model " + model + ").")

	return nil
}
