package logic

import (
	"context"

	"github.com/jinzhu/copier"

	"exchange/internal/svc"
	"grpc-common/exchange/types/order"
)

type FindOrderCurrentLogic struct {
	exchangeOrderLogicBase
}

func NewFindOrderCurrentLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FindOrderCurrentLogic {
	return &FindOrderCurrentLogic{
		exchangeOrderLogicBase: newExchangeOrderLogicBase(ctx, svcCtx),
	}
}

func (l *FindOrderCurrentLogic) FindOrderCurrent(req *order.OrderReq) (*order.OrderRes, error) {
	exchangeOrders, total, err := l.exchangeOrderDomain.FindOrderCurrent(
		l.ctx,
		req.Symbol,
		req.Page,
		req.PageSize,
		req.UserId,
	)
	if err != nil {
		return nil, err
	}

	var list []*order.ExchangeOrder
	copier.Copy(&list, exchangeOrders)

	return &order.OrderRes{
		List:  list,
		Total: total,
	}, nil
}
