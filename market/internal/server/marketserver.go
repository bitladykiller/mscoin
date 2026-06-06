// Code scaffold aligned with the market.proto RPC contract.

package server

import (
	"context"

	"grpc-common/market/types/market"
	"market/internal/logic"
	"market/internal/svc"
)

type MarketServer struct {
	svcCtx *svc.ServiceContext
	market.UnimplementedMarketServer
}

func NewMarketServer(svcCtx *svc.ServiceContext) *MarketServer {
	return &MarketServer{
		svcCtx: svcCtx,
	}
}

func (s *MarketServer) FindSymbolThumbTrend(ctx context.Context, req *market.MarketReq) (*market.SymbolThumbRes, error) {
	l := logic.NewFindSymbolThumbTrendLogic(ctx, s.svcCtx)
	return l.FindSymbolThumbTrend(req)
}

func (s *MarketServer) FindSymbolInfo(ctx context.Context, req *market.MarketReq) (*market.ExchangeCoin, error) {
	l := logic.NewFindSymbolInfoLogic(ctx, s.svcCtx)
	return l.FindSymbolInfo(req)
}

func (s *MarketServer) FindCoinInfo(ctx context.Context, req *market.MarketReq) (*market.Coin, error) {
	l := logic.NewFindCoinInfoLogic(ctx, s.svcCtx)
	return l.FindCoinInfo(req)
}

func (s *MarketServer) HistoryKline(ctx context.Context, req *market.MarketReq) (*market.HistoryRes, error) {
	l := logic.NewHistoryKlineLogic(ctx, s.svcCtx)
	return l.HistoryKline(req)
}

func (s *MarketServer) FindExchangeCoinVisible(ctx context.Context, req *market.MarketReq) (*market.ExchangeCoinRes, error) {
	l := logic.NewFindExchangeCoinVisibleLogic(ctx, s.svcCtx)
	return l.FindExchangeCoinVisible(req)
}

func (s *MarketServer) FindAllCoin(ctx context.Context, req *market.MarketReq) (*market.CoinList, error) {
	l := logic.NewFindAllCoinLogic(ctx, s.svcCtx)
	return l.FindAllCoin(req)
}

func (s *MarketServer) FindCoinById(ctx context.Context, req *market.MarketReq) (*market.Coin, error) {
	l := logic.NewFindCoinByIdLogic(ctx, s.svcCtx)
	return l.FindById(req)
}
