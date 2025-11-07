package svc

import (
	"github.com/plumriver/zeroproject/internal/service/book/client/bookservice"
	"github.com/plumriver/zeroproject/service/boss/internal/config"
	"github.com/zeromicro/go-zero/zrpc"
)

type ServiceContext struct {
	Config config.Config
	// 注入bookservice服务
	BookRpc bookservice.BookService
}

func NewServiceContext(c config.Config) *ServiceContext {
	bookRpcClient := zrpc.MustNewClient(c.BookRpc)
	return &ServiceContext{
		Config: c,
		// 通过配置文件中的信息，创建RPC客户端并应用到指定客户端服务中BookService
		BookRpc: bookservice.NewBookService(bookRpcClient),
	}
}
