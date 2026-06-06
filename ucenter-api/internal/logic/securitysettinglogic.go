package logic

import (
	"context"

	"grpc-common/ucenter/types/member"
	"mscoin-common/tools"
	"ucenter-api/internal/svc"
	"ucenter-api/internal/types"
)

type SecuritySettingLogic struct {
	logicBase
}

func NewSecuritySettingLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SecuritySettingLogic {
	return &SecuritySettingLogic{
		logicBase: newLogicBase(ctx, svcCtx),
	}
}

func (l *SecuritySettingLogic) FindSecuritySetting(req *types.ApproveReq) (*types.MemberSecurity, error) {
	userID := l.ctx.Value("userId").(int64)
	memberRes, err := l.svcCtx.UCMemberRpc.FindMemberById(l.ctx, &member.MemberReq{MemberId: userID})
	if err != nil {
		return nil, err
	}

	ms := &types.MemberSecurity{}
	ms.Username = memberRes.Username
	ms.CreateTime = tools.ToTimeString(memberRes.RegistrationTime)
	ms.Id = memberRes.Id
	if memberRes.Email != "" {
		ms.EmailVerified = "true"
		ms.Email = memberRes.Email
	} else {
		ms.EmailVerified = "false"
	}
	if memberRes.JyPassword != "" {
		ms.FundsVerified = "true"
	} else {
		ms.FundsVerified = "false"
	}
	ms.LoginVerified = "true"
	if memberRes.MobilePhone != "" {
		ms.PhoneVerified = "true"
		ms.MobilePhone = memberRes.MobilePhone
	} else {
		ms.PhoneVerified = "false"
	}
	if memberRes.RealName != "" {
		ms.RealVerified = "true"
		ms.RealName = memberRes.RealName
	} else {
		ms.RealVerified = "false"
	}
	ms.IdCard = memberRes.IdNumber
	if memberRes.IdNumber != "" {
		ms.IdCard = memberRes.IdNumber[:2] + "********"
	}
	if memberRes.RealNameStatus == 1 {
		ms.RealAuditing = "true"
	} else {
		ms.RealAuditing = "false"
	}
	ms.Avatar = memberRes.Avatar
	if memberRes.Bank == "" && memberRes.AliNo == "" && memberRes.Wechat == "" {
		ms.AccountVerified = "false"
	} else {
		ms.AccountVerified = "true"
	}
	return ms, nil
}
