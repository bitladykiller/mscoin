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

func SymbolThumbHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		req := &types.MarketReq{}
		req.Ip = tools.GetRemoteClientIp(r)

		l := logic.NewSymbolThumbLogic(r.Context(), svcCtx)
		resp, err := l.SymbolThumb(req)
		result := common.NewResult().Deal(resp, err)
		httpx.OkJsonCtx(r.Context(), w, result)
	}
}
