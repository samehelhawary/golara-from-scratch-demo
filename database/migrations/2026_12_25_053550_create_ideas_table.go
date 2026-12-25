package migrations

import (
	"context"

	"github.com/samehelhawary/golara-framework/database/migrate"
	"github.com/samehelhawary/golara-framework/database/schema"
)

func init() {
	migrate.Register("2026_12_25_053550_create_ideas_table",
		// Run the migrations.
		func(ctx context.Context, s *schema.Builder) error {
			return s.Create(ctx, "ideas", func(t *schema.Blueprint) {
				t.ID()
				t.ForeignID("user_id").Constrained("users").CascadeOnDelete()
				t.Text("description")
				t.String("state").Default("pending")
				t.Timestamps()
			})
		},
		// Reverse the migrations.
		func(ctx context.Context, s *schema.Builder) error {
			return s.DropIfExists(ctx, "ideas")
		},
	)
}
