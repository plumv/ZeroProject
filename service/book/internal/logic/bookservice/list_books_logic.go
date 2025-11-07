package bookservicelogic

import (
	"context"

	"github.com/plumriver/zeroproject/internal/service/book/book"
	"github.com/plumriver/zeroproject/service/book/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListBooksLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListBooksLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListBooksLogic {
	return &ListBooksLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *ListBooksLogic) ListBooks(in *book.BookListReq) (*book.BookListResp, error) {
	// todo: add your logic here and delete this line

	return &book.BookListResp{}, nil
}
