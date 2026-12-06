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
)

// MakeRequest scaffolds Store/Update request structs with validation rules.
type MakeRequest struct{}

func (*MakeRequest) Name() string        { return "make:request" }
func (*MakeRequest) Description() string { return "Create request validation structs for a resource" }

func (*MakeRequest) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "NAME", Description: "The resource name, such as posts or Post", Required: true}}
}

func (*MakeRequest) Run(ctx context.Context, c *console.Console) error {
	pkg, model, _, _, err := resourceNames(c.Args[0])
	if err != nil {
		return err
	}

	base := config.From(ctx).App.BasePath
	path := filepath.Join(base, "handlers", pkg, "requests.go")
	if err := writeAPIRequests(base, pkg, model); errors.Is(err, fs.ErrExist) {
		return fmt.Errorf("requests already exist in `%s`", displayPath(base, path))
	} else if err != nil {
		return err
	}

	c.Success("Requests created at `" + displayPath(base, path) + "`.")
	c.Info("Use r.Validate[Store" + model + "]() or r.Validate[Update" + model + "]() in your handlers.")

	return nil
}
