package logic

import (
	"context"

	"mscoin-common/tools"
	"ucenter-api/internal/svc"
)

type CheckLoginLogic struct {
	logicBase
}

func NewCheckLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CheckLoginLogic {
	return &CheckLoginLogic{
		logicBase: newLogicBase(ctx, svcCtx),
	}
}

func (l *CheckLoginLogic) CheckLogin(token string) (bool, error) {
	_, err := tools.ParseToken(token, l.svcCtx.Config.JWT.AccessSecret)
	if err != nil {
		l.Logger.Error(err)
		return false, nil
	}
	return true, nil
}
