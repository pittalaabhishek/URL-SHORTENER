Version 1 — Basic

In-memory map
Base62 encoding from DB ID
Simple POST/GET endpoints
No scaling logic

Version 2 — Persistence

Postgres/MySQL
Unique constraint on shortURL
Proper indexes
Basic analytics counter

Version 3 — Performance Layer

Redis cache for hot URLs
Async click logging (goroutines or channel-based worker)

Version 4 — Scaling Simulation

Sharding logic (mocked)
ID generation strategy (Snowflake or DB auto-inc vs hash)
Handle hot keys

Version 5 — Production Concerns

Rate limiting
Observability (logging + metrics)
Graceful shutdown
Load testing