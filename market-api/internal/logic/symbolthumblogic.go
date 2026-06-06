package logic

import (
	"context"

	"github.com/jinzhu/copier"

	"grpc-common/market/types/market"
	"market-api/internal/svc"
	"market-api/internal/types"
)

type SymbolThumbLogic struct {
	marketLogicBase
}

func NewSymbolThumbLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SymbolThumbLogic {
	return &SymbolThumbLogic{
		marketLogicBase: newMarketLogicBase(ctx, svcCtx),
	}
}

func (l *SymbolThumbLogic) SymbolThumb(req *types.MarketReq) (list []*types.CoinThumbResp, err error) {
	var thumbs []*market.CoinThumb
	thumb := l.svcCtx.Processor.GetThumb()
	if thumb != nil {
		switch thumb.(type) {
		case []*market.CoinThumb:
			thumbs = thumb.([]*market.CoinThumb)
		}
	}
	if err := copier.Copy(&list, thumbs); err != nil {
		return nil, err
	}
	return
}
