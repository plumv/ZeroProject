package bookservicelogic

import (
	"context"

	"github.com/plumriver/zeroproject/internal/service/book/book"
	"github.com/plumriver/zeroproject/service/book/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type PageBooksLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewPageBooksLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PageBooksLogic {
	return &PageBooksLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *PageBooksLogic) PageBooks(in *book.BookPageReq) (*book.BookPageResp, error) {
	// todo: add your logic here and delete this line

	return &book.BookPageResp{}, nil
}
