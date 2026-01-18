package streamlog

import (
	"os"
)

type SegmentReader struct {
	file *os.File
}

func NewSegmentReader(path string) (*SegmentReader, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	return &SegmentReader{file: f}, nil
}

func (sr *SegmentReader) ReadNext() (*Record, error) {
	return ReadRecord(sr.file)
}

func (sr *SegmentReader) Close() error {
	return sr.file.Close()
}
