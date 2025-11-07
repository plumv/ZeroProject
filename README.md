# 操作步骤

第一步：先创建proto文件

第二步：执行
 
注意事项：
--zrpc_out=./service/user/ 必须是--go_out=./service/user/pb的前缀
要先创建mod在执行生成命令--这样可以保证生成的代码中对于代码的引用不是相对引用的
如果proto文件中存在类似github.com/plumriver/zeroproject的模块定义，需要在生成命令前加上module=github.com/plumriver/zeroproject

// 跟路径下执行
protoc --go_out=module=github.com/plumriver/zeroproject:. --go-grpc_out=module=github.com/plumriver/zeroproject:. service/pb/base.proto
goctl rpc protoc service/pb/book.proto --go_out=./service/book/pb --go-grpc_out=./service/book/pb --zrpc_out=./service/book/ --style=go_zero --multiple
goctl rpc protoc service/pb/user.proto --go_out=./service/user/pb --go-grpc_out=./service/user/pb --zrpc_out=./service/user/ --style=go_zero --multiple

goctl api go --api internal/restful/api/boss.api --dir ./restful/boss --type-group
 生成swagger文档
goctl api swagger --api internal/restful/api/boss.api --dir ./doc/swagger/boss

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


