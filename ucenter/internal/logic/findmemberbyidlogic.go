package logic

import (
	"context"

	"github.com/jinzhu/copier"
	"github.com/zeromicro/go-zero/core/logx"

	"grpc-common/ucenter/types/member"
	"ucenter/internal/domain"
	"ucenter/internal/svc"
)

type FindMemberByIdLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
	memberDomain *domain.MemberDomain
}

func NewFindMemberByIdLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FindMemberByIdLogic {
	return &FindMemberByIdLogic{
		ctx:          ctx,
		svcCtx:       svcCtx,
		Logger:       logx.WithContext(ctx),
		memberDomain: domain.NewMemberDomain(svcCtx.Db),
	}
}

func (l *FindMemberByIdLogic) FindMemberById(req *member.MemberReq) (*member.MemberInfo, error) {
	mem, err := l.memberDomain.FindMemberById(l.ctx, req.MemberId)
	if err != nil {
		return nil, err
	}

	resp := &member.MemberInfo{}
	copier.Copy(resp, mem)
	return resp, nil
}
