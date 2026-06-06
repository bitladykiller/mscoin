package logic

import (
	"context"

	"grpc-common/ucenter/types/asset"
	"mscoin-common/bc"
	"ucenter/internal/svc"
)

type ResetAddressLogic struct {
	assetLogicBase
}

func NewResetAddressLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ResetAddressLogic {
	return &ResetAddressLogic{
		assetLogicBase: newAssetLogicBase(ctx, svcCtx),
	}
}

func (l *ResetAddressLogic) ResetAddress(req *asset.AssetReq) (*asset.AssetResp, error) {
	memberWallet, err := l.memberWalletDomain.FindWalletByMemIdAndCoin(l.ctx, req.UserId, req.CoinName)
	if err != nil {
		return nil, err
	}
	if req.CoinName == "BTC" && memberWallet.Address == "" {
		wallet, err := bc.NewWallet()
		if err != nil {
			return nil, err
		}
		address := wallet.GetTestAddress()
		memberWallet.AddressPrivateKey = wallet.GetPriKey()
		memberWallet.Address = string(address)
		err = l.memberWalletDomain.UpdateAddress(l.ctx, memberWallet)
		if err != nil {
			return nil, err
		}
	}

	return &asset.AssetResp{}, nil
}
