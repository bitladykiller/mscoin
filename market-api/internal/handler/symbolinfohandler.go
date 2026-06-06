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

func SymbolInfoHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.MarketReq
		if err := httpx.ParseForm(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		req.Ip = tools.GetRemoteClientIp(r)
		l := logic.NewSymbolInfoLogic(r.Context(), svcCtx)
		resp, err := l.SymbolInfo(req)
		result := common.NewResult().Deal(resp, err)
		httpx.OkJsonCtx(r.Context(), w, result)
	}
}
