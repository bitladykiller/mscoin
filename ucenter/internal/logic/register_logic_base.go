package logic

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"

	"ucenter/internal/domain"
	"ucenter/internal/svc"
)

const RegisterCacheKey = "REGISTER::"

type registerLogicBase struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
	CaptchaDomain *domain.CaptchaDomain
	MemberDomain  *domain.MemberDomain
}

func newRegisterLogicBase(ctx context.Context, svcCtx *svc.ServiceContext) registerLogicBase {
	return registerLogicBase{
		ctx:           ctx,
		svcCtx:        svcCtx,
		Logger:        logx.WithContext(ctx),
		CaptchaDomain: domain.NewCaptchaDomain(),
		MemberDomain:  domain.NewMemberDomain(svcCtx.Db),
	}
}
