# 操作步骤

## http服务创建

第一步：在internal/restful/api目录下编写api文件

第二步：创建服务目录和mod

    在restful/下创建服务目录,例如boss目录
    在boss目录下执行 go mod init github.com/plumriver/zeroproject/restful/boss

第三步：在项目路径下执行以下命令 执行以下命令

    注意：一定要先创建服务命令和.mod文件在生成项目文件    

    生成项目文件
    goctl api go --api internal/restful/api/boss.api --dir ./restful/boss --type-group
    生成swagger文档
    goctl api swagger --api internal/restful/api/boss.api --dir ./doc/swagger/boss


## RPC服务创建

### base.proto的创建

第一步：在internal/service/pb目录下编写base.proto文件

    注意 option go_package = "github.com/plumriver/zeroproject/internal/service/base";

第二步：创建服务目录和mod

    在internal/service/下创建base服务目录
    在base目录下执行 go mod init github.com/plumriver/zeroproject/internal/service/base

第三步：在项目路径下执行以下命令 执行以下命令
    
    protoc --go_out=module=github.com/plumriver/zeroproject:. --go-grpc_out=module=github.com/plumriver/zeroproject:. internal/service/pb/base.proto

### 其他rpc服务创建

第一步：在internal/service/pb目录下编写proto文件

第二步：创建服务目录和mod

    在service/下创建服务目录,例如boss目录
    在boss目录下执行 go mod init github.com/plumriver/zeroproject/service/boss
    
第三步：在项目路径下执行以下命令 执行以下命令

    goctl rpc protoc internal/service/pb/boss.proto --go_out=./service/boss/pb --go-grpc_out=./service/boss/pb --zrpc_out=./service/boss/ --style=go_zero --multiple

    提示go: service/book/go.mod already exists时 需要在go.work中删除这个service/book定义即可

第四步：迁移客户端和pb文件

    在internal/service/下创建服务目录,例如boss目录
    在boss目录下执行 go mod init github.com/plumriver/zeroproject/internal/service/boss
    迁移目录service/boss下的文件到internal/service/boss/下 
        mv service/boss/pb/* internal/service/boss 
    迁移目录service/boos/client文件到internal/service/boss/下
        mv service/boss/client internal/service/boss 

第五步：调整依赖关系
    
    internal/service/boss/client目录下 替换所有文件内容中的github.com/plumriver/zeroproject/service/boss/pb/为github.com/plumriver/zeroproject/internal/service/boss/
    service/boss目录下 替换所有文件内容中的github.com/plumriver/zeroproject/service/boss/pb/为github.com/plumriver/zeroproject/internal/service/boss/
    internal/service/boss目录下 执行  go get github.com/zeromicro/go-zero/zrpc
    service/boss目录下 执行  go get github.com/zeromicro/go-zero/zrpc


## 其他服务依赖RPC服务

第一步：调整配置文件

```yaml
# 手动定义其他rpc服务的地址
BookRpc:
  Target: 127.0.0.1:9001
```

```go
package config
import "github.com/zeromicro/go-zero/zrpc"
type Config struct {
    // 添加与配置文件对应的配置
	BookRpc zrpc.RpcClientConf
}
```

第二步：上下文注册其他RPC服务

```go
package svc

import (
	"github.com/plumriver/zeroproject/internal/service/book/client/bookservice"
	"github.com/plumriver/zeroproject/service/user/internal/config"
	"github.com/zeromicro/go-zero/zrpc"
)

type ServiceContext struct {
	Config config.Config
	// 注入bookservice服务
	BookRpc bookservice.BookService
}

func NewServiceContext(c config.Config) *ServiceContext {
	return &ServiceContext{
		Config:  c,
		// 通过配置文件中的信息，创建RPC客户端并应用到指定客户端服务中BookService
		BookRpc: bookservice.NewBookService(zrpc.MustNewClient(c.BookRpc)),
	}
}

```

# 项目结构
.
├── consumer
├── go.mod
├── internal 工程内部可访问的公共模块
│   └── model
│   └── service rpc公共模块
│   │   └── pb proto文件目录
│   └── restful rpc公共模块
│       └── api api文件目录
├── job
├── pkg
├── restful HTTP 服务目录，下存放以服务为维度的微服务
├── script
└── service gRPC 服务目录，下存放以服务为维度的微服务

# 服务访问链路

对外 浏览器->gateway -> http服务 -> rpc服务 -> 业务逻辑

对内 A服务 -> B服务RPC客户端 -> BRPC服务 -> 业务逻辑


# 注意事项
--zrpc_out=./service/user/ 必须是--go_out=./service/user/pb的前缀
要先创建mod在执行生成命令--这样可以保证生成的代码中对于代码的引用不是相对引用的
如果proto文件中存在类似github.com/plumriver/zeroproject的模块定义，需要在生成命令前加上module=github.com/plumriver/zeroproject
