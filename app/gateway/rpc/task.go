package rpc

import (
	"context"
	"micro-todoListV2/idl/pb"
	"micro-todoListV2/pkg/e"
)

func CreateTask(ctx context.Context, req *pb.TaskRequest) (resp *pb.TaskDetailResponse, err error) {
	resp, err = TaskService.CreateTask(ctx, req) // 调用对应rpc方法，不需要传入第三个resp参数，原因是go-micro 框架在底层为你自动处理了 resp 参数。
	if err != nil || resp.Code != e.Success {
		resp.Code = e.Error
		return
	}
	return
}

func GetTasksList(ctx context.Context, req *pb.TaskRequest) (resp *pb.TaskListResponse, err error) {
	resp, err = TaskService.GetTasksList(ctx, req) // 调用对应rpc方法
	if err != nil || resp.Code != e.Success {
		resp.Code = e.Error
		return
	}
	return
}

func GetTask(ctx context.Context, req *pb.TaskRequest) (resp *pb.TaskDetailResponse, err error) {
	resp, err = TaskService.GetTask(ctx, req) // 调用对应rpc方法
	if err != nil || resp.Code != e.Success {
		resp.Code = e.Error
		return
	}
	return
}

func UpdateTask(ctx context.Context, req *pb.TaskRequest) (resp *pb.TaskDetailResponse, err error) {
	resp, err = TaskService.UpdateTask(ctx, req) // 调用对应rpc方法
	if err != nil || resp.Code != e.Success {
		resp.Code = e.Error
		return
	}
	return
}

func DeleteTask(ctx context.Context, req *pb.TaskRequest) (resp *pb.TaskDetailResponse, err error) {
	resp, err = TaskService.DeleteTask(ctx, req) // 调用对应rpc方法
	if err != nil || resp.Code != e.Success {
		resp.Code = e.Error
		return
	}
	return
}
