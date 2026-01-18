package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"math/rand"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

var sent uint64

type LocationEvent struct {
	EventType string  `json:"event_type"`
	PartnerID string  `json:"partner_id"`
	OrderID   string  `json:"order_id"`
	Lat       float64 `json:"lat"`
	Lng       float64 `json:"lng"`
	Speed     float64 `json:"speed_kmph"`
	Timestamp int64   `json:"timestamp"`
}

func randomEvent(producerID int) []byte {
	event := LocationEvent{
		EventType: "delivery_location_update",
		PartnerID: fmt.Sprintf("dp_%d", rand.Intn(5000)),
		OrderID:   fmt.Sprintf("ord_%d", rand.Intn(100000)),
		Lat:       28.50 + rand.Float64()*0.3,
		Lng:       77.10 + rand.Float64()*0.3,
		Speed:     10 + rand.Float64()*30,
		Timestamp: time.Now().Unix(),
	}

	data, _ := json.Marshal(event)
	return data
}

func producer(id int, rate int, url string) {
	client := &http.Client{}
	interval := time.Second / time.Duration(rate)

	for {
		start := time.Now()

		payload := randomEvent(id)
		req, _ := http.NewRequest("POST", url, bytes.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")

		resp, err := client.Do(req)
		if err == nil && resp.StatusCode == 200 {
			atomic.AddUint64(&sent, 1)
			resp.Body.Close()
		}

		elapsed := time.Since(start)
		if elapsed < interval {
			time.Sleep(interval - elapsed)
		}
	}
}

func main() {
	producers := flag.Int("producers", 5, "number of producers")
	rate := flag.Int("rate", 100, "messages per second per producer")
	url := flag.String("url", "http://localhost:8080/ingest", "ingest url")

	flag.Parse()

	rand.Seed(time.Now().UnixNano())

	for i := 0; i < *producers; i++ {
		go producer(i, *rate, *url)
	}

	go func() {
		for {
			prev := atomic.LoadUint64(&sent)
			time.Sleep(1 * time.Second)
			curr := atomic.LoadUint64(&sent)
			fmt.Println("Messages/sec:", curr-prev)
		}
	}()

	var wg sync.WaitGroup
	wg.Add(1)
	wg.Wait()
}
