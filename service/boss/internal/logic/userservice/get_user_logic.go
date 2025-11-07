package userservicelogic

import (
	"context"

	"github.com/plumriver/zeroproject/internal/service/base"
	"github.com/plumriver/zeroproject/internal/service/book/client/bookservice"
	"github.com/plumriver/zeroproject/internal/service/boss/user"
	"github.com/plumriver/zeroproject/service/boss/internal/svc"
	"github.com/zeromicro/go-zero/core/logc"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetUserLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetUserLogic {
	return &GetUserLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *GetUserLogic) GetUser(in *user.UserIdReq) (*user.UserResp, error) {
	// todo: add your logic here and delete this line
	book, err := l.svcCtx.BookRpc.GetBook(context.Background(), &bookservice.BookIdReq{
		Id: in.Id,
	})
	if err != nil {
		logc.Errorf(l.ctx, "调用book服务错误:%s", err)
		return &user.UserResp{
			R: base.Error,
		}, nil
	}
	logc.Info(l.ctx, book)
	return &user.UserResp{
		R: base.Success,
		Data: &user.User{
			Id:    in.Id,
			Name:  "lc",
			Age:   18,
			Email: "sss@.email",
		},
	}, nil
}
