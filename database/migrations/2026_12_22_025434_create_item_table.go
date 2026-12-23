package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createItemTable(ctx context.Context) error {
	return schema.Create(ctx, "items", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
        table.Integer("quantity").Default(1)
        table.Boolean("is_checked").Default(false)
		table.Timestamps()
	})
}
