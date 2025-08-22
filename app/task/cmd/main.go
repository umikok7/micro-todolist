package main

import (
	"context"
	"fmt"
	"github.com/micro/go-micro/v2"
	"github.com/micro/go-micro/v2/registry"
	"micro-todoListV2/app/task/repository/db/dao"
	"micro-todoListV2/app/task/repository/mq"
	"micro-todoListV2/app/task/script"
	"micro-todoListV2/app/task/service"
	"micro-todoListV2/config"
	"micro-todoListV2/idl/pb"
)

func main() {
	config.Init()
	dao.InitDB()
	mq.InitRabbitMQ()
	loadScript()

	// etcd 注册
	etcdReg := registry.NewRegistry(registry.Addrs(fmt.Sprintf("%s:%s", config.EtcdHost, config.EtcdPort)))

	// new一个微服务实例
	microService := micro.NewService(
		micro.Name("rpcTaskService"),
		micro.Address(config.TaskServiceAddress),
		micro.Registry(etcdReg),
	)

	microService.Init()
	_ = pb.RegisterTaskServiceHandler(microService.Server(), service.GetTaskSrv())
	_ = microService.Run()

}

func loadScript() {
	ctx := context.Background()
	go script.TaskCreateSync(ctx)
}
