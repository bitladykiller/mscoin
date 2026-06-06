package handler

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"

	common "mscoin-common"
	"mscoin-common/tools"
	"ucenter-api/internal/logic"
	"ucenter-api/internal/svc"
	"ucenter-api/internal/types"
)

func FindWalletHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		req := types.AssetReq{}
		req.Ip = tools.GetRemoteClientIp(r)

		l := logic.NewFindWalletLogic(r.Context(), svcCtx)
		resp, err := l.FindWallet(&req)
		result := common.NewResult().Deal(resp, err)
		httpx.OkJsonCtx(r.Context(), w, result)
	}
}
