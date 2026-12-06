package commands

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/console"
)

// MakeAPI scaffolds an API resource stack: requests, response resource, and handlers.
type MakeAPI struct{}

func (*MakeAPI) Name() string        { return "make:api" }
func (*MakeAPI) Description() string { return "Create API handlers, requests, and a JSON resource" }

func (*MakeAPI) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "NAME", Description: "The resource name, such as posts or Post", Required: true}}
}

func (*MakeAPI) Run(ctx context.Context, c *console.Console) error {
	pkg, model, param, _, err := resourceNames(c.Args[0])
	if err != nil {
		return err
	}

	base := config.From(ctx).App.BasePath
	dir := filepath.Join(base, "handlers", pkg)
	if entries, err := os.ReadDir(dir); err == nil && len(entries) > 0 {
		return fmt.Errorf("handler package `%s` already exists; use make:request / make:resource separately, or remove it first", displayPath(base, dir))
	}

	if err := writeAPIRequests(base, pkg, model); err != nil {
		return err
	}
	c.Success("Requests created at `" + displayPath(base, filepath.Join(dir, "requests.go")) + "`.")

	if err := writeAPIResource(base, pkg, model); err != nil {
		return err
	}
	c.Success("Resource created at `" + displayPath(base, filepath.Join(dir, "resource.go")) + "`.")

	path := filepath.Join(dir, pkg+".go")
	source := fmt.Sprintf(`package %s

import (
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	items, err := model.Query[models.%[2]s]().Latest("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(New%[2]sCollection(items))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Store%[2]s]()
	if err != nil {
		return web.Fail(err)
	}

	item := models.%[2]s{}
	_ = form
	if err := model.Create(r, &item); err != nil {
		return web.Fail(err)
	}

	return web.JSON(New%[2]sResource(item)).WithStatus(http.StatusCreated)
}

func Show(r *web.Request) *web.Response {
	item, err := model.FromRoute[models.%[2]s](r, "%[3]s")
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(New%[2]sResource(item))
}

func Update(r *web.Request) *web.Response {
	item, err := model.FromRoute[models.%[2]s](r, "%[3]s")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Update%[2]s]()
	if err != nil {
		return web.Fail(err)
	}
	_ = form

	if err := model.Save(r, &item); err != nil {
		return web.Fail(err)
	}

	return web.JSON(New%[2]sResource(item))
}

func Destroy(r *web.Request) *web.Response {
	item, err := model.FromRoute[models.%[2]s](r, "%[3]s")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &item); err != nil {
		return web.Fail(err)
	}

	return web.JSON(nil).WithStatus(http.StatusNoContent)
}
`, pkg, model, param)

	if err := createSourceFile(path, source); errors.Is(err, fs.ErrExist) {
		return fmt.Errorf("a handler already exists in `%s`", displayPath(base, path))
	} else if err != nil {
		return err
	}

	c.Success("API handlers created at `" + displayPath(base, path) + "`.")
	c.Info("Register routes in routes/api.go:")
	c.Line(fmt.Sprintf(`
	import "app/handlers/%[1]s"

	route.Resource("%[1]s", routing.Resource{
		Index:   %[1]s.Index,
		Store:   %[1]s.Store,
		Show:    %[1]s.Show,
		Update:  %[1]s.Update,
		Destroy: %[1]s.Destroy,
	})
`, pkg))
	c.Info("Create the model with: laravel make:model " + model)

	return nil
}

func writeAPIRequests(base, pkg, model string) error {
	path := filepath.Join(base, "handlers", pkg, "requests.go")
	source := fmt.Sprintf(`package %s

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

// Store%s holds the validated body for creating a %s.
type Store%s struct {
	Title string `+"`json:\"title\"`"+`
	Body  string `+"`json:\"body\"`"+`
}

func (f *Store%s) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.Body, rule.Required),
	)
}

// Update%s holds the validated body for updating a %s.
type Update%s struct {
	Title validation.Sometimes[string]  `+"`json:\"title\"`"+`
	Body  validation.Sometimes[*string] `+"`json:\"body\"`"+`
}

func (f *Update%s) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.Body, rule.Max(10000)),
	)
}
`, pkg, model, model, model, model, model, model, model, model)

	return createSourceFile(path, source)
}

func writeAPIResource(base, pkg, model string) error {
	path := filepath.Join(base, "handlers", pkg, "resource.go")
	source := fmt.Sprintf(`package %s

import (
	"time"

	"app/models"
)

// %sResource is the JSON shape returned by API handlers for a %s.
type %sResource struct {
	ID        int64     `+"`json:\"id\"`"+`
	Title     string    `+"`json:\"title\"`"+`
	Body      *string   `+"`json:\"body\"`"+`
	CreatedAt time.Time `+"`json:\"created_at\"`"+`
	UpdatedAt time.Time `+"`json:\"updated_at\"`"+`
}

func New%sResource(item models.%s) %sResource {
	return %sResource{
		ID:        item.ID,
		CreatedAt: item.CreatedAt,
		UpdatedAt: item.UpdatedAt,
	}
}

func New%sCollection(items []models.%s) []%sResource {
	out := make([]%sResource, len(items))
	for i, item := range items {
		out[i] = New%sResource(item)
	}

	return out
}
`, pkg, model, model, model, model, model, model, model, model, model, model, model, model)

	return createSourceFile(path, source)
}
