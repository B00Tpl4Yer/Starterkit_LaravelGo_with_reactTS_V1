package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createLoginAttemptsTable(ctx context.Context) error {
	return schema.Create(ctx, "login_attempts", func(table *schema.Blueprint) {
		table.Engine("InnoDB")
		table.Charset("utf8mb4")
		table.Collation("utf8mb4_unicode_ci")

		table.Char("attempt_key").Length(64).Primary()
		table.Integer("attempts").Unsigned().Default(0)
		table.Timestamp("locked_until").Nullable().Index()
		table.Timestamp("last_attempt_at").Index()
	})
}
