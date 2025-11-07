package bookservicelogic

import (
	"context"

	"github.com/plumriver/zeroproject/internal/service/base"
	"github.com/plumriver/zeroproject/internal/service/book/book"
	"github.com/plumriver/zeroproject/service/book/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetBookLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetBookLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetBookLogic {
	return &GetBookLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *GetBookLogic) GetBook(in *book.BookIdReq) (*book.BookResp, error) {
	// todo: add your logic here and delete this line

	return &book.BookResp{
		R: base.Success,
		Data: &book.Book{
			Id:      in.Id,
			Name:    "book",
			Auth:    "lc",
			Content: "asdasdasdasd",
		},
	}, nil
}
