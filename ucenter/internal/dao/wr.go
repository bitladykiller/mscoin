package dao

import (
	"context"
	"github.com/jmoiron/sqlx"
	"mscoin-common/msdb"
	"ucenter/internal/model"
)

type WithdrawRecordDao struct {
	db *msdb.MsDB
}

func (m *WithdrawRecordDao) FindByUserId(ctx context.Context, userId int64, page int64, pageSize int64) (list []*model.WithdrawRecord, total int64, err error) {
	offset := (page - 1) * pageSize
	err = sqlx.SelectContext(ctx, m.db.Conn, &list, "SELECT * FROM withdraw_record WHERE member_id=? LIMIT ? OFFSET ?", userId, pageSize, offset)
	if err != nil {
		return
	}
	err = sqlx.GetContext(ctx, m.db.Conn, &total, "SELECT COUNT(*) FROM withdraw_record WHERE member_id=?", userId)
	return
}

func (m *WithdrawRecordDao) UpdateSuccess(ctx context.Context, record model.WithdrawRecord) error {
	_, err := m.db.Conn.ExecContext(ctx, "UPDATE withdraw_record SET transaction_number=?, status=?, deal_time=? WHERE id=?", record.TransactionNumber, record.Status, record.DealTime, record.Id)
	return err
}

func (m *WithdrawRecordDao) Save(ctx context.Context, record *model.WithdrawRecord) error {
	return msdb.Save(ctx, m.db.Conn, "withdraw_record", record)
}

func NewWithdrawRecordDao(db *msdb.MsDB) *WithdrawRecordDao {
	return &WithdrawRecordDao{
		db: db,
	}
}
