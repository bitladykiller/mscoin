package logic

import (
	"context"
	"time"

	"grpc-common/ucenter/types/withdraw"
	"ucenter/internal/svc"
)

type SendWithdrawLogic struct {
	withdrawLogicBase
}

func NewSendWithdrawLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SendWithdrawLogic {
	return &SendWithdrawLogic{
		withdrawLogicBase: newWithdrawLogicBase(ctx, svcCtx),
	}
}

func (l *SendWithdrawLogic) SendCode(req *withdraw.WithdrawReq) (*withdraw.NoRes, error) {
	code := "123456"
	err := l.svcCtx.Cache.SetWithExpireCtx(l.ctx, "WITHDRAW::"+req.Phone, code, 5*time.Minute)
	return &withdraw.NoRes{}, err
}
