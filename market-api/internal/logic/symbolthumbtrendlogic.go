package logic

import (
	"context"
	"time"

	"github.com/jinzhu/copier"

	"grpc-common/market/types/market"
	"market-api/internal/svc"
	"market-api/internal/types"
)

type SymbolThumbTrendLogic struct {
	marketLogicBase
}

func NewSymbolThumbTrendLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SymbolThumbTrendLogic {
	return &SymbolThumbTrendLogic{
		marketLogicBase: newMarketLogicBase(ctx, svcCtx),
	}
}

func (l *SymbolThumbTrendLogic) SymbolThumbTrend(req *types.MarketReq) (list []*types.CoinThumbResp, err error) {
	var thumbs []*market.CoinThumb
	thumb := l.svcCtx.Processor.GetThumb()
	isCache := false
	if thumb != nil {
		switch thumb.(type) {
		case []*market.CoinThumb:
			thumbs = thumb.([]*market.CoinThumb)
			isCache = true
		}
	}
	if !isCache {
		ctx, cancelFunc := context.WithTimeout(l.ctx, 10*time.Second)
		defer cancelFunc()
		symbolThumbRes, err := l.svcCtx.MarketRpc.FindSymbolThumbTrend(ctx, &market.MarketReq{
			Ip: req.Ip,
		})
		if err != nil {
			return nil, err
		}
		thumbs = symbolThumbRes.List
	}
	if err := copier.Copy(&list, thumbs); err != nil {
		return nil, err
	}
	return
}
