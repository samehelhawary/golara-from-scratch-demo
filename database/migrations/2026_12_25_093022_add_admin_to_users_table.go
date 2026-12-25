package migrations

import (
	"context"

	"github.com/samehelhawary/golara-framework/database/migrate"
	"github.com/samehelhawary/golara-framework/database/schema"
)

func init() {
	migrate.Register("2026_12_25_093022_add_admin_to_users_table",
		// Run the migrations.
		func(ctx context.Context, s *schema.Builder) error {
			return s.Table(ctx, "users", func(t *schema.Blueprint) {
				t.Boolean("admin").Default(false)
			})
		},
		// Reverse the migrations.
		func(ctx context.Context, s *schema.Builder) error {
			return s.Table(ctx, "users", func(t *schema.Blueprint) {
				t.DropColumn("admin")
			})
		},
	)
}
