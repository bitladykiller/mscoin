package dao

import (
	"context"
	"exchange/internal/model"
	"github.com/jmoiron/sqlx"
	"mscoin-common/msdb"
)

type ExchangeOrderDao struct {
	db *msdb.MsDB
}

func (e *ExchangeOrderDao) UpdateOrderComplete(
	ctx context.Context,
	orderId string,
	tradedAmount float64,
	turnover float64,
	status int) error {
	_, err := e.db.Conn.ExecContext(ctx, "UPDATE exchange_order SET traded_amount=?, turnover=?, status=? WHERE order_id=? AND status=?", tradedAmount, turnover, status, orderId, model.Trading)
	return err
}

func (e *ExchangeOrderDao) FindOrderListBySymbol(ctx context.Context, symbol string, status int) (list []*model.ExchangeOrder, err error) {
	err = sqlx.SelectContext(ctx, e.db.Conn, &list, "SELECT * FROM exchange_order WHERE symbol=? AND status=?", symbol, status)
	return
}

func (e *ExchangeOrderDao) UpdateOrderStatusTrading(ctx context.Context, orderId string) error {
	_, err := e.db.Conn.ExecContext(ctx, "UPDATE exchange_order SET status=? WHERE order_id=?", model.Trading, orderId)
	return err
}

func (e *ExchangeOrderDao) UpdateStatusCancel(ctx context.Context, orderId string) error {
	_, err := e.db.Conn.ExecContext(ctx, "UPDATE exchange_order SET status=? WHERE order_id=?", model.Canceled, orderId)
	return err
}

func (e *ExchangeOrderDao) FindOrderByOrderId(ctx context.Context, orderId string) (order *model.ExchangeOrder, err error) {
	order = &model.ExchangeOrder{}
	err = sqlx.GetContext(ctx, e.db.Conn, order, "SELECT * FROM exchange_order WHERE order_id=? LIMIT 1", orderId)
	if msdb.IsNotFound(err) {
		return nil, nil
	}
	return
}

func (e *ExchangeOrderDao) Save(ctx context.Context, conn msdb.DbConn, order *model.ExchangeOrder) error {
	return msdb.Save(ctx, conn, "exchange_order", order)
}

func (e *ExchangeOrderDao) FindCurrentTradingCount(ctx context.Context, id int64, symbol string, direction int) (total int64, err error) {
	err = sqlx.GetContext(ctx, e.db.Conn, &total, "SELECT COUNT(*) FROM exchange_order WHERE symbol=? AND member_id=? AND direction=? AND status=?", symbol, id, direction, model.Trading)
	return
}

func (e *ExchangeOrderDao) FindOrderHistory(ctx context.Context, symbol string, page int64, size int64, memberId int64) (list []*model.ExchangeOrder, total int64, err error) {
	offset := (page - 1) * size
	err = sqlx.SelectContext(ctx, e.db.Conn, &list, "SELECT * FROM exchange_order WHERE symbol=? AND member_id=? LIMIT ? OFFSET ?", symbol, memberId, size, offset)
	if err != nil {
		return
	}
	err = sqlx.GetContext(ctx, e.db.Conn, &total, "SELECT COUNT(*) FROM exchange_order WHERE symbol=? AND member_id=?", symbol, memberId)
	return
}

func (e *ExchangeOrderDao) FindOrderCurrent(ctx context.Context, symbol string, page int64, size int64, memberId int64) (list []*model.ExchangeOrder, total int64, err error) {
	offset := (page - 1) * size
	err = sqlx.SelectContext(ctx, e.db.Conn, &list, "SELECT * FROM exchange_order WHERE symbol=? AND member_id=? AND status=? LIMIT ? OFFSET ?", symbol, memberId, model.Trading, size, offset)
	if err != nil {
		return
	}
	err = sqlx.GetContext(ctx, e.db.Conn, &total, "SELECT COUNT(*) FROM exchange_order WHERE symbol=? AND member_id=? AND status=?", symbol, memberId, model.Trading)
	return
}

func NewExchangeOrderDao(db *msdb.MsDB) *ExchangeOrderDao {
	return &ExchangeOrderDao{
		db: db,
	}
}
