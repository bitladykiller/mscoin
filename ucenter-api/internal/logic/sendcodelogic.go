package logic

import (
	"context"
	"time"

	"grpc-common/ucenter/types/register"
	"ucenter-api/internal/svc"
	"ucenter-api/internal/types"
)

type SendCodeLogic struct {
	logicBase
}

func NewSendCodeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SendCodeLogic {
	return &SendCodeLogic{
		logicBase: newLogicBase(ctx, svcCtx),
	}
}

func (l *SendCodeLogic) SendCode(req *types.CodeRequest) (resp *types.CodeResponse, err error) {
	ctx, cancelFunc := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelFunc()

	_, err = l.svcCtx.UCRegisterRpc.SendCode(ctx, &register.CodeReq{
		Phone:   req.Phone,
		Country: req.Country,
	})
	if err != nil {
		return nil, err
	}
	return
}
