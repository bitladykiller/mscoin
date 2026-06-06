package logic

import (
	"context"

	"exchange/internal/domain"
	"exchange/internal/svc"
	"mscoin-common/msdb/tran"

	"github.com/zeromicro/go-zero/core/logx"
)

// exchangeOrderLogicBase holds the shared dependencies used by the order RPC
// method handlers. Splitting method logic into separate files keeps the layout
// close to the standard goctl RPC structure without duplicating setup code.
type exchangeOrderLogicBase struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
	exchangeOrderDomain *domain.ExchangeOrderDomain
	transaction         tran.Transaction
	kafkaDomain         *domain.KafkaDomain
}

func newExchangeOrderLogicBase(ctx context.Context, svcCtx *svc.ServiceContext) exchangeOrderLogicBase {
	orderDomain := domain.NewExchangeOrderDomain(svcCtx.Db)

	return exchangeOrderLogicBase{
		ctx:                 ctx,
		svcCtx:              svcCtx,
		Logger:              logx.WithContext(ctx),
		exchangeOrderDomain: orderDomain,
		transaction:         tran.NewTransaction(svcCtx.Db.Conn),
		kafkaDomain:         domain.NewKafkaDomain(svcCtx.KafkaClient, orderDomain),
	}
}
