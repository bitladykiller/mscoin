package logic

import (
	"context"

	"github.com/jinzhu/copier"

	"grpc-common/market/types/market"
	"market/internal/svc"
)

type FindSymbolInfoLogic struct {
	marketLogicBase
}

func NewFindSymbolInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FindSymbolInfoLogic {
	return &FindSymbolInfoLogic{
		marketLogicBase: newMarketLogicBase(ctx, svcCtx),
	}
}

func (l *FindSymbolInfoLogic) FindSymbolInfo(req *market.MarketReq) (*market.ExchangeCoin, error) {
	exchangeCoin, err := l.exchangeCoinDomain.FindBySymbol(l.ctx, req.Symbol)
	if err != nil {
		return nil, err
	}

	resp := &market.ExchangeCoin{}
	copier.Copy(resp, exchangeCoin)
	return resp, nil
}
