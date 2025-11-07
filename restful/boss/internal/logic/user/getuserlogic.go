// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package user

import (
	"context"

	"github.com/plumriver/zeroproject/internal/service/boss/user"
	"github.com/plumriver/zeroproject/restful/boss/internal/svc"
	"github.com/plumriver/zeroproject/restful/boss/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetUserLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetUserLogic {
	return &GetUserLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetUserLogic) GetUser(req *types.IdPathReq) (resp *types.UserResp, err error) {
	// todo: add your logic here and delete this line
	userResp, err := l.svcCtx.UserService.GetUser(l.ctx, &user.UserIdReq{
		Id: req.Id,
	})
	if err != nil {
		return &types.UserResp{
			R: types.Error,
		}, nil
	}
	if userResp.R.Code != types.Success.Code {
		return &types.UserResp{
			R: types.BaseResp{Code: userResp.R.Code, Msg: userResp.R.Msg},
		}, nil
	}
	u := userResp.Data
	return &types.UserResp{
		R: types.Success,
		Data: types.User{
			Id:    u.Id,
			Name:  u.Name,
			Age:   u.Age,
			Email: u.Email,
		},
	}, nil
}
