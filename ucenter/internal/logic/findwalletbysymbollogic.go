package logic

import (
	"context"

	"github.com/jinzhu/copier"

	"grpc-common/market/types/market"
	"grpc-common/ucenter/types/asset"
	"ucenter/internal/svc"
)

type FindWalletBySymbolLogic struct {
	assetLogicBase
}

func NewFindWalletBySymbolLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FindWalletBySymbolLogic {
	return &FindWalletBySymbolLogic{
		assetLogicBase: newAssetLogicBase(ctx, svcCtx),
	}
}

func (l *FindWalletBySymbolLogic) FindWalletBySymbol(req *asset.AssetReq) (*asset.MemberWallet, error) {
	coinInfo, err := l.svcCtx.MarketRpc.FindCoinInfo(l.ctx, &market.MarketReq{
		Unit: req.CoinName,
	})
	if err != nil {
		return nil, err
	}

	memberWalletCoin, err := l.memberWalletDomain.FindWalletBySymbol(l.ctx, req.UserId, req.CoinName, coinInfo)
	if err != nil {
		return nil, err
	}

	resp := &asset.MemberWallet{}
	copier.Copy(resp, memberWalletCoin)
	return resp, nil
}
