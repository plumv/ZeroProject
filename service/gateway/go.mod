module github.com/plumriver/zeroproject/service/gateway

go 1.25

// 基于 protoDescriptor开发网关服务，推荐在生产环境上使用。
// 读取internal/service/pb/boss.proto并将描述信息输出到
// --include_imports ： 包含依赖的 proto 描述
// protoc --descriptor_set_out=service/gateway/descriptor/book.pb internal/service/pb/book.proto --include_imports


// 基于 grpcReflection开发网关服务，推荐在开发/测试环境上使用。
// grpc 反射模式只有 dev 和 test 环境支持