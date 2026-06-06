package middleware

import (
	"context"
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"

	common "mscoin-common"
	"mscoin-common/tools"
)

// AuthMiddleware keeps the existing x-auth-token contract but moves it to the
// standard go-zero middleware extension point instead of a hand-wired route
// group.
type AuthMiddleware struct {
	secret string
}

func NewAuthMiddleware(secret string) *AuthMiddleware {
	return &AuthMiddleware{
		secret: secret,
	}
}

func (m *AuthMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		result := common.NewResult()
		result.Fail(4000, "no login")

		token := r.Header.Get("x-auth-token")
		if token == "" {
			httpx.WriteJson(w, http.StatusOK, result)
			return
		}

		userID, err := tools.ParseToken(token, m.secret)
		if err != nil {
			httpx.WriteJson(w, http.StatusOK, result)
			return
		}

		ctx := context.WithValue(r.Context(), "userId", userID)
		next(w, r.WithContext(ctx))
	}
}
