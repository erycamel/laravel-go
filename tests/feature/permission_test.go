package feature_test

import (
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"

	"github.com/spatie/laravel-permission-go"
)

func TestPermissions(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{
		Drivers:  []db.Driver{sqlite.Driver},
		Packages: []laravel.Package{permission.New()},
	}, laraveltest.Env(map[string]string{"DATABASE_URL": "sqlite::memory:"}), laraveltest.RefreshDatabase)

	if _, err := permission.From(client.Context()).CreatePermission(client.Context(), "edit articles", "web"); err != nil {
		t.Fatal(err)
	}
}
