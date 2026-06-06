package logic

import (
	"context"

	"grpc-common/ucenter/types/member"
	"grpc-common/ucenter/types/withdraw"
	"ucenter-api/internal/svc"
	"ucenter-api/internal/types"
)

type SendWithdrawCodeLogic struct {
	logicBase
}

func NewSendWithdrawCodeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SendWithdrawCodeLogic {
	return &SendWithdrawCodeLogic{
		logicBase: newLogicBase(ctx, svcCtx),
	}
}

func (l *SendWithdrawCodeLogic) SendCode(req *types.WithdrawReq) (string, error) {
	userID := l.ctx.Value("userId").(int64)
	memberInfo, err := l.svcCtx.UCMemberRpc.FindMemberById(l.ctx, &member.MemberReq{
		MemberId: userID,
	})
	if err != nil {
		return "", err
	}

	_, err = l.svcCtx.UCWithdrawRpc.SendCode(l.ctx, &withdraw.WithdrawReq{
		Phone: memberInfo.MobilePhone,
	})
	if err != nil {
		return "", err
	}
	return "success", nil
}
