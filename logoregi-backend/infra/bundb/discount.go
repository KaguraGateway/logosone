package bundb

import (
	"context"
	"database/sql"

	"github.com/KaguraGateway/logosone/logoregi-backend/domain/model"
	"github.com/KaguraGateway/logosone/logoregi-backend/domain/repository"
	"github.com/KaguraGateway/logosone/logoregi-backend/infra/bundb/dao"
	"github.com/samber/do"
	"github.com/samber/lo"
	"github.com/uptrace/bun"
)

type discountDb struct {
	db *bun.DB
}

func NewDiscountDb(i *do.Injector) (repository.DiscountRepository, error) {
	return &discountDb{db: do.MustInvoke[*bun.DB](i)}, nil
}

func toDiscount(daoDiscount dao.Discount) *model.Discount {
	return model.ReconstructDiscount(daoDiscount.ID, daoDiscount.Name, model.DiscountType(daoDiscount.DiscountType), daoDiscount.DiscountPrice)
}

func (i *discountDb) FindAll(ctx context.Context) ([]*model.Discount, error) {
	daoDiscounts := make([]dao.Discount, 0)
	if err := i.db.NewSelect().Model(&daoDiscounts).Where("deleted_at IS NULL").Scan(ctx); err != nil {
		return nil, err
	}
	discounts := lo.Map(daoDiscounts, func(daoDiscount dao.Discount, _ int) *model.Discount {
		return toDiscount(daoDiscount)
	})
	return discounts, nil
}

func (i *discountDb) FindById(ctx context.Context, id string) (*model.Discount, error) {
	daoDiscount := new(dao.Discount)
	// 削除済みの割引は新規注文で使えないようにする
	if err := i.db.NewSelect().Model(daoDiscount).Where("id = ?", id).Where("deleted_at IS NULL").Scan(ctx); err != nil {
		return nil, err
	}
	return toDiscount(*daoDiscount), nil
}

func (i *discountDb) Save(ctx context.Context, discount *model.Discount) error {
	daoDiscount := &dao.Discount{
		ID:            discount.GetId(),
		Name:          discount.GetName(),
		DiscountType:  int(discount.GetDiscountType()),
		DiscountPrice: discount.GetDiscountPrice(),
	}
	if _, err := i.db.NewInsert().Model(daoDiscount).On("CONFLICT (id) DO UPDATE").Set("name = EXCLUDED.name").Set("discount_type = EXCLUDED.discount_type").Set("discount_price = EXCLUDED.discount_price").Exec(ctx); err != nil {
		return err
	}
	return nil
}

// Delete order_discounts から参照されている（過去の注文の金額計算に必要な）ため、論理削除にする
func (i *discountDb) Delete(ctx context.Context, id string) error {
	res, err := i.db.NewUpdate().
		Model((*dao.Discount)(nil)).
		Set("deleted_at = current_timestamp").
		Where("id = ?", id).
		Where("deleted_at IS NULL").
		Exec(ctx)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return sql.ErrNoRows
	}
	return nil
}
