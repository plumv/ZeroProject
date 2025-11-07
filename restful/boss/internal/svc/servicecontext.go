// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package svc

import (
	"github.com/plumriver/zeroproject/internal/service/boss/client/userservice"
	"github.com/plumriver/zeroproject/restful/boss/internal/config"
	"github.com/zeromicro/go-zero/zrpc"
)

type ServiceContext struct {
	Config      config.Config
	UserService userservice.UserService
}

func NewServiceContext(c config.Config) *ServiceContext {
	bossRpcClient := zrpc.MustNewClient(c.BossRpc)
	return &ServiceContext{
		Config:      c,
		UserService: userservice.NewUserService(bossRpcClient),
	}
}
