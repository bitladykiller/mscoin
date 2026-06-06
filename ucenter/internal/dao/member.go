package dao

import (
	"context"
	"github.com/jmoiron/sqlx"
	"mscoin-common/msdb"
	"ucenter/internal/model"
)

type MemberDao struct {
	db *msdb.MsDB
}

func (m *MemberDao) FindMemberById(ctx context.Context, memberId int64) (mem *model.Member, err error) {
	mem = &model.Member{}
	err = sqlx.GetContext(ctx, m.db.Conn, mem, "SELECT * FROM member WHERE id=? LIMIT 1", memberId)
	if msdb.IsNotFound(err) {
		return nil, nil
	}
	return
}

func (m *MemberDao) UpdateLoginCount(ctx context.Context, id int64, step int) error {
	_, err := m.db.Conn.ExecContext(ctx, "UPDATE member SET login_count = login_count + ? WHERE id = ?", step, id)
	return err
}

func (m *MemberDao) Save(ctx context.Context, mem *model.Member) error {
	return msdb.Save(ctx, m.db.Conn, "member", mem)
}

func (m *MemberDao) FindByPhone(ctx context.Context, phone string) (mem *model.Member, err error) {
	mem = &model.Member{}
	err = sqlx.GetContext(ctx, m.db.Conn, mem, "SELECT * FROM member WHERE mobile_phone=? LIMIT 1", phone)
	if msdb.IsNotFound(err) {
		return nil, nil
	}
	return mem, err
}

func NewMemberDao(db *msdb.MsDB) *MemberDao {
	return &MemberDao{
		db: db,
	}
}
