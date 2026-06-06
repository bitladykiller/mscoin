package dao

import (
	"context"
	"github.com/jmoiron/sqlx"
	"mscoin-common/msdb"
	"ucenter/internal/model"
)

type MemberWalletDao struct {
	db *msdb.MsDB
}

func (m *MemberWalletDao) FindByIdAndCoinId(ctx context.Context, memId int64, coinId int64) (mw *model.MemberWallet, err error) {
	mw = &model.MemberWallet{}
	err = sqlx.GetContext(ctx, m.db.Conn, mw, "SELECT * FROM member_wallet WHERE member_id=? AND coin_id=? LIMIT 1", memId, coinId)
	if msdb.IsNotFound(err) {
		return nil, nil
	}
	return
}

func (m *MemberWalletDao) FindByAddress(ctx context.Context, address string) (mw *model.MemberWallet, err error) {
	mw = &model.MemberWallet{}
	err = sqlx.GetContext(ctx, m.db.Conn, mw, "SELECT * FROM member_wallet WHERE address=? LIMIT 1", address)
	if msdb.IsNotFound(err) {
		return nil, nil
	}
	return
}

func (m *MemberWalletDao) FindAllAddress(ctx context.Context, coinName string) (list []string, err error) {
	err = sqlx.SelectContext(ctx, m.db.Conn, &list, "SELECT address FROM member_wallet WHERE coin_name=?", coinName)
	return
}

func (m *MemberWalletDao) UpdateAddress(ctx context.Context, wallet *model.MemberWallet) error {
	_, err := m.db.Conn.ExecContext(ctx, "UPDATE member_wallet SET address=?, address_private_key=? WHERE id=?", wallet.Address, wallet.AddressPrivateKey, wallet.Id)
	return err
}

func (m *MemberWalletDao) FindByMemberId(ctx context.Context, memId int64) (list []*model.MemberWallet, err error) {
	err = sqlx.SelectContext(ctx, m.db.Conn, &list, "SELECT * FROM member_wallet WHERE member_id=?", memId)
	return
}

func (m *MemberWalletDao) UpdateWallet(ctx context.Context, conn msdb.DbConn, id int64, balance float64, frozenBalance float64) error {
	_, err := conn.ExecContext(ctx, "UPDATE member_wallet SET balance=?, frozen_balance=? WHERE id=?", balance, frozenBalance, id)
	return err
}

func (m *MemberWalletDao) UpdateFreeze(ctx context.Context, conn msdb.DbConn, memberId int64, symbol string, money float64) error {
	_, err := conn.ExecContext(ctx, "UPDATE member_wallet SET balance=balance-?, frozen_balance=frozen_balance+? WHERE member_id=? AND coin_name=?", money, money, memberId, symbol)
	return err
}

func (m *MemberWalletDao) Save(ctx context.Context, mw *model.MemberWallet) error {
	return msdb.Save(ctx, m.db.Conn, "member_wallet", mw)
}

func (m *MemberWalletDao) FindByIdAndCoinName(ctx context.Context, memId int64, coinName string) (mw *model.MemberWallet, err error) {
	mw = &model.MemberWallet{}
	err = sqlx.GetContext(ctx, m.db.Conn, mw, "SELECT * FROM member_wallet WHERE member_id=? AND coin_name=? LIMIT 1", memId, coinName)
	if msdb.IsNotFound(err) {
		return nil, nil
	}
	return
}

func NewMemberWalletDao(db *msdb.MsDB) *MemberWalletDao {
	return &MemberWalletDao{
		db: db,
	}
}
