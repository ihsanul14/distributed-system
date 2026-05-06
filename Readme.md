### How to Run

Running the leader
```
go run . -id=n1 -raft=127.0.0.1:<node_port> -http=localhost:<http_port> -dir=<leader_dir_path> -bootstrap=true
```

Running the follower
```
go run . -id=n2 -raft=127.0.0.1:<node_port> -http=localhost:<http_port> -dir=<follower_dir_path>
```
