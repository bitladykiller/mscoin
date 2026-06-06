package dao

import (
	"context"
	"github.com/jmoiron/sqlx"
	"market/internal/model"
	"mscoin-common/msdb"
)

type ExchangeCoinDao struct {
	db *msdb.MsDB
}

func (e *ExchangeCoinDao) FindBySymbol(ctx context.Context, symbol string) (*model.ExchangeCoin, error) {
	data := &model.ExchangeCoin{}
	err := sqlx.GetContext(ctx, e.db.Conn, data, "SELECT * FROM exchange_coin WHERE symbol=? LIMIT 1", symbol)
	if msdb.IsNotFound(err) {
		return nil, nil
	}
	return data, err
}

func (e *ExchangeCoinDao) FindVisible(ctx context.Context) (list []*model.ExchangeCoin, err error) {
	err = sqlx.SelectContext(ctx, e.db.Conn, &list, "SELECT * FROM exchange_coin WHERE visible=?", 1)
	return
}

func NewExchangeCoinDao(db *msdb.MsDB) *ExchangeCoinDao {
	return &ExchangeCoinDao{
		db: db,
	}
}
