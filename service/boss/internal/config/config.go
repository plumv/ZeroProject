package config

import "github.com/zeromicro/go-zero/zrpc"

type Config struct {
	zrpc.RpcServerConf
	// 添加与配置文件对应的配置
	BookRpc zrpc.RpcClientConf
}
