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

// MakeHandler scaffolds a resource handler package under handlers/.
type MakeHandler struct{}

func (*MakeHandler) Name() string        { return "make:handler" }
func (*MakeHandler) Description() string { return "Create an Inertia resource handler package" }

func (*MakeHandler) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "NAME", Description: "The resource name, such as posts or Post", Required: true}}
}

func (*MakeHandler) Run(ctx context.Context, c *console.Console) error {
	pkg, _, _, page, err := resourceNames(c.Args[0])
	if err != nil {
		return err
	}

	base := config.From(ctx).App.BasePath
	path := filepath.Join(base, "handlers", pkg, pkg+".go")
	source := fmt.Sprintf(`package %s

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func Index(r *web.Request) *web.Response {
	return inertia.Render("%[2]s/Index", inertia.Props{})
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("%[2]s/Create", inertia.Props{})
}

func Store(r *web.Request) *web.Response {
	return web.Redirect("/")
}

func Show(r *web.Request) *web.Response {
	return inertia.Render("%[2]s/Show", inertia.Props{})
}

func Edit(r *web.Request) *web.Response {
	return inertia.Render("%[2]s/Edit", inertia.Props{})
}

func Update(r *web.Request) *web.Response {
	return web.Redirect("/")
}

func Destroy(r *web.Request) *web.Response {
	return web.Redirect("/")
}
`, pkg, page)

	if err := createSourceFile(path, source); errors.Is(err, fs.ErrExist) {
		return fmt.Errorf("a handler already exists in `%s`", displayPath(base, path))
	} else if err != nil {
		return err
	}

	c.Success("Handler created at `" + displayPath(base, path) + "`.")
	c.Info("Wire the handler into routes/web.go when you are ready.")
	c.Info("For JSON APIs, prefer: laravel make:api " + c.Args[0])

	return nil
}
