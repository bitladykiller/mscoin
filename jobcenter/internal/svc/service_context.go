package svc

import (
	"github.com/zeromicro/go-zero/zrpc"
	"grpc-common/ucenter/ucclient"
	"jobcenter/internal/config"
	"jobcenter/internal/database"
	"mscoin-common/redisx"
)

type ServiceContext struct {
	Config         config.Config
	MongoClient    *database.MongoClient
	KafkaClient    *database.KafkaClient
	Cache          *redisx.Client
	AssetRpc       ucclient.Asset
	BitCoinAddress string
}

func NewServiceContext(c config.Config) *ServiceContext {
	client := database.NewKafkaClient(c.Kafka)
	client.StartWrite()
	return &ServiceContext{
		Config:         c,
		MongoClient:    database.ConnectMongo(c.Mongo),
		KafkaClient:    client,
		Cache:          redisx.New(c.CacheRedis),
		AssetRpc:       ucclient.NewAsset(zrpc.MustNewClient(c.UCenterRpc)),
		BitCoinAddress: c.Bitcoin.Address,
	}
}
