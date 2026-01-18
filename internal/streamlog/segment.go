package streamlog

import (
	"os"
)

type Segment struct {
	file *os.File
	size int64
	path string
}

func NewSegment(path string) (*Segment, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return nil, err
	}

	info, _ := f.Stat()

	return &Segment{
		file: f,
		size: info.Size(),
		path: path,
	}, nil
}

func (s *Segment) Append(data []byte) error {
	n, err := s.file.Write(data)
	if err != nil {
		return err
	}
	s.size += int64(n)
	return nil
}

func (s *Segment) Close() error {
	return s.file.Close()
}
