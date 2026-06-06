package logic

import (
	"context"
	"time"

	"grpc-common/market/types/market"
	"market/internal/svc"
)

type HistoryKlineLogic struct {
	marketLogicBase
}

func NewHistoryKlineLogic(ctx context.Context, svcCtx *svc.ServiceContext) *HistoryKlineLogic {
	return &HistoryKlineLogic{
		marketLogicBase: newMarketLogicBase(ctx, svcCtx),
	}
}

func (l *HistoryKlineLogic) HistoryKline(req *market.MarketReq) (*market.HistoryRes, error) {
	ctx, cancel := context.WithTimeout(l.ctx, 10*time.Second)
	defer cancel()

	period := "1H"
	if req.Resolution == "60" {
		period = "1H"
	} else if req.Resolution == "30" {
		period = "30m"
	} else if req.Resolution == "15" {
		period = "15m"
	} else if req.Resolution == "5" {
		period = "5m"
	} else if req.Resolution == "1" {
		period = "1m"
	} else if req.Resolution == "1D" {
		period = "1D"
	} else if req.Resolution == "1W" {
		period = "1W"
	} else if req.Resolution == "1M" {
		period = "1M"
	}

	histories, err := l.marketDomain.HistoryKline(ctx, req.Symbol, req.From, req.To, period)
	if err != nil {
		return nil, err
	}

	return &market.HistoryRes{
		List: histories,
	}, nil
}
