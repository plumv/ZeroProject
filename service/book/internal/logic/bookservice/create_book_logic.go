package bookservicelogic

import (
	"context"

	"github.com/plumriver/zeroproject/internal/service/book/book"
	"github.com/plumriver/zeroproject/service/book/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreateBookLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCreateBookLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateBookLogic {
	return &CreateBookLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *CreateBookLogic) CreateBook(in *book.BookCreateReq) (*book.BookResp, error) {
	// todo: add your logic here and delete this line

	return &book.BookResp{}, nil
}
