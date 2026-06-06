package svc

import (
	"exchange/internal/config"
	"exchange/internal/consumer"
	"exchange/internal/database"
	"exchange/internal/processor"
	"github.com/zeromicro/go-zero/zrpc"
	"grpc-common/market/mclient"
	"grpc-common/ucenter/ucclient"
	"mscoin-common/msdb"
	"mscoin-common/redisx"
)

type ServiceContext struct {
	Config      config.Config
	Cache       *redisx.Client
	Db          *msdb.MsDB
	MongoClient *database.MongoClient
	MemberRpc   ucclient.Member
	MarketRpc   mclient.Market
	AssetRpc    ucclient.Asset
	KafkaClient *database.KafkaClient
}

func (sc *ServiceContext) init() {
	factory := processor.NewCoinTradeFactory()
	factory.Init(sc.MarketRpc, sc.KafkaClient, sc.Db)
	kafkaConsumer := consumer.NewKafkaConsumer(sc.KafkaClient, factory, sc.Db)
	kafkaConsumer.Run()
}

func NewServiceContext(c config.Config) *ServiceContext {
	kafkaClient := database.NewKafkaClient(c.Kafka)
	client, _ := zrpc.NewClient(c.UCenterRpc)
	newClient, _ := zrpc.NewClient(c.MarketRpc)
	s := &ServiceContext{
		Config:      c,
		Cache:       redisx.New(c.CacheRedis),
		Db:          database.ConnMysql(c.Mysql),
		MongoClient: database.ConnectMongo(c.Mongo),
		MemberRpc:   ucclient.NewMember(client),
		MarketRpc:   mclient.NewMarket(newClient),
		AssetRpc:    ucclient.NewAsset(client),
		KafkaClient: kafkaClient,
	}
	s.init()
	return s
}
