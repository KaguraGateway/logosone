package grpc_server

import (
	"context"
	"log"

	"connectrpc.com/connect"
	"github.com/KaguraGateway/cafelogos-grpc/pkg/common"
	"github.com/KaguraGateway/cafelogos-grpc/pkg/pos"
	"github.com/KaguraGateway/logosone/logoregi-backend/application"
	"github.com/cockroachdb/errors"
	"github.com/samber/do"
)

func (s *GrpcServer) DeleteDiscount(ctx context.Context, req *connect.Request[pos.DeleteDiscountRequest]) (*connect.Response[common.Empty], error) {
	usecase := do.MustInvoke[application.DeleteDiscount](s.i)
	if err := usecase.Execute(ctx, req.Msg.DiscountId); err != nil {
		if errors.Is(err, application.ErrDiscountNotFound) {
			return nil, connect.NewError(connect.CodeNotFound, err)
		}
		if errors.Is(err, application.ErrDiscountIdRequired) {
			return nil, connect.NewError(connect.CodeInvalidArgument, err)
		}
		log.Printf("%v", err)
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	return connect.NewResponse(&common.Empty{}), nil
}
