# System Design Lab: Online / Offline Indicator

Four progressively improved Go implementations.

## Requirements

- Go 1.23+
- Docker Desktop (for Redis and PostgreSQL phases)

## Run Phase 1

```bash
go run ./01-basic
```

Try:

```bash
curl -X POST localhost:8081/online/101
curl localhost:8081/presence/101
curl -X POST localhost:8081/offline/101
```

## Run Phase 2

```bash
go run ./02-heartbeat
```

Try:

```bash
curl -X POST localhost:8082/heartbeat/101
curl localhost:8082/presence/101
```

The heartbeat timeout is 30 seconds. Send another heartbeat before it expires.

## Run Phase 3 (Redis TTL)

Start Redis:

```bash
docker run --rm --name presence-redis -p 6379:6379 -d redis:7
```

Then:

```bash
go run ./03-redis-ttl
```

Try:

```bash
curl -X POST localhost:8083/heartbeat/101
curl localhost:8083/presence/101
```

The key expires after 30 seconds without another heartbeat.

## Run Phase 4 (PostgreSQL + connection pool)

Start PostgreSQL:

```bash
docker run --rm --name presence-postgres \
  -e POSTGRES_PASSWORD=postgres \
  -e POSTGRES_USER=postgres \
  -e POSTGRES_DB=presence \
  -p 5432:5432 -d postgres:16
```

Create the table:

```bash
docker exec -i presence-postgres psql -U postgres -d presence < 04-connection-pooling/schema.sql
```

Run the API:

```bash
DATABASE_URL='postgres://postgres:postgres@localhost:5432/presence?sslmode=disable' go run ./04-connection-pooling
```

Try:

```bash
curl -X POST localhost:8084/heartbeat/101
curl localhost:8084/presence/101
```

## Important learning notes

- Phase 1 stores current status in process memory. Restarting the server loses all data.
- Phase 2 stores last-heartbeat timestamps in process memory and marks stale users offline.
- Phase 3 uses Redis expiration. Redis removes expired keys eventually; treat a missing key as offline.
- Phase 4 uses PostgreSQL to demonstrate `database/sql` connection pooling. This is a separate storage design from Redis TTL.
- Connection pooling reuses database connections. It does not reduce the number of heartbeat HTTP requests.
- These are educational examples, not production-ready services. They omit authentication, rate limiting, metrics, robust shutdown, and multi-instance coordination.

## Suggested order

Run one phase at a time. Read the code, run the curl commands, change a value, and observe the behavior before moving on.
