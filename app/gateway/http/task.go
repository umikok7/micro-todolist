package http

import (
	"github.com/gin-gonic/gin"
	"micro-todoListV2/app/gateway/rpc"
	"micro-todoListV2/idl/pb"
	"micro-todoListV2/pkg/ctl"
	"net/http"
)

func CreateTaskHandler(ctx *gin.Context) {
	var req pb.TaskRequest
	if err := ctx.ShouldBind(&req); err != nil {
		ctx.JSON(http.StatusOK, ctl.RespError(ctx, err, "CreateTaskHandler-ShouldBind"))
		return
	}
	userInfo, err := ctl.GetUserInfo(ctx.Request.Context())
	if err != nil {
		ctx.JSON(http.StatusOK, ctl.RespError(ctx, err, "CreateTaskHandler-GetUserInfo"))
		return
	}
	req.Uid = uint64(userInfo.Id)
	taskRes, err := rpc.CreateTask(ctx, &req)
	if err != nil {
		ctx.JSON(http.StatusOK, ctl.RespError(ctx, err, "CreateTaskHandler-rpc-CreateTask"))
		return
	}
	ctx.JSON(http.StatusOK, ctl.RespSuccess(ctx, taskRes))
}

func UpdateTaskHandler(ctx *gin.Context) {
	var req pb.TaskRequest
	if err := ctx.ShouldBind(&req); err != nil {
		ctx.JSON(http.StatusOK, ctl.RespError(ctx, err, "CreateTaskHandler-ShouldBind"))
		return
	}
	userInfo, err := ctl.GetUserInfo(ctx.Request.Context())
	if err != nil {
		ctx.JSON(http.StatusOK, ctl.RespError(ctx, err, "CreateTaskHandler-GetUserInfo"))
		return
	}
	req.Uid = uint64(userInfo.Id)
	taskRes, err := rpc.UpdateTask(ctx, &req)
	if err != nil {
		ctx.JSON(http.StatusOK, ctl.RespError(ctx, err, "CreateTaskHandler-rpc-UpdateTask"))
		return
	}
	ctx.JSON(http.StatusOK, ctl.RespSuccess(ctx, taskRes))
}

func DeleteTaskHandler(ctx *gin.Context) {
	var req pb.TaskRequest
	if err := ctx.ShouldBind(&req); err != nil {
		ctx.JSON(http.StatusOK, ctl.RespError(ctx, err, "CreateTaskHandler-ShouldBind"))
		return
	}
	userInfo, err := ctl.GetUserInfo(ctx.Request.Context())
	if err != nil {
		ctx.JSON(http.StatusOK, ctl.RespError(ctx, err, "CreateTaskHandler-GetUserInfo"))
		return
	}
	req.Uid = uint64(userInfo.Id)
	taskRes, err := rpc.DeleteTask(ctx, &req)
	if err != nil {
		ctx.JSON(http.StatusOK, ctl.RespError(ctx, err, "CreateTaskHandler-rpc-DeleteTask"))
		return
	}
	ctx.JSON(http.StatusOK, ctl.RespSuccess(ctx, taskRes))
}

func ListTaskHandler(ctx *gin.Context) {
	var req pb.TaskRequest
	if err := ctx.ShouldBind(&req); err != nil {
		ctx.JSON(http.StatusOK, ctl.RespError(ctx, err, "CreateTaskHandler-ShouldBind"))
		return
	}
	userInfo, err := ctl.GetUserInfo(ctx.Request.Context())
	if err != nil {
		ctx.JSON(http.StatusOK, ctl.RespError(ctx, err, "CreateTaskHandler-GetUserInfo"))
		return
	}
	req.Uid = uint64(userInfo.Id)
	taskRes, err := rpc.GetTasksList(ctx, &req)
	if err != nil {
		ctx.JSON(http.StatusOK, ctl.RespError(ctx, err, "CreateTaskHandler-rpc-GetTasksList"))
		return
	}
	ctx.JSON(http.StatusOK, ctl.RespSuccess(ctx, taskRes))
}

func GetTaskHandler(ctx *gin.Context) {
	var req pb.TaskRequest
	if err := ctx.ShouldBind(&req); err != nil {
		ctx.JSON(http.StatusOK, ctl.RespError(ctx, err, "CreateTaskHandler-ShouldBind"))
		return
	}
	userInfo, err := ctl.GetUserInfo(ctx.Request.Context())
	if err != nil {
		ctx.JSON(http.StatusOK, ctl.RespError(ctx, err, "CreateTaskHandler-GetUserInfo"))
		return
	}
	req.Uid = uint64(userInfo.Id)
	taskRes, err := rpc.GetTask(ctx, &req)
	if err != nil {
		ctx.JSON(http.StatusOK, ctl.RespError(ctx, err, "CreateTaskHandler-rpc-GetTask"))
		return
	}
	ctx.JSON(http.StatusOK, ctl.RespSuccess(ctx, taskRes))
}
