package database

import (
	"mscoin-common/msdb"
)

type MysqlConfig struct {
	DataSource string
}

func ConnMysql(c MysqlConfig) *msdb.MsDB {
	return msdb.OpenMySQL(c.DataSource)
}
