package logic

import (
	"context"
	"errors"
	"time"

	"github.com/jinzhu/copier"

	"grpc-common/market/types/market"
	"market-api/internal/svc"
	"market-api/internal/types"
)

type CoinInfoLogic struct {
	marketLogicBase
}

func NewCoinInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CoinInfoLogic {
	return &CoinInfoLogic{
		marketLogicBase: newMarketLogicBase(ctx, svcCtx),
	}
}

func (l *CoinInfoLogic) CoinInfo(req *types.MarketReq) (*types.Coin, error) {
	ctx, cancel := context.WithTimeout(l.ctx, 5*time.Second)
	defer cancel()

	coin, err := l.svcCtx.MarketRpc.FindCoinInfo(ctx, &market.MarketReq{
		Unit: req.Unit,
	})
	if err != nil {
		return nil, err
	}

	resp := &types.Coin{}
	if err := copier.Copy(&resp, coin); err != nil {
		return nil, errors.New("数据格式有误")
	}
	return resp, nil
}
