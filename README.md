# GoQueue

A high-performance distributed job queue engine built in Go, backed by PostgreSQL. Built from scratch to demonstrate production-grade backend engineering — no job queue libraries used.

Instead of making users wait for slow operations (sending emails, processing files, calling external APIs), applications submit a job to GoQueue and get an ID back immediately. Workers process jobs concurrently in the background.

## Architecture
```
Client → HTTP API → PostgreSQL → Dispatcher → Worker Pool → Job Handler
                                                    ↓
                                              Retry Engine
                                                    ↓
                                           Dead Letter Queue
```

## Features

- **Persistent storage** — PostgreSQL-backed, no jobs lost on restart
- **Concurrent workers** — configurable goroutine pool processes jobs simultaneously
- **Priority queuing** — higher priority jobs processed first, FIFO within same priority
- **Automatic retries** — exponential backoff with jitter on failure
- **Dead letter queue** — permanently failed jobs stored for inspection and requeue
- **Duplicate prevention** — `SELECT FOR UPDATE SKIP LOCKED` prevents two workers claiming the same job
- **Graceful shutdown** — in-flight jobs complete before server stops
- **Structured logging** — JSON logs throughout via `log/slog`
- **Single command setup** — entire stack runs via Docker Compose

## Tech Stack

- **Go** — core runtime, HTTP server, worker pool, dispatcher
- **PostgreSQL** — persistent job storage and worker coordination
- **Docker / Docker Compose** — containerized local deployment
- **pgx** — high performance PostgreSQL driver

## Quick Start

**Prerequisites:** Docker and Docker Compose
```bash
git clone https://github.com/CollinsRen/goqueue
cd goqueue
docker compose up
```

API available at `http://localhost:8080`.

## API Reference

### Submit a job
```bash
curl -X POST http://localhost:8080/jobs \
  -H "Content-Type: application/json" \
  -d '{
    "type": "send_email",
    "payload": {
      "to": "user@example.com",
      "subject": "Hello",
      "body": "World"
    },
    "priority": 1,
    "max_retries": 3
  }'
```

### Check job status
```bash
curl http://localhost:8080/jobs/<job-id>
```

### List jobs
```bash
curl http://localhost:8080/jobs?status=pending
curl http://localhost:8080/jobs?status=completed&limit=100
```

### Health check
```bash
curl http://localhost:8080/healthz
```

## Job Types

| Type | Description | Avg Duration |
|------|-------------|--------------|
| `send_email` | Simulates email delivery, 10% failure rate | 1-3s |
| `resize_image` | Simulates image processing, fails on dimensions > 5000px | 2-4s |
| `generate_report` | Simulates report generation, 15% failure rate | 3-8s |

## Job Lifecycle
```
[pending] → [claimed] → [running] → [completed]
                                  ↘ [failed] → retry → [pending]
                                                      ↘ [dead letter] (max retries exceeded)
```

## Load Testing
```bash
chmod +x loadtest.sh

# Run 100 jobs with 10 concurrent submitters (default)
./loadtest.sh

# Run 500 jobs with 20 concurrent submitters
./loadtest.sh 500 20
```

Sample output:
```
🚀 GoQueue Load Test
Submitting 100 jobs with concurrency 10
----------------------------------------
🧹 Clearing previous jobs...
✅ All 100 jobs submitted

📊 Polling results every 5 seconds...
[6s]  Pending: 91 | Running: 6  | Completed: 3   | Failed: 0
[11s] Pending: 82 | Running: 6  | Completed: 12  | Failed: 0
[27s] Pending: 52 | Running: 4  | Completed: 44  | Failed: 0
[72s] Pending: 0  | Running: 0  | Completed: 100 | Failed: 0
✅ Queue fully drained!
```

## Key Design Decisions

**Why PostgreSQL instead of Redis?**
Redis is faster but volatile. PostgreSQL gives durability — jobs survive server crashes and restarts. Many production systems (Shopify, GitHub) run job queues on PostgreSQL for exactly this reason.

**Why `SELECT FOR UPDATE SKIP LOCKED`?**
This pattern atomically claims a job and locks its row in a single query. Concurrent workers skip already-locked rows rather than waiting, enabling safe parallel job processing without an external lock manager.

**Why polling instead of LISTEN/NOTIFY?**
Polling is simpler to reason about and debug. PostgreSQL's `LISTEN/NOTIFY` would reduce dispatch latency and is a natural next step — the dispatcher is isolated enough that this swap requires no changes to other components.

**Why a fixed worker pool instead of spawning goroutines on demand?**
Unbounded goroutine spawning can exhaust memory under load. A fixed pool gives predictable resource consumption and applies natural backpressure — if all workers are busy, new jobs wait in the channel buffer.

## Performance

Tested on Apple M2, 10 workers, 500ms poll interval:
- 100 jobs processed in ~72 seconds
- Sustained throughput: ~1.4 jobs/sec per worker
- Zero duplicate executions across concurrent workers

**Known bottleneck:** The dispatcher claims one job per poll cycle. Under sustained load, queue depth grows faster than drain rate. Fix: claim N jobs per poll or reduce poll interval — both require no architectural changes.

## Project Structure
```
goqueue/
├── cmd/server/main.go              # Entry point, wires all components
├── internal/
│   ├── api/server.go               # HTTP server and route handlers
│   ├── store/
│   │   ├── store.go                # Interface + PostgreSQL implementation
│   │   └── migrations/             # SQL schema
│   ├── dispatcher/dispatcher.go    # Polling loop, job dispatch
│   ├── worker/
│   │   ├── pool.go                 # Goroutine pool, retry and DLQ logic
│   │   └── registry.go             # Job handler registration
│   ├── handlers/handlers.go        # Demo job implementations
│   └── models/job.go              # Job struct and status types
├── docker-compose.yml
├── Dockerfile
└── loadtest.sh

```

## Future Work

- `LISTEN/NOTIFY` to replace polling for lower dispatch latency
- Job scheduling — cron-style recurring jobs
- Web dashboard — live queue depth and throughput visualization
- Horizontal scaling — multiple GoQueue instances (SKIP LOCKED already supports this)
- Real job handlers — Whisper API for audio transcription, real email via SMTP
- Prometheus metrics endpoint
- Python client library