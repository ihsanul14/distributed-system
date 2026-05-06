package router

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	rf "distributed-system/raft"

	"github.com/hashicorp/raft"
)

type RouterConfig struct {
	HttpAddress string
	Raft        *rf.RaftNode
}

func NewRouter(c *RouterConfig) {
	http.HandleFunc("/write", func(w http.ResponseWriter, req *http.Request) {
		if c.Raft.Raft.State() != raft.Leader {
			w.WriteHeader(http.StatusMethodNotAllowed)
			fmt.Fprintf(w, "Not the leader. Current leader: %s", c.Raft.Raft.Leader())
			return
		}

		val := req.URL.Query().Get("val")
		applyFuture := c.Raft.Raft.Apply([]byte(val), 5*time.Second)
		if err := applyFuture.Error(); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			fmt.Fprintf(w, "Error: %v", err)
			return
		}
		fmt.Fprintf(w, "Successfully applied: %s", val)
	})

	http.HandleFunc("/join", func(w http.ResponseWriter, req *http.Request) {
		peerID := req.URL.Query().Get("id")
		peerAddr := req.URL.Query().Get("addr")

		if c.Raft.Raft.State() != raft.Leader {
			fmt.Fprintf(w, "Redirect to leader")
			return
		}
		c.Raft.Raft.AddVoter(raft.ServerID(peerID), raft.ServerAddress(peerAddr), 0, 0)
		fmt.Fprintf(w, "Node %s joined", peerID)
	})

	http.HandleFunc("/stats", func(w http.ResponseWriter, req *http.Request) {
		stats := c.Raft.Raft.Stats()
		res := map[string]interface{}{
			"state":          c.Raft.Raft.State().String(),
			"term":           stats["term"],
			"last_log_index": stats["last_log_index"],
			"commit_index":   stats["commit_index"],
			"leader_addr":    stats["leader_address"],
			"num_peers":      stats["num_peers"],
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(res)
	})

	log.Printf("Starting HTTP API on %s", c.HttpAddress)
	log.Fatal(http.ListenAndServe(c.HttpAddress, nil))
}
