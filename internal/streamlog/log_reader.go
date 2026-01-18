package streamlog

import (
	"os"
	"path/filepath"
	"sort"
)

type LogReader struct {
	dir     string
	segments []string
	current int
	reader  *SegmentReader
}

func NewLogReader(dir string) (*LogReader, error) {
	return newLogReaderInternal(dir, 0)
}

func NewLogReaderFromOffset(dir string, startOffset uint64) (*LogReader, error) {
	return newLogReaderInternal(dir, startOffset)
}

func newLogReaderInternal(dir string, startOffset uint64) (*LogReader, error) {
	files, err := filepath.Glob(filepath.Join(dir, "segment-*.log"))
	if err != nil {
		return nil, err
	}

	sort.Strings(files)

	lr := &LogReader{
		dir:      dir,
		segments: files,
	}

	if len(files) > 0 {
		r, err := NewSegmentReader(files[0])
		if err != nil {
			return nil, err
		}
		lr.reader = r
	}

	return lr, nil
}

func (lr *LogReader) ReadNext() (*Record, error) {
	if lr.reader == nil {
		return nil, os.ErrNotExist
	}

	rec, err := lr.reader.ReadNext()
	if err == nil {
		return rec, nil
	}

	lr.reader.Close()
	lr.current++

	if lr.current >= len(lr.segments) {
		return nil, err
	}

	r, err := NewSegmentReader(lr.segments[lr.current])
	if err != nil {
		return nil, err
	}

	lr.reader = r
	return lr.ReadNext()
}
