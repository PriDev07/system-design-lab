
# Online / Offline Indicator System

> System Design Masterclass — Arpit Bhayani
> Topic: Designing a Scalable Online / Offline Presence System
> Practical Implementation: Go (Golang)

## 1. Problem Statement

Design a system that can tell whether a user is currently online or offline.

Examples:

- WhatsApp: Shows whether a user is online.
- Instagram: Shows activity status.
- Discord: Shows online, idle, and offline status.

### Functional Requirements

1. A user should be able to see whether another user is online.
2. The system should detect when a user goes offline.
3. The system should automatically update presence when a user disconnects or becomes inactive.

### Non-Functional Requirements

1. High availability.
2. Low latency.
3. Horizontal scalability.
4. Efficient storage utilization.
5. Ability to handle millions of concurrent users.

---

## 2. Approaches to System Design

Two approaches discussed in the session:

### A. Spiral Approach

Start with a simple solution and gradually improve it.

- Start with basic functionality.
- Identify bottlenecks.
- Improve the architecture.
- Repeat until the system meets requirements.

### B. Incremental Approach

Build the system in independent stages, adding functionality and capabilities step by step.

Each stage adds a new capability to the existing system.

**Key takeaway:** Don't try to design the perfect architecture in the first attempt. Start simple and evolve the system based on identified bottlenecks.

---

## 3. Initial Approach: Store Online / Offline Status

The simplest approach is to maintain a database entry for every user.

Example:

| user_id | status  |
| ------- | ------- |
| 101     | online  |
| 102     | offline |
| 103     | online  |

The status can initially be represented using a Boolean value.

### Storage Estimation

Assume:

- 1 billion registered users.
- `user_id` = 64-bit integer = 8 bytes.
- `status` = Boolean.

A simplified calculation:

1 billion × 8 bytes = 8 GB for user IDs alone.

If we assume 8 bytes for each status representation as well:

1 billion × 16 bytes = 16 GB.

These are raw estimates. Actual storage depends on the database, indexing, metadata, replication, and serialization overhead.

**Problem:** Storing offline entries is unnecessary if the only thing we need to know is which users are online.

---

## 4. Optimization 1: Store Only Online Users

Instead of maintaining both online and offline records, store only online users.

- User connects → Insert online entry.
- User disconnects → Delete online entry.
- User is absent from the store → Consider offline.

This reduces the amount of stored data when the number of active users is much smaller than the total registered user base.

### Architecture

```mermaid
flowchart TD
    A[User] --> B[Presence API]
    B --> C{Connection Status}
    C -->|Online| D[Insert Online Entry]
    C -->|Offline| E[Delete Online Entry]
    D --> F[(Database)]
    E --> F
    G[Other User] --> H[Check Presence API]
    H --> F
    F --> H
```

### How do we delete offline entries?

Two approaches:

**Approach 1: Cron Job**

Run a scheduled background job that periodically checks and deletes stale online entries.

Disadvantages:

- Requires background processing.
- Offline detection is delayed until the next cleanup.
- Large cleanup operations can create load spikes.

**Approach 2: TTL (Time To Live)**

Use a storage system that supports expiration.

For example:

- Redis: Key expiration using `EXPIRE` or `SET ... EX`.
- DynamoDB: TTL-based item expiration.

Redis is particularly useful because it supports fast reads, writes, and automatic key expiration.

Note: DynamoDB TTL deletion is asynchronous and isn't guaranteed to happen at the exact expiration time.

---

## 5. Optimization 2: Heartbeat Mechanism

A problem with the previous approach:

What happens if a user closes the browser, loses internet connectivity, or the application crashes?

The system might never receive a disconnect event.

### Solution: Heartbeats

Instead of depending entirely on disconnect events, the client periodically sends a heartbeat to indicate that it is still active.

Example:

- Heartbeat interval = 10 seconds.
- User sends a heartbeat every 10 seconds.
- Server updates the user's last-seen timestamp.
- If no heartbeat is received within the allowed timeout, the user is considered offline.

