package dao

import (
	"context"
	"github.com/jmoiron/sqlx"
	"mscoin-common/msdb"
	"ucenter/internal/model"
)

type MemberAddressDao struct {
	db *msdb.MsDB
}

func (m *MemberAddressDao) FindByMemIdAndCoinId(ctx context.Context, memId int64, coinId int64) (list []*model.MemberAddress, err error) {
	err = sqlx.SelectContext(ctx, m.db.Conn, &list, "SELECT * FROM member_address WHERE member_id=? AND coin_id=?", memId, coinId)
	return
}

func NewMemberAddressDao(db *msdb.MsDB) *MemberAddressDao {
	return &MemberAddressDao{
		db: db,
	}
}
