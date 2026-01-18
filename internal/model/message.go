package model

// Message represents a raw event flowing through the system.
// Ingest layer does NOT parse JSON.
type Message struct {
	Payload   []byte
	ReceivedAt int64
}
