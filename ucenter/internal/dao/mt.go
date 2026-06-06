package dao

import (
	"context"
	"github.com/jmoiron/sqlx"
	"mscoin-common/msdb"
	"mscoin-common/tools"
	"strings"
	"ucenter/internal/model"
)

type MemberTransactionDao struct {
	db *msdb.MsDB
}

func (d *MemberTransactionDao) Save(ctx context.Context, transaction *model.MemberTransaction) error {
	return msdb.Save(ctx, d.db.Conn, "member_transaction", transaction)
}

func (d *MemberTransactionDao) FindByAmountAndTime(
	ctx context.Context,
	address string,
	value float64,
	time int64) (mt *model.MemberTransaction, err error) {
	mt = &model.MemberTransaction{}
	err = sqlx.GetContext(ctx, d.db.Conn, mt, "SELECT * FROM member_transaction WHERE address=? AND amount=? AND create_time=? LIMIT 1", address, value, time)
	if msdb.IsNotFound(err) {
		return nil, nil
	}
	return
}

func (d *MemberTransactionDao) FindTransaction(
	ctx context.Context,
	pageNo int,
	pageSize int,
	memberId int64,
	startTime string,
	endTime string,
	symbol string,
	transactionType string) (list []*model.MemberTransaction, total int64, err error) {
	where := []string{"member_id=?"}
	args := []any{memberId}
	if transactionType != "" {
		where = append(where, "`type`=?")
		args = append(args, tools.ToInt64(transactionType))
	}
	if startTime != "" && endTime != "" {
		sTime := tools.ToMill(startTime)
		eTime := tools.ToMill(endTime)
		where = append(where, "create_time >= ? AND create_time <= ?")
		args = append(args, sTime, eTime)
	}
	if symbol != "" {
		where = append(where, "symbol=?")
		args = append(args, symbol)
	}
	whereSQL := strings.Join(where, " AND ")
	offset := (pageNo - 1) * pageSize
	countQuery := "SELECT COUNT(*) FROM member_transaction WHERE " + whereSQL
	if err = sqlx.GetContext(ctx, d.db.Conn, &total, countQuery, args...); err != nil {
		return
	}
	listQuery := "SELECT * FROM member_transaction WHERE " + whereSQL + " ORDER BY create_time DESC LIMIT ? OFFSET ?"
	args = append(args, pageSize, offset)
	err = sqlx.SelectContext(ctx, d.db.Conn, &list, listQuery, args...)
	return
}
func NewMemberTransactionDao(db *msdb.MsDB) *MemberTransactionDao {
	return &MemberTransactionDao{
		db: db,
	}
}
