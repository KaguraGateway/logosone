package repository

import (
	"context"

	"github.com/KaguraGateway/logosone/logoregi-backend/domain/model"
)

type DiscountRepository interface {
	FindAll(ctx context.Context) ([]*model.Discount, error)
	FindById(ctx context.Context, id string) (*model.Discount, error)
	Save(ctx context.Context, discount *model.Discount) error
	// Delete 割引を論理削除する。過去の注文からは引き続き参照できる
	Delete(ctx context.Context, id string) error
}
