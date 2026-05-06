package main

import (
	"flag"
	"log"
	"os"

	rf "distributed-system/raft"

	rtr "distributed-system/router"
)

// --- 2. THE RAFT SETUP ---

func main() {
	var (
		nodeID    = flag.String("id", "", "Node ID")
		raftAddr  = flag.String("raft", "localhost:1234", "Raft internal addr")
		httpAddr  = flag.String("http", "localhost:8080", "HTTP API addr")
		dataDir   = flag.String("dir", "data", "Data directory")
		bootstrap = flag.Bool("bootstrap", false, "Bootstrap cluster")
	)
	flag.Parse()

	if *nodeID == "" {
		log.Fatal("ID is required")
	}

	// Prepare directories
	os.MkdirAll(*dataDir, 0755)

	r, err := rf.NewRaft(&rf.RaftFlag{
		NodeID:      *nodeID,
		RaftAddress: *raftAddr,
		DataDir:     *dataDir,
		Bootstrap:   *bootstrap,
	})

	if err != nil {
		log.Fatalf("Failed to create Raft: %v", err)
	}

	rtr.NewRouter(&rtr.RouterConfig{
		HttpAddress: *httpAddr,
		Raft:        r,
	})
}
