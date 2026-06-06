package handler

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"

	common "mscoin-common"
	"ucenter-api/internal/logic"
	"ucenter-api/internal/svc"
	"ucenter-api/internal/types"
)

func QueryWithdrawCoinHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.WithdrawReq
		l := logic.NewQueryWithdrawCoinLogic(r.Context(), svcCtx)
		resp, err := l.QueryWithdrawCoin(&req)
		result := common.NewResult().Deal(resp, err)
		httpx.OkJsonCtx(r.Context(), w, result)
	}
}