### Example

```text
User 101:

10:00:00 -> Heartbeat received
10:00:10 -> Heartbeat received
10:00:20 -> Heartbeat received
10:00:30 -> Heartbeat received

If no heartbeat arrives before the expiry threshold,
the user is considered offline.
```

We can use a TTL of 30 seconds for a 10-second heartbeat interval as an illustrative starting point.

The timeout should account for network delays, scheduling delays, and temporary packet loss.

### Heartbeat Architecture

```mermaid
sequenceDiagram
    participant C as Client
    participant API as Presence API
    participant R as Redis

    C->>API: Heartbeat (every 10 seconds)
    API->>R: SET user:101 online EX 30
    R-->>API: OK
    API-->>C: Acknowledgement

    Note over C,R: If heartbeats stop, Redis key expires

    R->>R: Key expires automatically
    Note over R: User is considered offline
```

### Why Heartbeats Instead of Boolean Status?

A Boolean only tells us the last recorded status.

A heartbeat-based system tells us whether the user has recently demonstrated activity.

This makes failure detection possible even when a client disappears unexpectedly.

---

## 6. Scalability: Request Rate Estimation

Assumptions:

- Heartbeat interval = 10 seconds.
- Active users = 1 million.

Requests generated by one user:

60 / 10 = 6 heartbeats per minute.

Requests generated by 1 million active users:

1,000,000 × 6 = 6 million heartbeats per minute.

Therefore:

6,000,000 / 60 = 100,000 requests per second.

**Important:** 100K requests/second is a significant workload. A single application server or database instance should not be assumed to handle it without benchmarking.

---

## 7. Optimization 3: Database Connection Pooling

### Problem

Creating a new database connection for every request is expensive.

Establishing a TCP connection involves a handshake. Secure connections can additionally involve a TLS handshake.

If every heartbeat creates a fresh connection, connection establishment overhead becomes significant.

### Solution: Connection Pooling

Maintain a pool of reusable database connections.

Instead of creating a connection for every heartbeat:

1. Create a few initial connections.
2. Keep them available for reuse.
3. When a request arrives, acquire an available connection.
4. Execute the database operation.
5. Return the connection to the pool.
6. Create more connections when necessary, subject to a configured limit.

### Example Configuration

Illustrative configuration:

| Parameter                |      Value |
| ------------------------ | ---------: |
| Initial connections      |       3–5 |
| Maximum open connections |        100 |
| Maximum idle time        | 10 minutes |

These are example values, not universal production recommendations.

### Connection Pool Architecture

```mermaid
flowchart TD
    A[Heartbeat Requests] --> B[Application Server]
    B --> C[Connection Pool]
    C --> D[Connection 1]
    C --> E[Connection 2]
    C --> F[Connection 3]
    C --> G[Connection N]
    D --> H[(Database)]
    E --> H
    F --> H
    G --> H
```

### Important Concepts

- Minimum idle connections: Maintain some ready-to-use connections.
- Maximum open connections: Limit the number of concurrent connections.
- Maximum idle time: Close connections that have remained idle for too long.
- Connection reuse: Avoid establishing a new connection for every operation.

### Important Distinction

Connection pooling optimizes database connection management. It does not reduce the actual number of heartbeat requests.

Other optimizations, such as batching, pipelining, and reducing unnecessary writes, can address request and write amplification.

---

## 8. Distributed Systems Connection: Failure Detection

A heartbeat mechanism is also a fundamental concept in distributed systems.

Consider two servers:

- Server A monitors Server B.
- Server B periodically sends heartbeat messages.
- Server A detects whether Server B is alive based on heartbeat arrivals.

If heartbeats stop arriving, Server A may suspect Server B has failed.

However, there is an important distinction:

**Failure suspicion is not proof of failure.**

The server may be:

- Temporarily disconnected.
- Experiencing high network latency.
- Under heavy CPU load.
- Restarting.
- Actually unavailable.

