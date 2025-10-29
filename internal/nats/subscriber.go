package nats

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/nats-io/stan.go"

	"wb-l0/internal/cache"
	"wb-l0/internal/database"
	"wb-l0/internal/models"
)

type Subscriber struct {
	conn       stan.Conn
	sub        stan.Subscription
	cache      *cache.Cache
	repository *database.Repository
}

// Настройки подключения к NATS
type Config struct {
	ClusterID string
	ClientID  string
	URL       string
	Subject   string
}

func New(cfg Config, cache *cache.Cache, repo *database.Repository) (*Subscriber, error) {
	var conn stan.Conn
	var err error

	for i := 0; i < 10; i++ {
		conn, err = stan.Connect(
			cfg.ClusterID,
			cfg.ClientID,
			stan.NatsURL(cfg.URL),
			stan.SetConnectionLostHandler(func(_ stan.Conn, reason error) {
				log.Printf("Connection lost, reason: %v", reason)
			}),
		)
		if err == nil {
			break
		}
		log.Printf("Failed to connect to NATS (attempt %d/10): %v", i+1, err)
		time.Sleep(2 * time.Second)
	}

	if err != nil {
		return nil, fmt.Errorf("connect to NATS after retries: %w", err)
	}

	log.Println("Successfully connected to NATS Streaming")

	return &Subscriber{
		conn:       conn,
		cache:      cache,
		repository: repo,
	}, nil
}

func (s *Subscriber) Subscribe(subject string) error {
	sub, err := s.conn.Subscribe(
		subject,
		s.handleMessage,
		stan.DurableName("wb-orders-durable"),
		stan.SetManualAckMode(),
		stan.AckWait(30*time.Second),
		stan.MaxInflight(25),
		stan.StartWithLastReceived(),
	)

	if err != nil {
		return fmt.Errorf("subscribe to subject %s: %w", subject, err)
	}

	s.sub = sub
	log.Printf("Subscribed to subject: %s", subject)

	return nil
}
func (s *Subscriber) handleMessage(msg *stan.Msg) {
	log.Printf("Received message, sequence: %d", msg.Sequence)

	var order models.Order
	if err := json.Unmarshal(msg.Data, &order); err != nil {
		log.Printf("ERROR: Failed to unmarshal message: %v", err)
		msg.Ack()
		return
	}

	if err := order.Validate(); err != nil {
		log.Printf("ERROR: Invalid order data: %v", err)
		msg.Ack()
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := s.repository.SaveOrder(ctx, &order); err != nil {
		log.Printf("ERROR: Failed to save order to DB: %v", err)
		return
	}

	s.cache.Set(order.OrderUID, &order)

	log.Printf("Successfully processed order: %s", order.OrderUID)

	if err := msg.Ack(); err != nil {
		log.Printf("ERROR: Failed to ack message: %v", err)
	}
}

func (s *Subscriber) Close() error {
	if s.sub != nil {
		if err := s.sub.Unsubscribe(); err != nil {
			log.Printf("ERROR: Failed to unsubscribe: %v", err)
		}
	}

	if s.conn != nil {
		if err := s.conn.Close(); err != nil {
			return fmt.Errorf("close NATS connection: %w", err)
		}
	}

	log.Println("NATS connection closed")
	return nil
}
