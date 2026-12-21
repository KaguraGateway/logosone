package migrations

import (
	"context"
	"database/sql"

	"github.com/uptrace/bun"
)

func init() {
	Migrations.MustRegister(func(ctx context.Context, db *bun.DB) error {
		err := db.RunInTx(ctx, &sql.TxOptions{}, func(ctx context.Context, tx bun.Tx) error {
			if _, err := tx.NewRaw("ALTER TABLE products ADD COLUMN IF NOT EXISTS cup_stock_id VARCHAR").Exec(ctx); err != nil {
				return err
			}
			return nil
		})
		return err
	}, func(ctx context.Context, db *bun.DB) error {
		err := db.RunInTx(ctx, &sql.TxOptions{}, func(ctx context.Context, tx bun.Tx) error {
			if _, err := tx.NewRaw("ALTER TABLE products DROP COLUMN IF EXISTS cup_stock_id").Exec(ctx); err != nil {
				return err
			}
			return nil
		})
		return err
	})
}
