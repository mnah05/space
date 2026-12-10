package main

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/IBM/sarama"
	"github.com/go-chi/chi/v5"

		"github.com/mnah05/space/event-driven/internal/models"
)

type Server struct {
	producer sarama.SyncProducer
}

func main() {
	brokers := []string{"localhost:29092"}

	prod, err := ConnectProd(brokers)
	if err != nil {
		log.Fatalf("connect producer: %v", err)
	}
	defer prod.Close()

	s := &Server{producer: prod}

	app := chi.NewRouter()
	app.Route("/api/v1", func(api chi.Router) {
		api.Post("/comments", s.createComment)
	})

	log.Fatal(http.ListenAndServe(":3000", app))
}

func (s *Server) createComment(w http.ResponseWriter, r *http.Request) {
	var cmt models.Comment
	if err := json.NewDecoder(r.Body).Decode(&cmt); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	cmtInBytes, err := json.Marshal(cmt)
	if err != nil {
		http.Error(w, "could not encode comment", http.StatusInternalServerError)
		return
	}

	if err := PushCommentToQueue(s.producer, models.CommentTopic, cmtInBytes); err != nil {
		log.Printf("push to kafka: %v", err)
		http.Error(w, "could not queue comment", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

func ConnectProd(brokers []string) (sarama.SyncProducer, error) {
	config := sarama.NewConfig()
	config.Producer.Return.Successes = true
	config.Producer.RequiredAcks = sarama.WaitForAll
	config.Producer.Retry.Max = 5

	return sarama.NewSyncProducer(brokers, config)
}

func PushCommentToQueue(prod sarama.SyncProducer, topic string, data []byte) error {
	msg := &sarama.ProducerMessage{
		Topic: topic,
		Value: sarama.ByteEncoder(data),
	}

	partition, offset, err := prod.SendMessage(msg)
	if err != nil {
		return err
	}

	log.Printf("stored in topic %s, partition %d, offset %d", topic, partition, offset)
	return nil
}
