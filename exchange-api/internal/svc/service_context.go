package svc

import (
	"exchange-api/internal/config"
	"exchange-api/internal/middleware"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
	"grpc-common/exchange/eclient"
)

type ServiceContext struct {
	Config   config.Config
	Auth     rest.Middleware
	OrderRpc eclient.Order
}

func NewServiceContext(c config.Config) *ServiceContext {
	order := eclient.NewOrder(zrpc.MustNewClient(c.ExchangeRpc))
	return &ServiceContext{
		Config:   c,
		Auth:     middleware.NewAuthMiddleware(c.JWT.AccessSecret).Handle,
		OrderRpc: order,
	}
}
