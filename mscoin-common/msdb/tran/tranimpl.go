package tran

import (
	"context"
	"github.com/jmoiron/sqlx"
	"mscoin-common/msdb"
)

type TransactionImpl struct {
	db *sqlx.DB
}

func (t *TransactionImpl) Action(f func(conn msdb.DbConn) error) error {
	tx, err := t.db.BeginTxx(context.Background(), nil)
	if err != nil {
		return err
	}
	err = f(tx)
	if err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

func NewTransaction(db *sqlx.DB) *TransactionImpl {
	return &TransactionImpl{
		db: db,
	}
}
