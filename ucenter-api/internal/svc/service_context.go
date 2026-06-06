package svc

import (
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
	"grpc-common/market/mclient"
	"grpc-common/ucenter/ucclient"
	"ucenter-api/internal/config"
	"ucenter-api/internal/middleware"
)

type ServiceContext struct {
	Config        config.Config
	Auth          rest.Middleware
	UCRegisterRpc ucclient.Register
	UCLoginRpc    ucclient.Login
	UCAssetRpc    ucclient.Asset
	UCMemberRpc   ucclient.Member
	UCWithdrawRpc ucclient.Withdraw
	MarketRpc     mclient.Market
}

func NewServiceContext(c config.Config) *ServiceContext {
	return &ServiceContext{
		Config:        c,
		Auth:          middleware.NewAuthMiddleware(c.JWT.AccessSecret).Handle,
		UCRegisterRpc: ucclient.NewRegister(zrpc.MustNewClient(c.UCenterRpc)),
		UCLoginRpc:    ucclient.NewLogin(zrpc.MustNewClient(c.UCenterRpc)),
		UCAssetRpc:    ucclient.NewAsset(zrpc.MustNewClient(c.UCenterRpc)),
		UCMemberRpc:   ucclient.NewMember(zrpc.MustNewClient(c.UCenterRpc)),
		UCWithdrawRpc: ucclient.NewWithdraw(zrpc.MustNewClient(c.UCenterRpc)),
		MarketRpc:     mclient.NewMarket(zrpc.MustNewClient(c.MarketRpc)),
	}
}
