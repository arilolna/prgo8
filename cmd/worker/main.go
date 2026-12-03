// Worker — фоновий обробник черги з пулом горутин, ручним ACK та DLX.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	"media-pipeline/internal/mq"
	"media-pipeline/model"
)

func main() {
	url := flag.String("url", mq.URL, "AMQP URL")
	workers := flag.Int("workers", 3, "кількість горутин у пулі")
	prefetch := flag.Int("prefetch", 3, "QoS prefetch count")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log.Printf("[WORKER] Connecting to RabbitMQ at %s...", *url)
	conn, err := amqp.Dial(*url)
	if err != nil {
		log.Fatalf("[WORKER] dial: %v", err)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		log.Fatalf("[WORKER] channel: %v", err)
	}
	defer ch.Close()

	log.Println("[WORKER] Successfully connected. Declaring queues and DLX binding...")
	if _, err := mq.DeclareTopology(ch); err != nil {
		log.Fatalf("[WORKER] %v", err)
	}

	if err := ch.Qos(*prefetch, 0, false); err != nil {
		log.Fatalf("[WORKER] qos: %v", err)
	}

	const consumerTag = "video-worker"
	msgs, err := ch.Consume(mq.QueueName, consumerTag, false, false, false, false, nil) // autoAck = false
	if err != nil {
		log.Fatalf("[WORKER] consume: %v", err)
	}

	log.Printf("[WORKER] Starting Worker Pool with %d concurrent goroutines (QoS Prefetch=%d)...", *workers, *prefetch)

	var wg sync.WaitGroup
	for i := 1; i <= *workers; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			// Цикл завершується, коли канал доставки закрито
			// (після ch.Cancel або втрати з'єднання).
			for msg := range msgs {
				handle(id, msg)
			}
			log.Printf("[WORKER-%d] stopped", id)
		}(i)
	}

	// Graceful shutdown: перестаємо отримувати нові повідомлення
	// і чекаємо, поки активні горутини завершать поточні завдання.
	<-ctx.Done()
	log.Println("[WORKER] Shutdown signal received, waiting for active tasks...")
	if err := ch.Cancel(consumerTag, false); err != nil {
		log.Printf("[WORKER] cancel consumer: %v", err)
	}
	wg.Wait()
	log.Println("[WORKER] Shutdown complete")
}

func handle(id int, msg amqp.Delivery) {
	var task model.VideoTask
	if err := json.Unmarshal(msg.Body, &task); err != nil {
		log.Printf("[WORKER-%d] Received malformed payload", id)
		log.Printf("[WORKER-%d] [ERROR] Unmarshaling failed: %v -> Sending NACK (requeue=false) to DLX", id, err)
		_ = msg.Nack(false, false)
		return
	}

	log.Printf("[WORKER-%d] Received task ID=%s Filename=%q Res=%q", id, task.ID, task.Filename, task.Resolution)

	if err := task.Validate(); err != nil {
		log.Printf("[WORKER-%d] [ERROR] Invalid task ID=%s: %v -> Sending NACK (requeue=false) to DLX", id, task.ID, err)
		_ = msg.Nack(false, false)
		return
	}

	time.Sleep(1 * time.Second) // імітація ресурсомісткої обробки відео

	if err := msg.Ack(false); err != nil {
		log.Printf("[WORKER-%d] [ERROR] Ack failed for ID=%s: %v", id, task.ID, err)
		return
	}
	log.Printf("[WORKER-%d] [DONE] Task ID=%s processed successfully -> Sending ACK", id, task.ID)
}
