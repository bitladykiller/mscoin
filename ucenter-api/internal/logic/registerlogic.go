package logic

import (
	"context"
	"time"

	"github.com/jinzhu/copier"

	"grpc-common/ucenter/types/register"
	"ucenter-api/internal/svc"
	"ucenter-api/internal/types"
)

type RegisterLogic struct {
	logicBase
}

func NewRegisterLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RegisterLogic {
	return &RegisterLogic{
		logicBase: newLogicBase(ctx, svcCtx),
	}
}

func (l *RegisterLogic) Register(req *types.Request) (resp *types.Response, err error) {
	ctx, cancelFunc := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelFunc()

	regReq := &register.RegReq{}
	if err := copier.Copy(regReq, req); err != nil {
		return nil, err
	}
	_, err = l.svcCtx.UCRegisterRpc.RegisterByPhone(ctx, regReq)
	if err != nil {
		return nil, err
	}
	return
}
