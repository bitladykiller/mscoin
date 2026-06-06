package logic

import (
	"context"

	"exchange/internal/svc"
	"grpc-common/exchange/types/order"
)

type CancelOrderLogic struct {
	exchangeOrderLogicBase
}

func NewCancelOrderLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CancelOrderLogic {
	return &CancelOrderLogic{
		exchangeOrderLogicBase: newExchangeOrderLogicBase(ctx, svcCtx),
	}
}

func (l *CancelOrderLogic) CancelOrder(req *order.OrderReq) (*order.CancelOrderRes, error) {
	l.exchangeOrderDomain.UpdateStatusCancel(l.ctx, req.OrderId)
	return nil, nil
}
