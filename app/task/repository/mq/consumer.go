package mq

import (
	"context"

	"github.com/streadway/amqp"
)

func ConsumerMessage(ctx context.Context, queueName string) (msg <-chan amqp.Delivery, err error) {
	ch, err := RabbitMq.Channel()
	if err != nil {
		panic(err)
	}
	q, _ := ch.QueueDeclare(queueName,
		true,
		false,
		false,
		false,
		nil)
	// 确保每个消费者在任何时候最多只有一条未被确认的消息，从而实现消费者之间的公平、高效的负载均衡，防止因消息处理速度不均而导致的任务积压。
	err = ch.Qos(1, 0, false)
	return ch.Consume(q.Name,
		"",
		false,
		false,
		false,
		false,
		nil)
}
