# Streamesque

Streamesque is a **Kafka inspired event streaming system** built from scratch to understand how high throughput, log based streaming systems work internally.

The goal of this project is **not to replace Kafka**, but to build a **minimal, single node version** that demonstrates the core ideas behind Kafka such as append only logs, offsets, replay, batching, and decoupled producers and consumers.

Youtube Video : https://youtu.be/qDB0AWP8KGs
---

## What I built

I built a **high throughput event ingestion and processing pipeline** with the following properties:

* Multiple producers sending events concurrently
* Non blocking HTTP ingest layer
* In memory buffering and batching
* Append only disk based commit log
* Segment based log storage
* Monotonic offsets
* Replayable consumers
* Consumer offset tracking
* Bulk sink writes to MongoDB

In short, this is a **mini Kafka like system** implemented end to end.

---

## High level architecture

```
Producers
   ↓
HTTP Ingest Layer (async, non blocking)
   ↓
In memory buffer + batcher
   ↓
Append only disk log (segments)
   ↓
Log reader (replayable)
   ↓
Single consumer (batching)
   ↓
MongoDB (bulk writes)
```

Key idea:

* **Disk log is the source of truth**
* Consumers read data without deleting it
* Offsets are used as bookmarks, not acknowledgements

---

## Why Golang

Golang was chosen because:

* Excellent support for concurrency (goroutines, channels)
* Very predictable performance
* Simple standard library for networking and IO
* Easy to reason about memory and execution flow
* Commonly used in infrastructure and systems programming

Most real world streaming systems and infra tools are written in Go for these reasons.

---

## Core principles behind Streamesque

This project is based on a few fundamental ideas:

1. **Append only logs are fast**
   Sequential disk IO is the fastest and safest way to persist streams of data.

2. **Producers and consumers must be decoupled**
   Producers should never wait for databases or slow consumers.

3. **Offsets are bookmarks, not deletes**
   Data stays on disk. Consumers decide what they have processed.

4. **Replay is a first class feature**
   If you can replay data, you can recover from crashes, bugs, and rebuild downstream systems.

5. **Databases are sinks, not buffers**
   MongoDB is used only after the log, never before it.

---

## Folder structure and responsibilities

### cmd/

Entry points for runnable services.

#### cmd/producer/

Simulates multiple producers sending events.

* Generates delivery location events
* Sends HTTP requests at a configurable rate
* Used to test throughput and backpressure

#### cmd/server/

The ingest server.

* Exposes `/ingest` HTTP endpoint
* Accepts incoming events
* Pushes events into in memory buffer and batcher

#### cmd/consumer/

The log consumer.

* Reads events from disk log
* Batches records
* Writes them to MongoDB
* Commits consumer offset after successful write

---

### internal/model/

#### message.go

Defines the raw message structure flowing through the system.

* Payload is kept as bytes
* Ingest layer does not parse JSON
* Keeps hot path fast and minimal

---

### internal/ingest/

#### http.go

HTTP ingest handler.

* Reads request body
* Wraps it as a Message
* Pushes into batcher input channel
* Applies backpressure when buffer is full

---

### internal/buffer/

#### batcher.go

In memory buffering and batching logic.

* Collects messages in RAM
* Flushes based on batch size or time interval
* Sends batches to disk writer
* Reduces disk writes and syscalls

---

### internal/streamlog/

This package implements the **commit log**.

#### writer.go

Responsible for writing data to disk.

* Appends records sequentially
* Assigns offsets
* Rotates segments after size limit
* Persists next offset

#### segment.go

Represents a single log segment file.

* Handles file append
* Tracks current segment size

#### offset.go

Manages the write offset.

* Stores next offset in `meta/next_offset`
* Ensures offsets are monotonic and persistent

#### record.go

Defines the binary record format.

Each record contains:

* Offset
* Timestamp
* Payload size
* Payload bytes

Both writer and reader agree on this format.

#### segment_reader.go

Reads records sequentially from a single segment file.

#### log_reader.go

Reads records across multiple segments.

* Moves from one segment to the next
* Enables replay from disk
* Used by the consumer

---

### internal/consumer/

#### consumer.go

Implements the consumer logic.

* Reads records from log reader
* Batches records
* Writes to MongoDB
* Commits consumer offset after success

#### offset_store.go

Stores consumer progress.

* Persists last processed offset
* Enables restart and resume
* Provides at least once delivery semantics

---

### internal/sink/

#### mongo.go

MongoDB sink implementation.

* Performs bulk inserts
* Keeps database writes off the hot path
* Mongo is downstream only

---

## How Streamesque differs from real Kafka

Streamesque intentionally keeps things simple.

Not implemented:

* Topics
* Partitions
* Consumer groups
* Replication
* Leader election
* Exactly once semantics

What is implemented:

* Append only log
* Offsets
* Replay
* Batching
* Backpressure
* High throughput ingestion

The goal was **learning internals**, not feature parity.

---

## How to run the project

### Prerequisites

* Go installed
* MongoDB (local or Atlas)
* Git

---

### 1. Start the ingest server

```bash
go run cmd/server/main.go
```

Server listens on port 8080.

---

### 2. Start producers

```bash
go run cmd/producer/main.go -producers=10 -rate=500
```
--rate defines how many events per second each producer sends to the ingest server.
This simulates high throughput event ingestion.

---

### 3. Start the consumer

```bash
go run cmd/consumer/main.go
```

Consumer will:

* Read from disk
* Write to MongoDB
* Commit consumer offsets

---

## How to test replay

1. Stop the consumer
2. Restart the consumer
3. It resumes from the last committed consumer offset

You can also modify `consumer_offset` manually to replay older data.

---

## What I learned from this project

* Why Kafka exists
* Why queues are not enough for streaming systems
* How append only logs enable replay and recovery
* How offsets differ from acknowledgements
* How batching and sequential IO enable high throughput
* How to design systems that survive crashes

---

## Final note

This project helped me understand **streaming systems from first principles** by building one instead of just using Kafka.

Streamesque is intentionally simple, but the ideas behind it scale to real world distributed systems.
