package logic

import (
	"context"

	"grpc-common/ucenter/types/withdraw"
	"mscoin-common/pages"
	"ucenter-api/internal/svc"
	"ucenter-api/internal/types"
)

type WithdrawRecordLogic struct {
	logicBase
}

func NewWithdrawRecordLogic(ctx context.Context, svcCtx *svc.ServiceContext) *WithdrawRecordLogic {
	return &WithdrawRecordLogic{
		logicBase: newLogicBase(ctx, svcCtx),
	}
}

func (l *WithdrawRecordLogic) Record(req *types.WithdrawReq) (*pages.PageResult, error) {
	userID := l.ctx.Value("userId").(int64)
	records, err := l.svcCtx.UCWithdrawRpc.WithdrawRecord(l.ctx, &withdraw.WithdrawReq{
		UserId:   userID,
		Page:     int64(req.Page),
		PageSize: int64(req.PageSize),
	})
	if err != nil {
		return nil, err
	}

	list := records.List
	items := make([]any, len(list))
	for i := range list {
		items[i] = list[i]
	}

	return pages.New(items, int64(req.Page), int64(req.PageSize), records.Total), nil
}
