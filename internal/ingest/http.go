package ingest

import (
	"io"
	"net/http"
	"time"

	"streamlog/internal/buffer"
	"streamlog/internal/model"
)

type Handler struct {
	batcher *buffer.Batcher
}

func NewHandler(b *buffer.Batcher) *Handler {
	return &Handler{batcher: b}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	body, err := io.ReadAll(r.Body)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	msg := model.Message{
		Payload:    body,
		ReceivedAt: time.Now().Unix(),
	}

	select {
	case h.batcher.Input() <- msg:
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	default:
		w.WriteHeader(http.StatusServiceUnavailable)
		w.Write([]byte("BUFFER FULL"))
	}
}
