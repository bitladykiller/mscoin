package logic

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"

	"mscoin-common/msdb/tran"
	"ucenter/internal/domain"
	"ucenter/internal/svc"
)

type withdrawLogicBase struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
	memberAddressDomain *domain.MemberAddressDomain
	memberDomain        *domain.MemberDomain
	memberWalletDomain  *domain.MemberWalletDomain
	transaction         tran.Transaction
	withdrawDomain      *domain.WithdrawDomain
}

func newWithdrawLogicBase(ctx context.Context, svcCtx *svc.ServiceContext) withdrawLogicBase {
	return withdrawLogicBase{
		ctx:                 ctx,
		svcCtx:              svcCtx,
		Logger:              logx.WithContext(ctx),
		memberAddressDomain: domain.NewMemberAddressDomain(svcCtx.Db),
		memberDomain:        domain.NewMemberDomain(svcCtx.Db),
		transaction:         tran.NewTransaction(svcCtx.Db.Conn),
		memberWalletDomain:  domain.NewMemberWalletDomain(svcCtx.Db, svcCtx.MarketRpc, svcCtx.Cache),
		withdrawDomain:      domain.NewWithdrawDomain(svcCtx.Db, svcCtx.MarketRpc, svcCtx.BitcoinAddress),
	}
}
