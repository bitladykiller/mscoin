package handler

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest"
)

// RegisterWebsocketRoutes keeps the websocket endpoint out of the generated
// `.api` boundary on purpose. The socket handshake is routed through the custom
// chain handler instead of a normal go-zero request handler.
func RegisterWebsocketRoutes(server *rest.Server) {
	server.AddRoutes([]rest.Route{
		{
			Method: http.MethodGet,
			Path:   "/socket.io",
		},
		{
			Method: http.MethodPost,
			Path:   "/socket.io",
		},
	})
}
