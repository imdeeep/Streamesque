package streamlog

import (
	"encoding/binary"
	"io"
)

type Record struct {
	Offset    uint64
	Timestamp int64
	Payload   []byte
}

func ReadRecord(r io.Reader) (*Record, error) {
	var offset uint64
	var ts int64
	var size uint32

	if err := binary.Read(r, binary.BigEndian, &offset); err != nil {
		return nil, err
	}

	if err := binary.Read(r, binary.BigEndian, &ts); err != nil {
		return nil, err
	}

	if err := binary.Read(r, binary.BigEndian, &size); err != nil {
		return nil, err
	}

	payload := make([]byte, size)
	if _, err := io.ReadFull(r, payload); err != nil {
		return nil, err
	}

	return &Record{
		Offset:    offset,
		Timestamp: ts,
		Payload:   payload,
	}, nil
}
