package database

import (
	"mscoin-common/msdb"
)

func ConnMysql(dsn string) *msdb.MsDB {
	return msdb.OpenMySQL(dsn)
}
