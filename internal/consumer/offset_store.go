package consumer

import (
	"os"
	"strconv"
)

type OffsetStore struct {
	path string
}

func NewOffsetStore(path string) (*OffsetStore, error) {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		err := os.WriteFile(path, []byte("0"), 0644)
		if err != nil {
			return nil, err
		}
	}
	return &OffsetStore{path: path}, nil
}

func (o *OffsetStore) Load() (uint64, error) {
	data, err := os.ReadFile(o.path)
	if err != nil {
		return 0, err
	}
	return strconv.ParseUint(string(data), 10, 64)
}

func (o *OffsetStore) Commit(offset uint64) error {
	return os.WriteFile(o.path, []byte(strconv.FormatUint(offset, 10)), 0644)
}
