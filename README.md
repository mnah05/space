# learn-space

A collection of small, self-contained Go programs that demonstrate core distributed-systems patterns: the **actor model**, **distributed locking**, **event-driven messaging**, and **consistent hashing**. Each example is written to be read: the code is commented with the reasoning behind the design, and every directory can be run on its own.

```
.
├── actor-model/          # actors with plain goroutines, Hollywood, and a bidding demo
│   ├── ticket_clerk.go   #   minimal actor: one goroutine owns the state
│   ├── using-hollywood/  #   the same idea with the Hollywood actor framework
│   └── ad-service/       #   real-time ad auction built from actors
├── distributed-locking/  # Redlock implementation on top of 5 Redis nodes
├── event-driven/         # Kafka producer (HTTP API) + consumer-group worker
├── hashing/              # multi-process cache routed with consistent hashing
└── gRPC/                 # HTTP-to-gRPC order service
```

## Requirements

| Tool | Version | Used by |
| --- | --- | --- |
| Go | 1.27+ | all examples |
| Docker / Docker Compose | any recent version | `event-driven` |
| Redis | 6+ | `distributed-locking` |

## Repository layout and modules

The repo root is a Go module (`github.com/learn-space`) that contains `distributed-locking` and `event-driven`:

```sh
go build ./...     # from the repo root
go vet ./...
```

`actor-model`, `hashing`, and `gRPC` are **separate nested modules** with their own `go.mod`, so they are excluded from root-level `go build ./...`. Work inside those directories instead; `actor-model` and `gRPC` ship `Makefile`s.

---

## 1. Actor model

**Concept:** an actor is a goroutine that owns its state and communicates only through messages. Because nothing else touches the state, no locks are needed; and because messages are processed one at a time, the actor's state changes are serialized.

### 1a. Minimal actor — `actor-model/ticket_clerk.go`

A ticket clerk goroutine owns a single booking (`bookedBy`). Two "customers" race to book seat A7, each sending a `BookingRequest` with a private reply channel. Whichever arrives first wins; the other is told who has the seat.

```sh
cd actor-model
make run     # or: go run .
make build   # build ./actor-model
make check   # gofmt check + go vet + go test
make help    # list all targets
```

Run it a few times — the winner is nondeterministic, which is exactly the point.

### 1b. Actors with a framework — `actor-model/using-hollywood/player.go`

The same pattern expressed with [`anthdm/hollywood`](https://github.com/anthdm/hollywood): a `Player` actor receives `actor.Started`, `actor.Stopped`, and `TakeDamage` messages. It shows where lifecycle hooks (load/save state) fit and how messages are sent by PID.

```sh
cd actor-model
go run ./using-hollywood
```

### 1c. Ad auction — `actor-model/ad-service/`

A tiny real-time ad server. An `AdServer` actor spawns a `Campaign` actor per advertiser, fans out every ad slot to all campaigns, and awards the slot to the **first valid bid** that reaches its mailbox (not the highest bid). Winning campaigns deduct their budget; one deliberately buggy campaign (`broken-ad`) panics to demonstrate Hollywood's crash-and-restart behavior.

```sh
cd actor-model
go run ./ad-service
```

See [`actor-model/ad-service/README.md`](actor-model/ad-service/README.md) for a full walkthrough of the message flow, actor topology, timeline, and restart semantics.

---

## 2. Distributed locking — `distributed-locking/`

A from-scratch implementation of the [Redlock algorithm](https://redis.io/docs/latest/develop/use/patterns/distributed-locks/) in `distributed-locking/main.go`:

- Lock a resource on **N independent Redis nodes** in parallel with `SET NX PX`.
- Consider the lock held only if it was acquired on a **quorum** (`N/2 + 1`) of nodes *and* there is still time left after subtracting elapsed time and clock-drift allowance.
- Release with a Lua compare-and-delete so a lock is only removed by its owner (using a random token).
- Retry with jitter; clean up on all nodes when an attempt fails, since a reply may have been lost after a write.

The example in `main()` expects **five** Redis instances on `localhost:6379`–`6383`. Start them with:

```sh
for p in 6379 6380 6381 6382 6383; do
  docker run -d --rm --name redis-$p -p $p:6379 redis:7
done

go run ./distributed-locking
```

> A single Redis instance with a quorum-of-one is **not** a fault-tolerant lock. The demo uses five so node failures are survivable.

---

## 3. Event-driven messaging — `event-driven/`

Two Go binaries connected by Kafka:

| Component | Path | Role |
| --- | --- | --- |
| Producer | `event-driven/cmd/producer` | HTTP API (`POST /api/v1/comments`) that publishes each comment to the `comments` topic synchronously (`WaitForAll` acks) |
| Worker | `event-driven/cmd/worker` | Kafka **consumer group** (`comments-worker`) that decodes comments, logs them, and commits offsets |
| Shared model | `event-driven/internal/models` | `Comment` payload and topic name — the contract between both sides |

Start the broker (Kafka in KRaft mode, plus Kafka UI on <http://localhost:8080>):

```sh
cd event-driven
docker compose up -d
```

Then run each side in its own terminal:

```sh
go run ./cmd/worker
go run ./cmd/producer
```

Produce a message:

```sh
curl -X POST localhost:3000/api/v1/comments \
  -H 'Content-Type: application/json' \
  -d '{"text":"hello event-driven world"}'
```

The worker logs the partition, offset, and text. Because offsets are committed under the consumer group, restarting the worker resumes where it left off instead of replaying the topic. The worker also marks unparseable messages as consumed so a single bad record cannot block a partition forever, and it shuts down gracefully on `SIGINT`/`SIGTERM`.

---

## 4. Distributed cache — `hashing/`

A multi-process key/value cache. Each node runs its own HTTP server and in-memory map; the client hashes a key with [`lafikl/consistent`](https://github.com/lafikl/consistent) to pick the owner node, then sends `Set`, `Get`, or `Delete` to that node over HTTP.

```sh
cd hashing

# three terminals:
go run ./cmd/node -id node-a -addr :8081
go run ./cmd/node -id node-b -addr :8082
go run ./cmd/node -id node-c -addr :8083

# fourth terminal:
go run .
```

There is **no replication, persistence, TTL, or node discovery** in this version. Adding or removing a node changes key ownership, but existing values stay where they were and are not migrated. See [`hashing/README.md`](hashing/README.md) for the request flow, HTTP API, client errors, and limitations.

---

## 5. HTTP and gRPC orders — `gRPC/`

Two Go services handle order requests. `kitchen` accepts HTTP on port `1000` and calls `orders` over gRPC on port `9000`. The orders service stores data in memory.

```sh
cd gRPC
make generate
make build
```

Run each service in a separate terminal:

```sh
make run-orders
make run-kitchen
```

Create an order and read a customer's orders through the HTTP API:

```sh
curl -X POST localhost:1000/orders \
  -H 'Content-Type: application/json' \
  -d '{"customer_id":42,"product_id":7,"quantity":3}'

curl 'localhost:1000/orders?customer_id=42'
```

The numbered comments in `kitchen/main.go`, `orders/grpc.go`, and `orders/service.go` trace the request through the HTTP handler, gRPC handler, and service.

---

## License

No license file is included.
