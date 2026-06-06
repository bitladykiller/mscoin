package handler

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"

	common "mscoin-common"
	"ucenter-api/internal/logic"
	"ucenter-api/internal/svc"
	"ucenter-api/internal/types"
)

func SecuritySettingHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.ApproveReq
		l := logic.NewSecuritySettingLogic(r.Context(), svcCtx)
		resp, err := l.FindSecuritySetting(&req)
		result := common.NewResult().Deal(resp, err)
		httpx.OkJsonCtx(r.Context(), w, result)
	}
}
