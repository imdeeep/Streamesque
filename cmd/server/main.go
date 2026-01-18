package main

import (
	"log"
	"net/http"
	"time"

	"streamlog/internal/buffer"
	"streamlog/internal/ingest"
	"streamlog/internal/streamlog"
)

func main() {
	writer, err := streamlog.NewWriter("data")
	if err != nil {
		log.Fatal(err)
	}

	batcher := buffer.NewBatcher(
		10000,
		100,
		1*time.Second,
		writer,
	)

	go batcher.Start()

	handler := ingest.NewHandler(batcher)

	http.Handle("/ingest", handler)

	log.Println("Ingest server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
