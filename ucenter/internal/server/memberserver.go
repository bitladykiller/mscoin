// Code scaffold aligned with the member.proto RPC contract.

package server

import (
	"context"

	"grpc-common/ucenter/types/member"
	"ucenter/internal/logic"
	"ucenter/internal/svc"
)

type MemberServer struct {
	svcCtx *svc.ServiceContext
	member.UnimplementedMemberServer
}

func NewMemberServer(svcCtx *svc.ServiceContext) *MemberServer {
	return &MemberServer{
		svcCtx: svcCtx,
	}
}

func (s *MemberServer) FindMemberById(ctx context.Context, in *member.MemberReq) (*member.MemberInfo, error) {
	l := logic.NewFindMemberByIdLogic(ctx, s.svcCtx)
	return l.FindMemberById(in)
}
