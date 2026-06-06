package logic

import (
	"context"

	"github.com/jinzhu/copier"

	"exchange/internal/svc"
	"grpc-common/exchange/types/order"
)

type FindOrderHistoryLogic struct {
	exchangeOrderLogicBase
}

func NewFindOrderHistoryLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FindOrderHistoryLogic {
	return &FindOrderHistoryLogic{
		exchangeOrderLogicBase: newExchangeOrderLogicBase(ctx, svcCtx),
	}
}

func (l *FindOrderHistoryLogic) FindOrderHistory(req *order.OrderReq) (*order.OrderRes, error) {
	exchangeOrders, total, err := l.exchangeOrderDomain.FindOrderHistory(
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
