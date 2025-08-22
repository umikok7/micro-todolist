package task

import (
	"context"
	"encoding/json"
	"log"
	"micro-todoListV2/app/task/repository/mq"
	"micro-todoListV2/app/task/service"
	"micro-todoListV2/consts"
	"micro-todoListV2/idl/pb"
)

type SyncTask struct {
}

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
