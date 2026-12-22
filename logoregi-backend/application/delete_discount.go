package application

import (
	"context"
	"database/sql"

	"github.com/KaguraGateway/logosone/logoregi-backend/domain/repository"
	"github.com/cockroachdb/errors"
	"github.com/samber/do"
)

type DeleteDiscount interface {
	Execute(ctx context.Context, id string) error
}

type deleteDiscountUseCase struct {
	discountRepo repository.DiscountRepository
}

func NewDeleteDiscountUseCase(i *do.Injector) (DeleteDiscount, error) {
	return &deleteDiscountUseCase{
		discountRepo: do.MustInvoke[repository.DiscountRepository](i),
	}, nil
}

func (uc *deleteDiscountUseCase) Execute(ctx context.Context, id string) error {
	if len(id) == 0 {
		return ErrDiscountIdRequired
	}

	ctx, cancel := context.WithTimeout(ctx, CtxTimeoutDur)
	defer cancel()

	if err := uc.discountRepo.Delete(ctx, id); err != nil {
		// 存在しないIDか、別の画面などで先に削除されていた場合
		if errors.Is(err, sql.ErrNoRows) {
			return ErrDiscountNotFound
		}
		return err
	}
	return nil
}
