package logic

import (
	"context"

	"grpc-common/ucenter/types/asset"
	"ucenter/internal/svc"
)

type GetAddressLogic struct {
	assetLogicBase
}

func NewGetAddressLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetAddressLogic {
	return &GetAddressLogic{
		assetLogicBase: newAssetLogicBase(ctx, svcCtx),
	}
}

func (l *GetAddressLogic) GetAddress(req *asset.AssetReq) (*asset.AddressList, error) {
	addressList, err := l.memberWalletDomain.GetAllAddress(l.ctx, req.CoinName)
	if err != nil {
		return nil, err
	}

	return &asset.AddressList{
		List: addressList,
	}, nil
}
