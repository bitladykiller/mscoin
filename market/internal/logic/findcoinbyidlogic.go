package logic

import (
	"context"
	"time"

	"github.com/jinzhu/copier"

	"grpc-common/market/types/market"
	"market/internal/svc"
)

type FindCoinByIdLogic struct {
	marketLogicBase
}

func NewFindCoinByIdLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FindCoinByIdLogic {
	return &FindCoinByIdLogic{
		marketLogicBase: newMarketLogicBase(ctx, svcCtx),
	}
}

func (l *FindCoinByIdLogic) FindById(req *market.MarketReq) (*market.Coin, error) {
	ctx, cancel := context.WithTimeout(l.ctx, 5*time.Second)
	defer cancel()

	coin, err := l.coinDomain.FindCoinId(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	resp := &market.Coin{}
	if err := copier.Copy(resp, coin); err != nil {
		return nil, err
	}
	return resp, nil
}
