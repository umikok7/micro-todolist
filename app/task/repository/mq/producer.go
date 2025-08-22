package mq

import (
	"fmt"
	"github.com/streadway/amqp"
	"micro-todoListV2/consts"
)

func SendMessage2MQ(body []byte) (err error) {
	ch, err := RabbitMq.Channel()
	if err != nil {
		return
	}
	q, _ := ch.QueueDeclare(consts.RabbitMqTaskQueue,
		true,
		false,
		false,
		false,
		nil)
	err = ch.Publish("",
		q.Name,
		false,
		false,
		amqp.Publishing{
			DeliveryMode: amqp.Persistent,
			ContentType:  "application/json",
			Body:         body, // 发送的消息
		})
	if err != nil {
		return
	}
	fmt.Println("发送MQ成功")
	return
}
