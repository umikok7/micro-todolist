package rpc

import (
	"context"
	"errors"
	"micro-todoListV2/idl/pb"
	"micro-todoListV2/pkg/e"
)

func UserLogin(ctx context.Context, req *pb.UserRequest) (resp *pb.UserDetailResponse, err error) {
	resp, err = UserService.UserLogin(ctx, req) // 调用对应rpc方法
	if err != nil {
		return
	}
	if resp.Code != e.Success {
		err = errors.New(e.GetMsg(int(resp.Code)))
		return
	}
	return
}

func UserRegister(ctx context.Context, req *pb.UserRequest) (resp *pb.UserDetailResponse, err error) {
	resp, err = UserService.UserRegister(ctx, req)
	if err != nil {
		return
	}
	return
}
