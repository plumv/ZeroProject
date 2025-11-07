package userservicelogic

import (
	"context"

	"github.com/plumriver/zeroproject/internal/service/boss/user"
	"github.com/plumriver/zeroproject/service/boss/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type DeleteUserLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewDeleteUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteUserLogic {
	return &DeleteUserLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *DeleteUserLogic) DeleteUser(in *user.UserIdReq) (*user.UserResp, error) {
	// todo: add your logic here and delete this line

	return &user.UserResp{}, nil
}
