package logic

import (
	"context"
	"time"

	"grpc-common/ucenter/types/asset"
	"mscoin-common/pages"
	"ucenter-api/internal/svc"
	"ucenter-api/internal/types"
)

type FindTransactionLogic struct {
	logicBase
}

func NewFindTransactionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FindTransactionLogic {
	return &FindTransactionLogic{
		logicBase: newLogicBase(ctx, svcCtx),
	}
}

func (l *FindTransactionLogic) FindTransaction(req *types.AssetReq) (*pages.PageResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	userID := l.ctx.Value("userId").(int64)
	resp, err := l.svcCtx.UCAssetRpc.FindTransaction(ctx, &asset.AssetReq{
		UserId:    userID,
		StartTime: req.StartTime,
		EndTime:   req.EndTime,
		PageNo:    int64(req.PageNo),
		PageSize:  int64(req.PageSize),
		Symbol:    req.Symbol,
		Type:      req.Type,
	})
	if err != nil {
		return nil, err
	}

	total := resp.Total
	items := make([]any, len(resp.List))
	for i, v := range resp.List {
		items[i] = v
	}

	return pages.New(items, int64(req.PageNo), int64(req.PageSize), total), nil
}
