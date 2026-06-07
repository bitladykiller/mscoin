package logic

import (
	"context"
	"errors"
	"time"

	"github.com/zeromicro/go-zero/core/logx"

	"grpc-common/ucenter/types/register"
	"mscoin-common/tools"
	"ucenter/internal/svc"
)

type SendCodeLogic struct {
	registerLogicBase
}

func NewSendCodeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SendCodeLogic {
	return &SendCodeLogic{
		registerLogicBase: newRegisterLogicBase(ctx, svcCtx),
	}
}

func (l *SendCodeLogic) SendCode(req *register.CodeReq) (*register.NoRes, error) {
	code := tools.Rand4Num()
	go func() {
		logx.Info("调用短信平台发送验证码成功")
	}()
	logx.Infof("验证码为：%s \n", code)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	err := l.svcCtx.Cache.SetWithExpireCtx(ctx, RegisterCacheKey+req.Phone, code, 15*time.Minute)
	if err != nil {
		return nil, errors.New("验证码发送失败")
	}
	return &register.NoRes{}, nil
}
