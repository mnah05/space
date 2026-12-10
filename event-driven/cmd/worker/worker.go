package main

import (
	"context"
	"encoding/json"
	"log"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/IBM/sarama"

		"github.com/mnah05/space/event-driven/internal/models"
)

// groupID identifies this consumer group in Kafka. Offsets are committed under
// it, so restarts resume where the group left off instead of replaying the
// whole topic. Change it only if you intend to start from scratch.
const groupID = "comments-worker"

// CommentHandler processes messages from the comments topic. A fresh instance
// is reused across rebalances, so all mutable state lives behind a mutex.
type CommentHandler struct {
	mu       sync.Mutex
	msgCount int
}

func (h *CommentHandler) Setup(sarama.ConsumerGroupSession) error { return nil }
func (h *CommentHandler) Cleanup(sarama.ConsumerGroupSession) error {
	return nil
}

func (h *CommentHandler) ConsumeClaim(sess sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	for msg := range claim.Messages() {
		var cmt models.Comment

		if err := json.Unmarshal(msg.Value, &cmt); err != nil {
			// Log and still mark it: an unparseable message must not block the
			// partition forever by being redelivered on every restart.
			log.Printf("bad message at %s/%d/%d: %v", msg.Topic, msg.Partition, msg.Offset, err)
		} else {
			log.Printf("#%d partition=%d offset=%d text=%q", h.inc(), msg.Partition, msg.Offset, cmt.Text)
		}

		sess.MarkMessage(msg, "")
	}
	return nil
}

func (h *CommentHandler) inc() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.msgCount++
	return h.msgCount
}

func (h *CommentHandler) count() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.msgCount
}

func main() {
	brokers := []string{"localhost:29092"}
	topic := models.CommentTopic

	group, err := ConnectConsumerGroup(brokers, groupID)
	if err != nil {
		log.Fatalf("connect consumer group: %v", err)
	}
	defer group.Close()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	handler := &CommentHandler{}

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			// Consume returns on rebalance or when ctx is cancelled; loop so a
			// rebalance does not stop the worker.
			if err := group.Consume(ctx, []string{topic}, handler); err != nil {
				log.Printf("consume: %v", err)
			}
			if ctx.Err() != nil {
				return
			}
		}
	}()

	go func() {
		for err := range group.Errors() {
			log.Printf("consumer group error: %v", err)
		}
	}()

	log.Printf("worker started, group=%s topic=%s waiting for messages...", groupID, topic)

	<-ctx.Done()
	log.Println("shutting down...")
	wg.Wait()
	log.Printf("stopped, processed %d messages", handler.count())
}

func ConnectConsumerGroup(brokers []string, group string) (sarama.ConsumerGroup, error) {
	config := sarama.NewConfig()
	config.Consumer.Return.Errors = true
	// A brand new group reads the existing backlog once; after that it resumes
	// from the committed offsets.
	config.Consumer.Offsets.Initial = sarama.OffsetOldest
	config.Consumer.Group.Session.Timeout = 10 * time.Second
	config.Consumer.Group.Heartbeat.Interval = 3 * time.Second

	return sarama.NewConsumerGroup(brokers, group, config)
}
