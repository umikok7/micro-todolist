# micro-todoList

go+micro+rabbitMQ实现的简易备忘录系统

# 值得一看的实现

## JWT鉴权

```go
// JWT token验证中间件
func JWT() gin.HandlerFunc {
	return func(c *gin.Context) {
		var code uint32

		code = http.StatusOK
		token := c.GetHeader("Authorization")
		if token == "" {
			code = http.StatusNotFound
			c.JSON(http.StatusOK, gin.H{
				"code": code,
				"msg":  "鉴权失败",
			})
			return
		}
		claims, err := jwt.ParseToken(token)
		if err != nil {
			code = http.StatusUnauthorized
			c.JSON(http.StatusOK, gin.H{
				"code": code,
				"msg":  "鉴权失败",
			})
			c.Abort()
			return
		}

		if time.Now().Unix() > claims.ExpiresAt {
			code = http.StatusUnauthorized
			c.JSON(http.StatusOK, gin.H{
				"code": code,
				"msg":  "权限过期，请重新登陆",
			})
			c.Abort()
			return
		}
		// 鉴权通过的话会从claims中解析出id，并且将其注入Context中
		c.Request = c.Request.WithContext(ctl.NewContext(c.Request.Context(), &ctl.UserInfo{
			Id: claims.Id,
		}))
		c.Next()
	}
}
```

此处关键在于鉴权通过后将id注入到`context`中，以便于后续业务处理的时候方便的拿出id。

## rabbitMQ初体验
该项目中使用的是简单的`hello world`模型
```go
func (s *SyncTask) RunTaskService(ctx context.Context) (err error) {
	rabbitMqQueue := consts.RabbitMqTaskQueue
	msgs, err := mq.ConsumerMessage(ctx, rabbitMqQueue)
	if err != nil {
		return
	}
	var forever chan struct{} // struct{}是一个空结构体，不占用内存空间，更适合于这种场景
	go func() {
		for d := range msgs {

			defer func() {
				if r := recover(); r != nil {
					log.Printf("消费者goroutine panic: %v", r)
					_ = d.Ack(false) // go程崩了也要ack
				}
			}()

			// 落库
			req := new(pb.TaskRequest)
			err = json.Unmarshal(d.Body, req)
			if err != nil {
				log.Printf("反序列化消息失败: %v, 原始消息: %s", err, string(d.Body))
				_ = d.Ack(false) // 错误情况也要ack
				continue         // 继续处理下一条消息
			}
			err = service.TaskMQ2DB(ctx, req) // 具体落库操作
			if err != nil {
				log.Printf("任务落库失败: %v", err)
				_ = d.Ack(false) // 错误情况也得ack
				continue
			}
			_ = d.Ack(false) // 成功情况也记得ack，避免数据积压
		}
	}()
	<-forever // 对forever进行读操作，阻塞主go程保证RunTaskService函数永远不会退出

	return nil
}
```

此处关键在于`ack`的设置以及`<-forever`阻塞主go程保证消费者持续在线。

# TODO
前端界面

