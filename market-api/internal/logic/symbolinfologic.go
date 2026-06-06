package logic

import (
	"context"
	"time"

	"github.com/jinzhu/copier"

	"grpc-common/market/types/market"
	"market-api/internal/svc"
	"market-api/internal/types"
)

type SymbolInfoLogic struct {
	marketLogicBase
}

func NewSymbolInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SymbolInfoLogic {
	return &SymbolInfoLogic{
		marketLogicBase: newMarketLogicBase(ctx, svcCtx),
	}
}

func (l *SymbolInfoLogic) SymbolInfo(req types.MarketReq) (resp *types.ExchangeCoinResp, err error) {
	ctx, cancelFunc := context.WithTimeout(l.ctx, 10*time.Second)
	defer cancelFunc()

	esRes, err := l.svcCtx.MarketRpc.FindSymbolInfo(ctx, &market.MarketReq{
		Ip:     req.Ip,
		Symbol: req.Symbol,
	})
	if err != nil {
		return nil, err
	}

	resp = &types.ExchangeCoinResp{}
	if err := copier.Copy(resp, esRes); err != nil {
		return nil, err
	}
	return
}
