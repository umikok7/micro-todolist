package router

import (
	"github.com/gin-gonic/gin"
	"micro-todoListV2/app/gateway/http"
	"micro-todoListV2/app/gateway/middleware"
)

func NewRouter() *gin.Engine {
	ginRouter := gin.Default()
	v1 := ginRouter.Group("api/v1")
	{
		v1.GET("ping", func(ctx *gin.Context) {
			ctx.JSON(200, "success")
		})
		v1.POST("user/register", http.UserRegisterHandler)
		v1.POST("user/login", http.UserLoginHandler)

		// 需要鉴权
		authed := v1.Group("/")
		authed.Use(middleware.JWT())
		{
			authed.POST("task", http.CreateTaskHandler)
			authed.POST("update_task", http.UpdateTaskHandler)
			authed.POST("delete_task", http.DeleteTaskHandler)
			authed.GET("list_task", http.ListTaskHandler)
			authed.GET("get_task", http.GetTaskHandler)
		}
	}

	return ginRouter
}
