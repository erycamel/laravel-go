package migrations

import (
	"context"

	permission "github.com/spatie/laravel-permission-go"
	"go.laravel.com/schema"
)

func CreatePermissionTables(ctx context.Context, tables permission.Tables, columns permission.Columns) error {
	if err := schema.Create(ctx, tables.Permissions, func(table *schema.Blueprint) {
		table.BigIncrements(columns.Key)
		table.String(columns.Name).Length(191)
		table.String(columns.Guard).Length(64)
		table.Unique(columns.Name, columns.Guard)
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, tables.Roles, func(table *schema.Blueprint) {
		table.BigIncrements(columns.Key)
		table.String(columns.Name).Length(191)
		table.String(columns.Guard).Length(64)
		table.String(columns.Team).Length(64).Default("")
		table.Unique(columns.Name, columns.Guard, columns.Team)
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, tables.RolePermissions, func(table *schema.Blueprint) {
		table.ForeignID(columns.RoleID).References(tables.Roles, columns.Key).CascadeOnDelete()
		table.ForeignID(columns.PermissionID).References(tables.Permissions, columns.Key).CascadeOnDelete()
		table.Primary(columns.RoleID, columns.PermissionID)
	}); err != nil {
		return err
	}

	for _, pivot := range []struct {
		table, key, target, index string
	}{
		{tables.ModelRoles, columns.RoleID, tables.Roles, "model_has_roles_model_lookup_idx"},
		{tables.ModelPermissions, columns.PermissionID, tables.Permissions, "model_has_permissions_model_lookup_idx"},
	} {
		if err := schema.Create(ctx, pivot.table, func(table *schema.Blueprint) {
			table.ForeignID(pivot.key).References(pivot.target, columns.Key).CascadeOnDelete()
			table.String("model_type").Length(100)
			table.String(columns.ModelID).Length(191)
			table.String(columns.Guard).Length(64)
			table.String(columns.Team).Length(64).Default("")
			table.Primary(pivot.key, "model_type", columns.ModelID, columns.Guard, columns.Team)
			table.Index("model_type", columns.ModelID, columns.Guard, columns.Team).Name(pivot.index)
		}); err != nil {
			return err
		}
	}

	return nil
}
