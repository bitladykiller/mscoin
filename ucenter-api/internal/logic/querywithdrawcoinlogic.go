package logic

import (
	"context"

	"github.com/jinzhu/copier"

	"grpc-common/market/types/market"
	"grpc-common/ucenter/types/asset"
	"grpc-common/ucenter/types/withdraw"
	"ucenter-api/internal/svc"
	"ucenter-api/internal/types"
)

type QueryWithdrawCoinLogic struct {
	logicBase
}

func NewQueryWithdrawCoinLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryWithdrawCoinLogic {
	return &QueryWithdrawCoinLogic{
		logicBase: newLogicBase(ctx, svcCtx),
	}
}

func (l *QueryWithdrawCoinLogic) QueryWithdrawCoin(req *types.WithdrawReq) ([]*types.WithdrawWalletInfo, error) {
	userID := l.ctx.Value("userId").(int64)

	coinList, err := l.svcCtx.MarketRpc.FindAllCoin(l.ctx, &market.MarketReq{})
	if err != nil {
		return nil, err
	}
	coinMap := make(map[string]*market.Coin)
	for _, v := range coinList.List {
		coinMap[v.Unit] = v
	}

	walletList, err := l.svcCtx.UCAssetRpc.FindWallet(l.ctx, &asset.AssetReq{
		UserId: userID,
	})
	if err != nil {
		return nil, err
	}

	wwList := make([]*types.WithdrawWalletInfo, len(walletList.List))
	for i, wallet := range walletList.List {
		var ww types.WithdrawWalletInfo
		coin := coinMap[wallet.Coin.Unit]
		ww.Balance = wallet.Balance
		ww.WithdrawScale = int(coin.WithdrawScale)
		ww.MaxTxFee = coin.MaxTxFee
		ww.MinTxFee = coin.MinTxFee
		ww.MaxAmount = coin.MaxWithdrawAmount
		ww.MinAmount = coin.MinWithdrawAmount
		ww.Name = coin.GetName()
		ww.NameCn = coin.NameCn
		ww.Threshold = coin.WithdrawThreshold
		ww.Unit = coin.Unit
		ww.AccountType = int(coin.AccountType)
		if coin.CanAutoWithdraw == 0 {
			ww.CanAutoWithdraw = "true"
		} else {
			ww.CanAutoWithdraw = "false"
		}

		addressSimpleList, err := l.svcCtx.UCWithdrawRpc.FindAddressByCoinId(l.ctx, &withdraw.WithdrawReq{
			UserId: userID,
			CoinId: int64(coin.Id),
		})
		if err != nil {
			return nil, err
		}

		var addressList []types.AddressSimple
		copier.Copy(&addressList, addressSimpleList.List)
		ww.Addresses = addressList
		wwList[i] = &ww
	}

	return wwList, nil
}
