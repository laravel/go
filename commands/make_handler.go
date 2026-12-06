package commands

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/str"
)

// MakeHandler scaffolds a resource handler package under handlers/.
type MakeHandler struct{}

func (*MakeHandler) Name() string        { return "make:handler" }
func (*MakeHandler) Description() string { return "Create a resource handler package" }

func (*MakeHandler) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "NAME", Description: "The handler package name, such as posts", Required: true}}
}

func (*MakeHandler) Run(ctx context.Context, c *console.Console) error {
	raw := strings.TrimSpace(c.Args[0])
	pkg := str.Snake(str.Studly(raw))
	if pkg == "" || strings.Contains(pkg, "/") {
		return fmt.Errorf("handler name `%s` must be a single package name", raw)
	}

	base := config.From(ctx).App.BasePath
	path := filepath.Join(base, "handlers", pkg, pkg+".go")
	page := str.Studly(pkg)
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

	return nil
}
