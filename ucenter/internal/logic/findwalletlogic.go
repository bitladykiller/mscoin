package logic

import (
	"context"

	"github.com/jinzhu/copier"

	"grpc-common/ucenter/types/asset"
	"ucenter/internal/svc"
)

type FindWalletLogic struct {
	assetLogicBase
}

func NewFindWalletLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FindWalletLogic {
	return &FindWalletLogic{
		assetLogicBase: newAssetLogicBase(ctx, svcCtx),
	}
}

func (l *FindWalletLogic) FindWallet(req *asset.AssetReq) (*asset.MemberWalletList, error) {
	memberWalletCoins, err := l.memberWalletDomain.FindWallet(l.ctx, req.UserId)
	if err != nil {
		return nil, err
	}

	var list []*asset.MemberWallet
	copier.Copy(&list, memberWalletCoins)
	return &asset.MemberWalletList{
		List: list,
	}, nil
}
