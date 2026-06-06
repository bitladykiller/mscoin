package svc

import (
	"github.com/zeromicro/go-zero/zrpc"
	"grpc-common/exchange/eclient"
	"grpc-common/market/mclient"
	"mscoin-common/msdb"
	"mscoin-common/redisx"
	"ucenter/internal/config"
	"ucenter/internal/consumer"
	"ucenter/internal/database"
)

type ServiceContext struct {
	Config         config.Config
	Cache          *redisx.Client
	Db             *msdb.MsDB
	MarketRpc      mclient.Market
	KafkaCli       *database.KafkaClient
	BitcoinAddress string
}

func NewServiceContext(c config.Config) *ServiceContext {
	redisCache := redisx.New(c.CacheRedis)
	mysql := database.ConnMysql(c.Mysql.DataSource)
	cli := database.NewKafkaClient(c.Kafka).StartRead("add-exchange-order")
	order := eclient.NewOrder(zrpc.MustNewClient(c.ExchangeRpc))
	go consumer.ExchangeOrderAdd(redisCache, cli, order, mysql)
	completeCli := cli.StartReadNew("exchange_order_complete_update_success")
	go consumer.ExchangeOrderComplete(redisCache, completeCli, mysql)
	btCli := cli.StartReadNew("BTC_TRANSACTION")
	go consumer.BitCoinTransaction(redisCache, btCli, mysql)
	withdrawCli := cli.StartReadNew("withdraw")
	go consumer.WithdrawConsumer(withdrawCli, mysql, c.Bitcoin.Address)
	return &ServiceContext{
		Config:         c,
		Cache:          redisCache,
		Db:             mysql,
		MarketRpc:      mclient.NewMarket(zrpc.MustNewClient(c.MarketRpc)),
		KafkaCli:       cli,
		BitcoinAddress: c.Bitcoin.Address,
	}
}
