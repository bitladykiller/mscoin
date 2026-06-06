package logic

import (
	"context"

	"github.com/jinzhu/copier"

	"exchange/internal/svc"
	"grpc-common/exchange/types/order"
)

type FindByOrderIdLogic struct {
	exchangeOrderLogicBase
}

func NewFindByOrderIdLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FindByOrderIdLogic {
	return &FindByOrderIdLogic{
		exchangeOrderLogicBase: newExchangeOrderLogicBase(ctx, svcCtx),
	}
}

func (l *FindByOrderIdLogic) FindByOrderId(req *order.OrderReq) (*order.ExchangeOrderOrigin, error) {
	exchangeOrder, err := l.exchangeOrderDomain.FindOrderByOrderId(l.ctx, req.OrderId)
	if err != nil {
		return nil, err
	}

	oo := &order.ExchangeOrderOrigin{}
	copier.Copy(oo, exchangeOrder)

	return oo, nil
}
