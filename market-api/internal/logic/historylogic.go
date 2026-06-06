package logic

import (
	"context"
	"time"

	"grpc-common/market/types/market"
	"market-api/internal/svc"
	"market-api/internal/types"
)

type HistoryLogic struct {
	marketLogicBase
}

func NewHistoryLogic(ctx context.Context, svcCtx *svc.ServiceContext) *HistoryLogic {
	return &HistoryLogic{
		marketLogicBase: newMarketLogicBase(ctx, svcCtx),
	}
}

func (l *HistoryLogic) History(req *types.MarketReq) (*types.HistoryKline, error) {
	ctx, cancel := context.WithTimeout(l.ctx, 10*time.Second)
	defer cancel()

	historyKline, err := l.svcCtx.MarketRpc.HistoryKline(ctx, &market.MarketReq{
		Symbol:     req.Symbol,
		From:       req.From,
		To:         req.To,
		Resolution: req.Resolution,
	})
	if err != nil {
		return nil, err
	}

	histories := historyKline.List
	list := make([][]any, len(histories))
	for i, v := range histories {
		content := make([]any, 6)
		content[0] = v.Time
		content[1] = v.Open
		content[2] = v.High
		content[3] = v.Low
		content[4] = v.Close
		content[5] = v.Volume
		list[i] = content
	}

	return &types.HistoryKline{
		List: list,
	}, nil
}
