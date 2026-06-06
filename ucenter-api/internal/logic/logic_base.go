package logic

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"

	"ucenter-api/internal/svc"
)

type logicBase struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func newLogicBase(ctx context.Context, svcCtx *svc.ServiceContext) logicBase {
	return logicBase{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}
