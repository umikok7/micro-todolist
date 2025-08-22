package mq

import (
	"fmt"
	"github.com/streadway/amqp"
	"micro-todoListV2/config"
)

var RabbitMq *amqp.Connection

func InitRabbitMQ() {
	connString := fmt.Sprintf("%s://%s:%s@%s:%s/", config.RabbitMQ,
		config.RabbitMQUser,
		config.RabbitMQPassWord,
		config.RabbitMQHost,
		config.RabbitMQPort)
	fmt.Println("InitRabbitMQ", connString)

	conn, err := amqp.Dial(connString)
	if err != nil {
		panic(err)
	}
	RabbitMq = conn
}
