package logic

import (
	"context"

	"grpc-common/ucenter/types/withdraw"
	"ucenter-api/internal/svc"
	"ucenter-api/internal/types"
)

type WithdrawCodeLogic struct {
	logicBase
}

func NewWithdrawCodeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *WithdrawCodeLogic {
	return &WithdrawCodeLogic{
		logicBase: newLogicBase(ctx, svcCtx),
	}
}

func (l *WithdrawCodeLogic) WithdrawCode(req *types.WithdrawReq) (string, error) {
	userID := l.ctx.Value("userId").(int64)
	_, err := l.svcCtx.UCWithdrawRpc.WithdrawCode(l.ctx, &withdraw.WithdrawReq{
		UserId:     userID,
		Unit:       req.Unit,
		JyPassword: req.JyPassword,
		Code:       req.Code,
		Address:    req.Address,
		Amount:     req.Amount,
		Fee:        req.Fee,
	})
	if err != nil {
		return "fail", err
	}
	return "success", nil
}
