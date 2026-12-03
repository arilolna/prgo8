// Package mq містить спільну топологію RabbitMQ для producer та worker.
package mq

import (
	"fmt"

	amqp "github.com/rabbitmq/amqp091-go"
)

const (
	URL           = "amqp://guest:guest@localhost:5672/"
	QueueName     = "video_tasks"
	DLXName       = "tasks_dlx"
	DLQName       = "video_tasks_dlq"
	DeadLetterKey = "dead_letter"
)

// DeclareTopology оголошує DLX, чергу помилок та основну чергу.
// Викликається і producer-ом, і worker-ом: аргументи черги мають збігатися,
// інакше RabbitMQ поверне PRECONDITION_FAILED.
func DeclareTopology(ch *amqp.Channel) (amqp.Queue, error) {
	if err := ch.ExchangeDeclare(DLXName, "direct", true, false, false, false, nil); err != nil {
		return amqp.Queue{}, fmt.Errorf("declare dlx: %w", err)
	}
	if _, err := ch.QueueDeclare(DLQName, true, false, false, false, nil); err != nil {
		return amqp.Queue{}, fmt.Errorf("declare dlq: %w", err)
	}
	if err := ch.QueueBind(DLQName, DeadLetterKey, DLXName, false, nil); err != nil {
		return amqp.Queue{}, fmt.Errorf("bind dlq: %w", err)
	}
	args := amqp.Table{
		"x-dead-letter-exchange":    DLXName,
		"x-dead-letter-routing-key": DeadLetterKey,
	}
	q, err := ch.QueueDeclare(QueueName, true, false, false, false, args)
	if err != nil {
		return amqp.Queue{}, fmt.Errorf("declare queue: %w", err)
	}
	return q, nil
}
