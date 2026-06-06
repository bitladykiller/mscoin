package handler

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"

	common "mscoin-common"
	"ucenter-api/internal/logic"
	"ucenter-api/internal/svc"
)

func CheckLoginRoute(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := r.Header.Get("x-auth-token")
		l := logic.NewCheckLoginLogic(r.Context(), svcCtx)
		resp, err := l.CheckLogin(token)
		result := common.NewResult().Deal(resp, err)
		httpx.OkJsonCtx(r.Context(), w, result)
	}
}
