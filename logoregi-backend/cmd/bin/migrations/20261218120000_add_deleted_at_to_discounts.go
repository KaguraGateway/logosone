package migrations

import (
	"context"
	"database/sql"

	"github.com/uptrace/bun"
)

func init() {
	Migrations.MustRegister(func(ctx context.Context, db *bun.DB) error {
		err := db.RunInTx(ctx, &sql.TxOptions{}, func(ctx context.Context, tx bun.Tx) error {
			// 割引の論理削除日時。NULLなら有効
			if _, err := tx.NewRaw("ALTER TABLE discounts ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMPTZ").Exec(ctx); err != nil {
				return err
			}
			return nil
		})
		return err
	}, func(ctx context.Context, db *bun.DB) error {
		err := db.RunInTx(ctx, &sql.TxOptions{}, func(ctx context.Context, tx bun.Tx) error {
			if _, err := tx.NewRaw("ALTER TABLE discounts DROP COLUMN IF EXISTS deleted_at").Exec(ctx); err != nil {
				return err
			}
			return nil
		})
		return err
	})
}
