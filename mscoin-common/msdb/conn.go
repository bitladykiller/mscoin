package msdb

import (
	"database/sql"
	"errors"
	"github.com/jmoiron/sqlx"
)

type DbConn = sqlx.ExtContext

type MsDB struct {
	Conn *sqlx.DB
}

func IsNotFound(err error) bool {
	return errors.Is(err, sql.ErrNoRows)
}
