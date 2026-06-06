// Code scaffold aligned with the order.proto RPC contract.

package server

import (
	"context"

	"exchange/internal/logic"
	"exchange/internal/svc"
	"grpc-common/exchange/types/order"
)

type OrderServer struct {
	svcCtx *svc.ServiceContext
	order.UnimplementedOrderServer
}

func NewOrderServer(svcCtx *svc.ServiceContext) *OrderServer {
	return &OrderServer{
		svcCtx: svcCtx,
	}
}

func (s *OrderServer) FindOrderHistory(ctx context.Context, req *order.OrderReq) (*order.OrderRes, error) {
	l := logic.NewFindOrderHistoryLogic(ctx, s.svcCtx)
	return l.FindOrderHistory(req)
}

func (s *OrderServer) FindOrderCurrent(ctx context.Context, req *order.OrderReq) (*order.OrderRes, error) {
	l := logic.NewFindOrderCurrentLogic(ctx, s.svcCtx)
	return l.FindOrderCurrent(req)
}

func (s *OrderServer) Add(ctx context.Context, req *order.OrderReq) (*order.AddOrderRes, error) {
	l := logic.NewAddLogic(ctx, s.svcCtx)
	return l.Add(req)
}

func (s *OrderServer) FindByOrderId(ctx context.Context, req *order.OrderReq) (*order.ExchangeOrderOrigin, error) {
	l := logic.NewFindByOrderIdLogic(ctx, s.svcCtx)
	return l.FindByOrderId(req)
}

func (s *OrderServer) CancelOrder(ctx context.Context, req *order.OrderReq) (*order.CancelOrderRes, error) {
	l := logic.NewCancelOrderLogic(ctx, s.svcCtx)
	return l.CancelOrder(req)
}
