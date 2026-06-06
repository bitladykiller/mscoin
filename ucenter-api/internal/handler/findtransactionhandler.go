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

func FindTransactionHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.AssetReq
		if err := httpx.ParseForm(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		req.Ip = tools.GetRemoteClientIp(r)
		l := logic.NewFindTransactionLogic(r.Context(), svcCtx)
		resp, err := l.FindTransaction(&req)
		result := common.NewResult().Deal(resp, err)
		httpx.OkJsonCtx(r.Context(), w, result)
	}
}
