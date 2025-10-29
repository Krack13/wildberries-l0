package main

import (
	"encoding/json"
	"flag"
	"log"
	"os"
	"time"

	"github.com/nats-io/stan.go"
)

func main() {
	clusterID := flag.String("cluster", "wb-cluster", "NATS Streaming cluster ID")
	clientID := flag.String("client", "wb-publisher", "Client ID")
	url := flag.String("url", "nats://localhost:4222", "NATS URL")
	subject := flag.String("subject", "orders", "Subject to publish to")
	file := flag.String("file", "model.json", "JSON file with order data")
	count := flag.Int("count", 1, "Number of messages to publish")
	flag.Parse()

	log.Printf("Publisher starting...")
	log.Printf("Cluster: %s", *clusterID)
	log.Printf("Subject: %s", *subject)
	log.Printf("File: %s", *file)

	sc, err := stan.Connect(*clusterID, *clientID, stan.NatsURL(*url))
	if err != nil {
		log.Fatalf("Failed to connect to NATS: %v", err)
	}
	defer sc.Close()
	log.Println("Connected to NATS Streaming")

	data, err := os.ReadFile(*file)
	if err != nil {
		log.Fatalf("Failed to read file: %v", err)
	}

	var orders []map[string]interface{}
	var singleOrder map[string]interface{}

	if err := json.Unmarshal(data, &orders); err != nil {
		if err := json.Unmarshal(data, &singleOrder); err != nil {
			log.Fatalf("Invalid JSON in file: %v", err)
		}
		orders = []map[string]interface{}{singleOrder}
	}

	totalOrders := len(orders)
	if *count > totalOrders {
		*count = totalOrders
	}

	log.Printf("Publishing %d order(s) from file...", *count)

	successCount := 0
	for i := 0; i < *count; i++ {
		order := orders[i]
		orderData, _ := json.Marshal(order)

		if err := sc.Publish(*subject, orderData); err != nil {
			log.Printf("Failed to publish order %d: %v", i+1, err)
		} else {
			orderUID := order["order_uid"]
			log.Printf("Published order %d/%d (order_uid: %s)", i+1, *count, orderUID)
			successCount++
		}
		if *count > 1 && i < *count-1 {
			time.Sleep(100 * time.Millisecond)
		}
	}

	log.Printf("Publishing completed! Success: %d/%d", successCount, *count)
}

func generateOrderUID(index int) string {
	return time.Now().Format("20060102150405") + "-" + string(rune(index))
}
