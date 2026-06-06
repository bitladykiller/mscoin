package logic

import (
	"context"

	"github.com/jinzhu/copier"

	"grpc-common/ucenter/types/asset"
	"ucenter/internal/svc"
)

type FindTransactionLogic struct {
	assetLogicBase
}

func NewFindTransactionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FindTransactionLogic {
	return &FindTransactionLogic{
		assetLogicBase: newAssetLogicBase(ctx, svcCtx),
	}
}

func (l *FindTransactionLogic) FindTransaction(req *asset.AssetReq) (*asset.MemberTransactionList, error) {
	memberTransactionVos, total, err := l.memberTransactionDomain.FindTransaction(
		l.ctx,
		req.UserId,
		req.PageNo,
		req.PageSize,
		req.Symbol,
		req.StartTime,
		req.EndTime,
		req.Type,
	)
	if err != nil {
		return nil, err
	}

	var list []*asset.MemberTransaction
	copier.Copy(&list, memberTransactionVos)
	return &asset.MemberTransactionList{
		List:  list,
		Total: total,
	}, nil
}
