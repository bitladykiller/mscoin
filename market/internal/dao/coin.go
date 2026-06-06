package dao

import (
	"context"
	"github.com/jmoiron/sqlx"
	"market/internal/model"
	"mscoin-common/msdb"
)

type CoinDao struct {
	db *msdb.MsDB
}

func (d *CoinDao) FindById(ctx context.Context, id int64) (*model.Coin, error) {
	coin := &model.Coin{}
	err := sqlx.GetContext(ctx, d.db.Conn, coin, "SELECT * FROM coin WHERE id=? LIMIT 1", id)
	if msdb.IsNotFound(err) {
		return nil, nil
	}
	return coin, err
}

func (d *CoinDao) FindAll(ctx context.Context) (list []*model.Coin, err error) {
	err = sqlx.SelectContext(ctx, d.db.Conn, &list, "SELECT * FROM coin")
	return
}

func (d *CoinDao) FindByUnit(ctx context.Context, unit string) (*model.Coin, error) {
	coin := &model.Coin{}
	err := sqlx.GetContext(ctx, d.db.Conn, coin, "SELECT * FROM coin WHERE unit=? LIMIT 1", unit)
	if msdb.IsNotFound(err) {
		return nil, nil
	}
	return coin, err
}

func NewCoinDao(db *msdb.MsDB) *CoinDao {
	return &CoinDao{
		db: db,
	}
}
