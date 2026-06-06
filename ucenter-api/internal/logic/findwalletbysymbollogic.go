package logic

import (
	"context"
	"time"

	"github.com/jinzhu/copier"

	"grpc-common/ucenter/types/asset"
	"ucenter-api/internal/svc"
	"ucenter-api/internal/types"
)

type FindWalletBySymbolLogic struct {
	logicBase
}

func NewFindWalletBySymbolLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FindWalletBySymbolLogic {
	return &FindWalletBySymbolLogic{
		logicBase: newLogicBase(ctx, svcCtx),
	}
}

func (l *FindWalletBySymbolLogic) FindWalletBySymbol(req *types.AssetReq) (*types.MemberWallet, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	userID := l.ctx.Value("userId").(int64)
	memberWallet, err := l.svcCtx.UCAssetRpc.FindWalletBySymbol(ctx, &asset.AssetReq{
		CoinName: req.CoinName,
		UserId:   userID,
	})
	if err != nil {
		return nil, err
	}

	resp := &types.MemberWallet{}
	if err := copier.Copy(resp, memberWallet); err != nil {
		return nil, err
	}
	return resp, nil
}
