package handler

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"

	"market-api/internal/logic"
	"market-api/internal/svc"
	"market-api/internal/types"
	common "mscoin-common"
	"mscoin-common/tools"
)

func UsdRateHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.RateRequest
		if err := httpx.ParsePath(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		req.Ip = tools.GetRemoteClientIp(r)
		l := logic.NewUsdRateLogic(r.Context(), svcCtx)
		resp, err := l.UsdRate(&req)
		result := common.NewResult().Deal(resp.Rate, err)
		httpx.OkJsonCtx(r.Context(), w, result)
	}
}
