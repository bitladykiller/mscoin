package logic

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"

	"grpc-common/market/types/rate"
	"market/internal/domain"
	"market/internal/svc"
)

type UsdRateLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
	exchangeRateDomain *domain.ExchangeRateDomain
}

func NewUsdRateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UsdRateLogic {
	return &UsdRateLogic{
		ctx:                ctx,
		svcCtx:             svcCtx,
		Logger:             logx.WithContext(ctx),
		exchangeRateDomain: domain.NewExchangeRateDomain(),
	}
}

func (l *UsdRateLogic) UsdRate(req *rate.RateReq) (*rate.RateRes, error) {
	usdRate := l.exchangeRateDomain.UsdRate(req.Unit)
	return &rate.RateRes{
		Rate: usdRate,
	}, nil
}
