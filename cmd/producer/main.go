// Producer публікує завдання VideoTask у чергу video_tasks.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"log"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	"media-pipeline/internal/mq"
	"media-pipeline/model"
)

func main() {
	count := flag.Int("n", 1, "кількість коректних завдань")
	filename := flag.String("file", "keynote.mp4", "назва вхідного файлу")
	res := flag.String("res", "1080p", "цільова роздільна здатність")
	bad := flag.Bool("bad", false, "додатково надіслати пошкоджений JSON")
	badRes := flag.Bool("bad-res", false, "додатково надіслати завдання з непідтримуваною роздільною здатністю")
	url := flag.String("url", mq.URL, "AMQP URL")
	flag.Parse()

	conn, err := amqp.Dial(*url)
	if err != nil {
		log.Fatalf("[PRODUCER] dial: %v", err)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		log.Fatalf("[PRODUCER] channel: %v", err)
	}
	defer ch.Close()

	if _, err := mq.DeclareTopology(ch); err != nil {
		log.Fatalf("[PRODUCER] %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	publish := func(body []byte) error {
		return ch.PublishWithContext(ctx, "", mq.QueueName, false, false, amqp.Publishing{
			ContentType:  "application/json",
			DeliveryMode: amqp.Persistent,
			Timestamp:    time.Now(),
			Body:         body,
		})
	}

	for i := 0; i < *count; i++ {
		t := model.NewVideoTask(*filename, *res)
		body, _ := json.Marshal(t)
		if err := publish(body); err != nil {
			log.Fatalf("[PRODUCER] publish: %v", err)
		}
		log.Printf("[PRODUCER] Published task ID=%s Filename=%q Res=%q", t.ID, t.Filename, t.Resolution)
	}

	if *badRes {
		t := model.NewVideoTask("weird.mov", "9999p")
		body, _ := json.Marshal(t)
		if err := publish(body); err != nil {
			log.Fatalf("[PRODUCER] publish: %v", err)
		}
		log.Printf("[PRODUCER] Published task with unsupported resolution ID=%s", t.ID)
	}

	if *bad {
		if err := publish([]byte(`{"id":"bad-task-payload","filename":`)); err != nil {
			log.Fatalf("[PRODUCER] publish: %v", err)
		}
		log.Println("[PRODUCER] Published malformed payload")
	}
}
