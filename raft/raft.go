package raft

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
	"time"

	"github.com/hashicorp/raft"
	raftboltdb "github.com/hashicorp/raft-boltdb"
)

type RaftFlag struct {
	NodeID      string
	RaftAddress string
	DataDir     string
	Bootstrap   bool
}

type RaftNode struct {
	Raft        *raft.Raft
	LogStore    *raftboltdb.BoltStore
	StableStore *raftboltdb.BoltStore
}

func NewRaft(flags *RaftFlag) (*RaftNode, error) {
	config := raft.DefaultConfig()
	config.LocalID = raft.ServerID(flags.NodeID)

	addr, err := net.ResolveTCPAddr("tcp", flags.RaftAddress)
	if err != nil {
		return nil, err
	}

	transport, err := raft.NewTCPTransport(flags.RaftAddress, addr, 3, 10*time.Second, os.Stderr)
	if err != nil {
		return nil, err
	}

	// FIX: Use TWO SEPARATE files. One for Logs, one for Stable state.
	// This prevents the transaction closure race condition.
	logStore, err := raftboltdb.NewBoltStore(filepath.Join(flags.DataDir, "logs.db"))
	if err != nil {
		return nil, fmt.Errorf("logs store error: %w", err)
	}

	stableStore, err := raftboltdb.NewBoltStore(filepath.Join(flags.DataDir, "stable.db"))
	if err != nil {
		return nil, fmt.Errorf("stable store error: %w", err)
	}

	snapshotStore, err := raft.NewFileSnapshotStore(flags.DataDir, 2, os.Stderr)
	if err != nil {
		return nil, err
	}

	fsm := NewKVStore()

	// Pass the distinct stores here[cite: 5]
	r, err := raft.NewRaft(config, fsm, logStore, stableStore, snapshotStore, transport)
	if err != nil {
		return nil, err
	}

	// Only bootstrap if the stable store has no previous state[cite: 5]
	hasState, err := raft.HasExistingState(logStore, stableStore, snapshotStore)
	if err != nil {
		return nil, err
	}

	if flags.Bootstrap && !hasState {
		configuration := raft.Configuration{
			Servers: []raft.Server{{ID: config.LocalID, Address: transport.LocalAddr()}},
		}
		r.BootstrapCluster(configuration)
	}

	return &RaftNode{
		Raft:        r,
		LogStore:    logStore,
		StableStore: stableStore,
	}, nil
}
