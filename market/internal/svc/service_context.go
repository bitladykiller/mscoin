package svc

import (
	"market/internal/config"
	"market/internal/database"
	"mscoin-common/msdb"
	"mscoin-common/redisx"
)

type ServiceContext struct {
	Config      config.Config
	Cache       *redisx.Client
	Db          *msdb.MsDB
	MongoClient *database.MongoClient
}

func NewServiceContext(c config.Config) *ServiceContext {
	return &ServiceContext{
		Config:      c,
		Cache:       redisx.New(c.CacheRedis),
		Db:          database.ConnMysql(c.Mysql),
		MongoClient: database.ConnectMongo(c.Mongo),
	}
}
