package main

import (
	"fmt"
	"github.com/micro/go-micro/v2/registry"
	"github.com/micro/go-micro/v2/web"
	"micro-todoListV2/app/gateway/router"
	"micro-todoListV2/app/gateway/rpc"
	"micro-todoListV2/config"
	"time"
)

func main() {
	config.Init()
	rpc.InitRPC()
	// etcd 注册
	etcdReg := registry.NewRegistry(registry.Addrs(fmt.Sprintf("%s:%s", config.EtcdHost, config.EtcdPort)))

	// new一个微服务实例
	webService := web.NewService(
		web.Name("httpService"),
		web.Address("localhost:4000"),
		web.Registry(etcdReg),
		web.Handler(router.NewRouter()),
		web.RegisterTTL(time.Second*30),
		web.Metadata(map[string]string{"protocol": "http"}),
	)

	_ = webService.Init()
	_ = webService.Run()
}
