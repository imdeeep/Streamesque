package streamlog

import (
	"os"
	"strconv"
)

type OffsetManager struct {
	path string
	next uint64
}

func NewOffsetManager(path string) (*OffsetManager, error) {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		err := os.WriteFile(path, []byte("0"), 0644)
		if err != nil {
			return nil, err
		}
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	val, _ := strconv.ParseUint(string(data), 10, 64)

	return &OffsetManager{
		path: path,
		next: val,
	}, nil
}

func (o *OffsetManager) Next() uint64 {
	offset := o.next
	o.next++
	return offset
}

func (o *OffsetManager) Persist() error {
	return os.WriteFile(o.path, []byte(strconv.FormatUint(o.next, 10)), 0644)
}
