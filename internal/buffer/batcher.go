package buffer

import (
	"fmt"
	"time"

	"streamlog/internal/model"
	"streamlog/internal/streamlog"
)

type Batcher struct {
	input     chan model.Message
	batchSize int
	interval  time.Duration
	writer    *streamlog.Writer
}

func NewBatcher(bufferSize, batchSize int, interval time.Duration, writer *streamlog.Writer) *Batcher {
	return &Batcher{
		input:     make(chan model.Message, bufferSize),
		batchSize: batchSize,
		interval:  interval,
		writer:    writer,
	}
}

func (b *Batcher) Input() chan model.Message {
	return b.input
}

func (b *Batcher) flush(batch []model.Message) {
	err := b.writer.Append(batch)
	if err != nil {
		fmt.Println("disk write error:", err)
		return
	}
	fmt.Println("Persisted batch:", len(batch))
}

func (b *Batcher) Start() {
	batchSize := b.batchSize
	ticker := time.NewTicker(b.interval)
	defer ticker.Stop()

	var batch []model.Message

	for {
		select {
		case msg := <-b.input:
			batch = append(batch, msg)
			if len(batch) >= batchSize {
				b.flush(batch)
				batch = batch[:0]
			}

		case <-ticker.C:
			if len(batch) > 0 {
				b.flush(batch)
				batch = batch[:0]
			}
		}
	}
}
