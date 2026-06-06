// Code scaffold aligned with the rate.proto RPC contract.

package server

import (
	"context"

	"grpc-common/market/types/rate"
	"market/internal/logic"
	"market/internal/svc"
)

type ExchangeRateServer struct {
	svcCtx *svc.ServiceContext
	rate.UnimplementedExchangeRateServer
}

func NewExchangeRateServer(svcCtx *svc.ServiceContext) *ExchangeRateServer {
	return &ExchangeRateServer{
		svcCtx: svcCtx,
	}
}

func (s *ExchangeRateServer) UsdRate(ctx context.Context, req *rate.RateReq) (*rate.RateRes, error) {
	l := logic.NewUsdRateLogic(ctx, s.svcCtx)
	return l.UsdRate(req)
}
