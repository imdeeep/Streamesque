package streamlog

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"

	"streamlog/internal/model"
)

const maxSegmentSize = 10 * 1024 * 1024 // 10 MB

type Writer struct {
	dir     string
	segment *Segment
	offset  *OffsetManager
	segID   int
}

func NewWriter(dir string) (*Writer, error) {
	err := os.MkdirAll(filepath.Join(dir, "meta"), 0755)
	if err != nil {
		return nil, err
	}

	offsetMgr, err := NewOffsetManager(filepath.Join(dir, "meta", "next_offset"))
	if err != nil {
		return nil, err
	}

	segPath := filepath.Join(dir, fmt.Sprintf("segment-%06d.log", 0))
	segment, err := NewSegment(segPath)
	if err != nil {
		return nil, err
	}

	return &Writer{
		dir:     dir,
		segment: segment,
		offset:  offsetMgr,
		segID:   0,
	}, nil
}

func (w *Writer) Append(batch []model.Message) error {
	var buf bytes.Buffer

	for _, msg := range batch {
		offset := w.offset.Next()

		binary.Write(&buf, binary.BigEndian, offset)
		binary.Write(&buf, binary.BigEndian, msg.ReceivedAt)
		binary.Write(&buf, binary.BigEndian, uint32(len(msg.Payload)))
		buf.Write(msg.Payload)
	}

	if err := w.segment.Append(buf.Bytes()); err != nil {
		return err
	}

	if w.segment.size >= maxSegmentSize {
		w.rotate()
	}

	return w.offset.Persist()
}

func (w *Writer) rotate() error {
	w.segment.Close()
	w.segID++

	path := filepath.Join(w.dir, fmt.Sprintf("segment-%06d.log", w.segID))
	seg, err := NewSegment(path)
	if err != nil {
		return err
	}
	w.segment = seg
	return nil
}
