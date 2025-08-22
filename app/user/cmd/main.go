package main

import (
	"fmt"
	"github.com/micro/go-micro/v2"
	"github.com/micro/go-micro/v2/registry"
	"micro-todoListV2/app/user/repository/db/dao"
	"micro-todoListV2/app/user/service"
	"micro-todoListV2/config"
	"micro-todoListV2/idl/pb"
)

func main() {
	config.Init()
	dao.InitDB()

	// etcd 注册
	etcdReg := registry.NewRegistry(registry.Addrs(fmt.Sprintf("%s:%s", config.EtcdHost, config.EtcdPort)))

	// new一个微服务实例
	microService := micro.NewService(
		micro.Name("rpcUserService"),
		micro.Address(config.UserServiceAddress),
		micro.Registry(etcdReg),
	)

	microService.Init()
	_ = pb.RegisterUserServiceHandler(microService.Server(), service.GetUserSrv())
	_ = microService.Run()

}
