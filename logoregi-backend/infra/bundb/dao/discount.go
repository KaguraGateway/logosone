package dao

import "time"

type Discount struct {
	ID            string `bun:",pk"`
	Name          string `bun:",notnull"`
	DiscountType  int    `bun:",notnull"`
	DiscountPrice uint64
	// 論理削除日時。NULLなら有効。過去の注文から参照されるため物理削除はしない
	DeletedAt *time.Time `bun:",nullzero"`

	OrderDiscounts []*OrderDiscount `bun:"rel:has-many,join:id=discount_id"`
}
