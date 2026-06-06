package logic

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"grpc-common/ucenter/types/withdraw"
	"mscoin-common/msdb"
	"mscoin-common/op"
	"ucenter/internal/database"
	"ucenter/internal/model"
	"ucenter/internal/svc"
)

type WithdrawCodeLogic struct {
	withdrawLogicBase
}

func NewWithdrawCodeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *WithdrawCodeLogic {
	return &WithdrawCodeLogic{
		withdrawLogicBase: newWithdrawLogicBase(ctx, svcCtx),
	}
}

func (l *WithdrawCodeLogic) WithdrawCode(req *withdraw.WithdrawReq) (*withdraw.NoRes, error) {
	member, err := l.memberDomain.FindMemberById(l.ctx, req.UserId)
	if err != nil {
		return nil, err
	}

	var redisCode string
	err = l.svcCtx.Cache.GetCtx(l.ctx, "WITHDRAW::"+member.MobilePhone, &redisCode)
	if err != nil {
		return nil, err
	}
	if req.Code != redisCode {
		return nil, errors.New("验证码不正确")
	}
	if member.JyPassword != req.JyPassword {
		return nil, errors.New("交易密码不正确")
	}

	memberWallet, err := l.memberWalletDomain.FindWalletByMemIdAndCoin(l.ctx, req.UserId, req.Unit)
	if err != nil {
		return nil, err
	}
	if memberWallet == nil {
		return nil, errors.New("钱包不存在")
	}
	if memberWallet.Balance < req.Amount {
		return nil, errors.New("余额不足")
	}

	err = l.transaction.Action(func(conn msdb.DbConn) error {
		err2 := l.memberWalletDomain.Freeze(l.ctx, conn, req.UserId, req.Amount, req.Unit)
		if err2 != nil {
			return err2
		}

		wr := &model.WithdrawRecord{}
		wr.CoinId = memberWallet.CoinId
		wr.Address = req.Address
		wr.Fee = req.Fee
		wr.TotalAmount = req.Amount
		wr.ArrivedAmount = op.SubFloor(req.Amount, req.Fee, 10)
		wr.Remark = ""
		wr.CanAutoWithdraw = 0
		wr.IsAuto = 0
		wr.Status = 0
		wr.CreateTime = time.Now().UnixMilli()
		wr.DealTime = 0
		wr.MemberId = req.UserId
		wr.TransactionNumber = ""
		err := l.withdrawDomain.SaveRecord(l.ctx, wr)
		if err != nil {
			return err
		}

		marshal, _ := json.Marshal(wr)
		data := database.KafkaData{
			Topic: "withdraw",
			Data:  marshal,
			Key:   []byte(fmt.Sprintf("%d", req.UserId)),
		}
		for i := 0; i < 3; i++ {
			err = l.svcCtx.KafkaCli.SendSync(data)
			if err != nil {
				time.Sleep(150 * time.Millisecond)
				continue
			}
			break
		}
		if err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return &withdraw.NoRes{}, nil
}
