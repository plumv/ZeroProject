package userservicelogic

import (
	"context"

	"github.com/plumriver/zeroproject/internal/service/boss/user"
	"github.com/plumriver/zeroproject/service/boss/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type PageUsersLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewPageUsersLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PageUsersLogic {
	return &PageUsersLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *PageUsersLogic) PageUsers(in *user.UserPageReq) (*user.UserPageResp, error) {
	// todo: add your logic here and delete this line

	return &user.UserPageResp{}, nil
}
