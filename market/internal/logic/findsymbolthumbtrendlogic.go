package logic

import (
	"context"

	"grpc-common/market/types/market"
	"market/internal/svc"
)

type FindSymbolThumbTrendLogic struct {
	marketLogicBase
}

func NewFindSymbolThumbTrendLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FindSymbolThumbTrendLogic {
	return &FindSymbolThumbTrendLogic{
		marketLogicBase: newMarketLogicBase(ctx, svcCtx),
	}
}

func (l *FindSymbolThumbTrendLogic) FindSymbolThumbTrend(req *market.MarketReq) (*market.SymbolThumbRes, error) {
	coins := l.exchangeCoinDomain.FindVisible(l.ctx)
	coinThumbs := l.marketDomain.SymbolThumbTrend(coins)

	return &market.SymbolThumbRes{
		List: coinThumbs,
	}, nil
}
