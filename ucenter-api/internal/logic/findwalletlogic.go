package logic

import (
	"context"
	"time"

	"github.com/jinzhu/copier"

	"grpc-common/ucenter/types/asset"
	"ucenter-api/internal/svc"
	"ucenter-api/internal/types"
)

type FindWalletLogic struct {
	logicBase
}

func NewFindWalletLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FindWalletLogic {
	return &FindWalletLogic{
		logicBase: newLogicBase(ctx, svcCtx),
	}
}

func (l *FindWalletLogic) FindWallet(req *types.AssetReq) ([]*types.MemberWallet, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	userID := l.ctx.Value("userId").(int64)
	memberWalletResp, err := l.svcCtx.UCAssetRpc.FindWallet(ctx, &asset.AssetReq{
		UserId: userID,
	})
	if err != nil {
		return nil, err
	}

	var resp []*types.MemberWallet
	if err := copier.Copy(&resp, memberWalletResp.List); err != nil {
		return nil, err
	}
	return resp, nil
}
