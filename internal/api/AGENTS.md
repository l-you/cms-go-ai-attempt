# API composition root

Wire public transport, application ports and allowed PostgreSQL/Ory-public/S3-signing adapters.
Keep worker/provider effects and Ory Admin outside this package and the public API binary.

Verify the expected local schema before opening the listener. HTTP readiness depends only on
PostgreSQL/revision state. Shutdown drains readiness and bounds in-flight requests before closing
the pool. Logs contain no configuration dumps, raw errors from secret-bearing adapters or payloads.
