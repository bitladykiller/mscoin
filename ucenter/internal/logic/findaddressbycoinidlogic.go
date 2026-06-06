package logic

import (
	"context"

	"github.com/jinzhu/copier"

	"grpc-common/ucenter/types/withdraw"
	"ucenter/internal/svc"
)

type FindAddressByCoinIdLogic struct {
	withdrawLogicBase
}

func NewFindAddressByCoinIdLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FindAddressByCoinIdLogic {
	return &FindAddressByCoinIdLogic{
		withdrawLogicBase: newWithdrawLogicBase(ctx, svcCtx),
	}
}

func (l *FindAddressByCoinIdLogic) FindAddressByCoinId(req *withdraw.WithdrawReq) (*withdraw.AddressSimpleList, error) {
	list, err := l.memberAddressDomain.FindAddressList(l.ctx, req.UserId, req.CoinId)
	if err != nil {
		return nil, err
	}

	var addressList []*withdraw.AddressSimple
	copier.Copy(&addressList, list)
	return &withdraw.AddressSimpleList{
		List: addressList,
	}, nil
}
