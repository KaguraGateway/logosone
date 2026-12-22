package application

import (
	"context"

	"github.com/KaguraGateway/logosone/logoregi-backend/domain/repository"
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

	return uc.discountRepo.Delete(ctx, id)
}
