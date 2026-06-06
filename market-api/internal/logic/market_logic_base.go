package logic

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"

	"market-api/internal/svc"
)

type marketLogicBase struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func newMarketLogicBase(ctx context.Context, svcCtx *svc.ServiceContext) marketLogicBase {
	return marketLogicBase{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}
