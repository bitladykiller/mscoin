package logic

import (
	"context"

	"github.com/jinzhu/copier"

	"grpc-common/market/types/market"
	"market/internal/svc"
)

type FindAllCoinLogic struct {
	marketLogicBase
}

func NewFindAllCoinLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FindAllCoinLogic {
	return &FindAllCoinLogic{
		marketLogicBase: newMarketLogicBase(ctx, svcCtx),
	}
}

func (l *FindAllCoinLogic) FindAllCoin(req *market.MarketReq) (*market.CoinList, error) {
	coinList, err := l.coinDomain.FindAll(l.ctx)
	if err != nil {
		return nil, err
	}

	var list []*market.Coin
	copier.Copy(&list, coinList)
	return &market.CoinList{
		List: list,
	}, nil
}
