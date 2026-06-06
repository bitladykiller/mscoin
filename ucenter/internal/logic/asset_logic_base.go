package logic

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"

	"ucenter/internal/domain"
	"ucenter/internal/svc"
)

type assetLogicBase struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
	memberDomain            *domain.MemberDomain
	memberWalletDomain      *domain.MemberWalletDomain
	memberTransactionDomain *domain.MemberTransactionDomain
}

func newAssetLogicBase(ctx context.Context, svcCtx *svc.ServiceContext) assetLogicBase {
	return assetLogicBase{
		ctx:                     ctx,
		svcCtx:                  svcCtx,
		Logger:                  logx.WithContext(ctx),
		memberDomain:            domain.NewMemberDomain(svcCtx.Db),
		memberWalletDomain:      domain.NewMemberWalletDomain(svcCtx.Db, svcCtx.MarketRpc, svcCtx.Cache),
		memberTransactionDomain: domain.NewMemberTransactionDomain(svcCtx.Db),
	}
}
