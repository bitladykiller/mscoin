package logic

import (
	"context"
	"time"

	"github.com/zeromicro/go-zero/core/logx"

	"exchange-api/internal/svc"
	"exchange-api/internal/types"
	"grpc-common/exchange/types/order"
	"mscoin-common/pages"
)

type HistoryLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewHistoryLogic(ctx context.Context, svcCtx *svc.ServiceContext) *HistoryLogic {
	return &HistoryLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *HistoryLogic) History(req *types.ExchangeReq) (*pages.PageResult, error) {
	ctx, cancel := context.WithTimeout(l.ctx, 10*time.Second)
	defer cancel()

	userID := l.ctx.Value("userId").(int64)
	orderRes, err := l.svcCtx.OrderRpc.FindOrderHistory(ctx, &order.OrderReq{
		Symbol:   req.Symbol,
		Page:     req.PageNo,
		PageSize: req.PageSize,
		UserId:   userID,
	})
	if err != nil {
		return nil, err
	}

	list := orderRes.List
	items := make([]any, len(list))
	for i := range list {
		items[i] = list[i]
	}

	return pages.New(items, req.PageNo, req.PageSize, orderRes.Total), nil
}
