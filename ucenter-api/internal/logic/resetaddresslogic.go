package logic

import (
	"context"
	"time"

	"grpc-common/ucenter/types/asset"
	"ucenter-api/internal/svc"
	"ucenter-api/internal/types"
)

type ResetAddressLogic struct {
	logicBase
}

func NewResetAddressLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ResetAddressLogic {
	return &ResetAddressLogic{
		logicBase: newLogicBase(ctx, svcCtx),
	}
}

func (l *ResetAddressLogic) ResetAddress(req *types.AssetReq) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	userID := l.ctx.Value("userId").(int64)
	_, err := l.svcCtx.UCAssetRpc.ResetAddress(ctx, &asset.AssetReq{
		UserId:   userID,
		CoinName: req.Unit,
	})
	if err != nil {
		return "", err
	}
	return "", nil
}
