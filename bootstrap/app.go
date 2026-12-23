package bootstrap

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/mysql"
	"go.laravel.com/db/postgres"
	"go.laravel.com/inertia"
	dbschema "go.laravel.com/schema"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"

	// "github.com/spatie/laravel-suspicious-login-go"
	"github.com/spatie/laravel-permission-go"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})
		},
		Views: resources.Views,

		Drivers:    []db.Driver{mysql.Driver, postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),

		Packages: []laravel.Package{
			// https://spatie.be/docs/laravel-permission-go
			permission.New(func(cfg *permission.Config) {
				cfg.Migrate = func(ctx context.Context) error {
					return createPermissionTables(ctx, *cfg)
				}
			}),

			// suspiciouslogin.New(func(cfg *suspiciouslogin.Config) {
			//     cfg.Email = func(ctx context.Context, user suspiciouslogin.User) (string, error) {
			//         if user.Type != model.MorphName[models.User]() || user.ID == "" {
			//             return "", nil
			//         }
			//         account, err := model.Find[models.User](ctx, user.ID)
			//         if db.IsNotFound(err) {
			//             return "", nil
			//         }
			//         return account.Email, err
			//     }
			// }),
		},
	}
}

func share(r *web.Request) (inertia.Props, error) {
	return inertia.Props{
		"name":   config.From(r).App.Name,
		"status": r.Session().Get("status"),
	}, nil
}

// createPermissionTables mirrors laravel-permission-go's default schema with a
// shorter composite index name so MySQL/MariaDB's 64-char limit is respected.
func createPermissionTables(ctx context.Context, c permission.Config) error {
	t, n := c.Tables, c.Columns
	if err := dbschema.Create(ctx, t.Permissions, func(b *dbschema.Blueprint) {
		b.BigIncrements(n.Key)
		b.String(n.Name).Length(191)
		b.String(n.Guard).Length(64)
		b.Unique(n.Name, n.Guard)
	}); err != nil {
		return err
	}
	if err := dbschema.Create(ctx, t.Roles, func(b *dbschema.Blueprint) {
		b.BigIncrements(n.Key)
		b.String(n.Name).Length(191)
		b.String(n.Guard).Length(64)
		b.String(n.Team).Length(64).Default("")
		b.Unique(n.Name, n.Guard, n.Team)
	}); err != nil {
		return err
	}
	if err := dbschema.Create(ctx, t.RolePermissions, func(b *dbschema.Blueprint) {
		b.ForeignID(n.RoleID).References(t.Roles, n.Key).CascadeOnDelete()
		b.ForeignID(n.PermissionID).References(t.Permissions, n.Key).CascadeOnDelete()
		b.Primary(n.RoleID, n.PermissionID)
	}); err != nil {
		return err
	}
	for _, pivot := range []struct{ table, key, target string }{
		{t.ModelRoles, n.RoleID, t.Roles},
		{t.ModelPermissions, n.PermissionID, t.Permissions},
	} {
		if err := dbschema.Create(ctx, pivot.table, func(b *dbschema.Blueprint) {
			b.ForeignID(pivot.key).References(pivot.target, n.Key).CascadeOnDelete()
			b.String("model_type").Length(100)
			b.String(n.ModelID).Length(191)
			b.String(n.Guard).Length(64)
			b.String(n.Team).Length(64).Default("")
			b.Primary(pivot.key, "model_type", n.ModelID, n.Guard, n.Team)
			b.Index("model_type", n.ModelID, n.Guard, n.Team).Name(pivot.table + "_model_index")
		}); err != nil {
			return err
		}
	}
	return nil
}
