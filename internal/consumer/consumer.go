package consumer

import (
	"encoding/json"
	"fmt"
	"time"

	"streamlog/internal/streamlog"
	"streamlog/internal/sink"
)

type Consumer struct {
	reader      *streamlog.LogReader
	offsetStore *OffsetStore
	sink        *sink.MongoSink

	batchSize int
	batch     []interface{}
	lastOffset uint64
}

func NewConsumer(dataDir string, startOffset uint64, store *OffsetStore, sink *sink.MongoSink) (*Consumer, error) {
	reader, err := streamlog.NewLogReaderFromOffset(dataDir, startOffset)
	if err != nil {
		return nil, err
	}

	return &Consumer{
		reader:      reader,
		offsetStore: store,
		sink:        sink,
		batchSize:   200,
	}, nil
}

func (c *Consumer) Start() error {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if len(c.batch) > 0 {
				if err := c.flush(); err != nil {
					return err
				}
			}

		default:
			rec, err := c.reader.ReadNext()
			if err != nil {
				time.Sleep(500 * time.Millisecond)
				continue
			}

			var doc map[string]interface{}
			json.Unmarshal(rec.Payload, &doc)

			doc["_offset"] = rec.Offset
			doc["_ts"] = rec.Timestamp

			c.batch = append(c.batch, doc)
			c.lastOffset = rec.Offset

			if len(c.batch) >= c.batchSize {
				if err := c.flush(); err != nil {
					return err
				}
			}
		}
	}
}

func (c *Consumer) flush() error {
	if err := c.sink.BulkInsert(c.batch); err != nil {
		fmt.Println("Mongo write failed, retrying later")
		return err
	}

	if err := c.offsetStore.Commit(c.lastOffset + 1); err != nil {
		return err
	}

	fmt.Println("Committed offset:", c.lastOffset)

	c.batch = c.batch[:0]
	return nil
}
