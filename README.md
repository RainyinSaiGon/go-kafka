# go-kafka

A small Go exercise in TCP networking. It was meant to grow into a distributed message queue with Raft and sharding, but stopped at the first step. **It is no longer worked on.**

## What it does

The server accepts one client on port 1234, reads one message, sends it back and exits. A message is one length byte followed by the text, so it can be at most 255 bytes long, including the line break.

There are no topics, storage, replication or error handling.

## Run it

Needs Go 1.26.1 or newer.

```bash
go run . server    # first terminal
go run . client    # second terminal: type a line and press Enter
```
