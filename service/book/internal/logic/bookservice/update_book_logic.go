package bookservicelogic

import (
	"context"

	"github.com/plumriver/zeroproject/internal/service/book/book"
	"github.com/plumriver/zeroproject/service/book/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateBookLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUpdateBookLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateBookLogic {
	return &UpdateBookLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *UpdateBookLogic) UpdateBook(in *book.BookUpdateReq) (*book.BookResp, error) {
	// todo: add your logic here and delete this line

	return &book.BookResp{}, nil
}
