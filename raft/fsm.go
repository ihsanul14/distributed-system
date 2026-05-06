package raft

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"sync"

	"github.com/hashicorp/raft"
)

type KVStore struct {
	mu   sync.RWMutex
	data map[string]string
}

func NewKVStore() *KVStore {
	return &KVStore{data: make(map[string]string)}
}

func (k *KVStore) Apply(l *raft.Log) interface{} {
	k.mu.Lock()
	defer k.mu.Unlock()

	parts := strings.SplitN(string(l.Data), "=", 2)
	if len(parts) != 2 {
		return fmt.Errorf("invalid payload: %s", string(l.Data))
	}

	key, value := parts[0], parts[1]
	k.data[key] = value

	fmt.Printf("FSM Applied: %s -> %s\n", key, value)
	return nil
}

func (k *KVStore) Snapshot() (raft.FSMSnapshot, error) {
	k.mu.RLock()
	defer k.mu.RUnlock()

	clone := make(map[string]string)
	for key, val := range k.data {
		clone[key] = val
	}
	return &snapshot{data: clone}, nil
}

func (k *KVStore) Restore(rc io.ReadCloser) error {
	defer rc.Close()

	var newData map[string]string
	if err := json.NewDecoder(rc).Decode(&newData); err != nil {
		return err
	}

	k.mu.Lock()
	defer k.mu.Unlock()
	k.data = newData
	return nil
}

type snapshot struct {
	data map[string]string
}

func (s *snapshot) Persist(sink raft.SnapshotSink) error {
	err := func() error {
		if err := json.NewEncoder(sink).Encode(s.data); err != nil {
			return err
		}
		return sink.Close()
	}()

	if err != nil {
		sink.Cancel()
	}
	return err
}

func (s *snapshot) Release() {}
