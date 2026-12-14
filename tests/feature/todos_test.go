package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestTodosAreListed(t *testing.T) {
	client := tests.New(t)

	todo := models.Todo{Title: "Buy milk"}
	if err := model.Create(client.Context(), &todo); err != nil {
		t.Fatal(err)
	}

	client.Get("/todos").
		AssertOK().
		AssertInertia("todos/Index").
		AssertProp("todos.0.title", "Buy milk").
		AssertProp("todos.0.done", false)
}

func TestATodoCanBeCreated(t *testing.T) {
	client := tests.New(t)

	client.Post("/todos", url.Values{"title": {"Write the demo"}}).AssertRedirect("/todos")

	client.AssertDatabaseHas("todos", db.Values{"title": "Write the demo", "done": false})
}

func TestCreatingATodoRequiresATitle(t *testing.T) {
	client := tests.New(t)

	client.Post("/todos", url.Values{"title": {""}}).AssertInvalid("title")

	client.AssertDatabaseCount("todos", 0)
}

func TestATodoCanBeUpdated(t *testing.T) {
	client := tests.New(t)

	todo := models.Todo{Title: "Draft"}
	if err := model.Create(client.Context(), &todo); err != nil {
		t.Fatal(err)
	}

	client.PutJSON("/todos/"+strconv.FormatInt(todo.ID, 10), map[string]any{
		"title": "Published",
		"done":  true,
	}).AssertRedirect("/todos")

	client.AssertDatabaseHas("todos", db.Values{"id": todo.ID, "title": "Published", "done": true})
}

func TestATodoCanBeDeleted(t *testing.T) {
	client := tests.New(t)

	todo := models.Todo{Title: "Old"}
	if err := model.Create(client.Context(), &todo); err != nil {
		t.Fatal(err)
	}

	client.Delete("/todos/" + strconv.FormatInt(todo.ID, 10)).AssertRedirect("/todos")

	client.AssertDatabaseMissing("todos", db.Values{"id": todo.ID})
}
