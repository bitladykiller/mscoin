package handler

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"

	"exchange-api/internal/logic"
	"exchange-api/internal/svc"
	"exchange-api/internal/types"
	common "mscoin-common"
	"mscoin-common/tools"
)

func AddHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.ExchangeReq
		if err := httpx.ParseForm(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		req.Ip = tools.GetRemoteClientIp(r)
		l := logic.NewAddLogic(r.Context(), svcCtx)
		resp, err := l.Add(&req)
		result := common.NewResult().Deal(resp, err)
		httpx.OkJsonCtx(r.Context(), w, result)
	}
}
