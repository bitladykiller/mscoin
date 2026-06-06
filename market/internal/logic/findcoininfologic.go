package logic

import (
	"context"
	"time"

	"github.com/jinzhu/copier"

	"grpc-common/market/types/market"
	"market/internal/svc"
)

type FindCoinInfoLogic struct {
	marketLogicBase
}

func NewFindCoinInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FindCoinInfoLogic {
	return &FindCoinInfoLogic{
		marketLogicBase: newMarketLogicBase(ctx, svcCtx),
	}
}

func (l *FindCoinInfoLogic) FindCoinInfo(req *market.MarketReq) (*market.Coin, error) {
	ctx, cancel := context.WithTimeout(l.ctx, 5*time.Second)
	defer cancel()

	coin, err := l.coinDomain.FindCoinInfo(ctx, req.Unit)
	if err != nil {
		return nil, err
	}

	resp := &market.Coin{}
	if err := copier.Copy(resp, coin); err != nil {
		return nil, err
	}
	return resp, nil
}
