package logic

import (
	"context"

	"github.com/jinzhu/copier"

	"grpc-common/ucenter/types/withdraw"
	"ucenter/internal/svc"
)

type WithdrawRecordLogic struct {
	withdrawLogicBase
}

func NewWithdrawRecordLogic(ctx context.Context, svcCtx *svc.ServiceContext) *WithdrawRecordLogic {
	return &WithdrawRecordLogic{
		withdrawLogicBase: newWithdrawLogicBase(ctx, svcCtx),
	}
}

func (l *WithdrawRecordLogic) WithdrawRecord(req *withdraw.WithdrawReq) (*withdraw.RecordList, error) {
	list, total, err := l.withdrawDomain.RecordList(l.ctx, req.UserId, req.Page, req.PageSize)
	if err != nil {
		return nil, err
	}

	var rList []*withdraw.WithdrawRecord
	copier.Copy(&rList, list)
	return &withdraw.RecordList{
		List:  rList,
		Total: total,
	}, nil
}