This is why distributed systems use timeouts and failure detectors rather than assuming that missing messages always mean a server has crashed.

The same concept applies to online/offline presence systems.

---

## 9. Why WebSockets?

For a real-world presence system, WebSockets are often a natural choice.

Instead of repeatedly creating HTTP requests, clients establish persistent connections with the server.

The server can then:

- Detect connection closures.
- Receive application-level heartbeats.
- Push presence updates to other clients.
- Reduce repeated HTTP request overhead.

For this learning exercise, we are using periodic HTTP heartbeats to understand the underlying concepts independently.

---

## 10. Go Implementation Roadmap

Implement the system incrementally.

| Phase | Implementation              | Learning Objective             |
| ----- | --------------------------- | ------------------------------ |
| 1     | Basic HTTP API              | Understand presence management |
| 2     | Periodic heartbeat          | Understand liveness detection  |
| 3     | Redis + TTL                 | Automatic expiration           |
| 4     | Database connection pooling | Connection reuse               |
| 5     | Concurrent clients          | Concurrency and load testing   |
| 6     | WebSockets                  | Persistent connections         |
| 7     | Distributed deployment      | Horizontal scalability         |

### Suggested Go Project Structure

```text
implementations/
│
├── 01-basic/
│   ├── main.go
│   └── README.md
│
├── 02-heartbeat/
│   ├── main.go
│   └── README.md
│
├── 03-redis-ttl/
│   ├── main.go
│   ├── redis.go
│   ├── handlers.go
│   └── README.md
│
└── 04-connection-pooling/
    ├── main.go
    ├── database.go
    └── README.md
```

### Phase 1: Basic Presence API

Implement:

- `POST /heartbeat`
- `GET /presence/{user_id}`
- `POST /offline`

Use an in-memory Go map initially.

### Phase 2: Heartbeat Mechanism

Implement a client that sends a heartbeat every 10 seconds.

Use a timestamp to determine whether the user is still active.

### Phase 3: Redis TTL

Replace the in-memory map with Redis.

Suggested key format:

```text
presence:{user_id}
```

On every heartbeat:

```text
SET presence:101 online EX 30
```

Redis automatically expires the key if it isn't refreshed.

### Phase 4: Connection Pooling

Use Go's `database/sql` connection pool if implementing a SQL-backed version.

Important configuration methods:

```go
db.SetMaxOpenConns(100)
db.SetMaxIdleConns(5)
db.SetConnMaxIdleTime(10 * time.Minute)
```

Remember that Redis clients also manage reusable connections internally. Avoid creating a new Redis client for every heartbeat.

---

## 11. Questions to Test My Understanding

1. Why is storing only online users more efficient than storing both online and offline users?
2. Why do we need heartbeats instead of relying only on disconnect events?
3. If the heartbeat interval is 10 seconds, why might we choose a TTL of 30 seconds?
4. How many requests per second are generated by 10 million active users with a 10-second heartbeat interval?
5. Why is connection pooling better than opening a new connection for every request?
6. Does connection pooling reduce the total number of heartbeat requests?
7. What happens if a user's heartbeat is delayed due to network latency?
8. Why is Redis TTL useful for presence management?
9. Why is DynamoDB TTL not suitable when exact expiration timing is required?
10. How would you scale the system to support 100 million concurrent active users?

---

## 12. Key Takeaways

- Spiral and incremental approaches help evolve system architecture.
- Store only the information needed to answer the business question.
- Heartbeats help detect inactive or disconnected users.
- TTL eliminates the need for explicit per-user cleanup jobs.
- Always estimate request volume before choosing infrastructure.
- Connection pooling reduces connection establishment overhead.
- Heartbeats and failure detection are closely related distributed systems concepts.
- WebSockets are a natural option for production real-time presence systems.

**Revision principle:** Every optimization should solve a specific bottleneck. Understand the problem first, then introduce the optimization.
