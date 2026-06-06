package logic

import (
	"context"

	"github.com/jinzhu/copier"

	"grpc-common/market/types/market"
	"market/internal/svc"
)

type FindExchangeCoinVisibleLogic struct {
	marketLogicBase
}

func NewFindExchangeCoinVisibleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FindExchangeCoinVisibleLogic {
	return &FindExchangeCoinVisibleLogic{
		marketLogicBase: newMarketLogicBase(ctx, svcCtx),
	}
}

func (l *FindExchangeCoinVisibleLogic) FindExchangeCoinVisible(req *market.MarketReq) (*market.ExchangeCoinRes, error) {
	exchangeCoins := l.exchangeCoinDomain.FindVisible(l.ctx)
	var list []*market.ExchangeCoin
	copier.Copy(&list, exchangeCoins)

	return &market.ExchangeCoinRes{
		List: list,
	}, nil
}
