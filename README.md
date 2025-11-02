# go-jetqueue

A tiny, production-style **job queue** in Go built on **NATS JetStream**.  
It demonstrates a real-world pattern you’d use in backend/services work:

**HTTP API → Queue (JetStream) → Worker(s)**

Use it to submit jobs (e.g., `"email"`, `"thumbnail"`) via REST.  
Jobs are persisted in JetStream, **retried with backoff**, and **ACKed** on success. Failed messages can be **dead-lettered**.

---

## 🚀 Why this exists

Modern backends often decouple request handling from background work.  
This project shows how to do that cleanly with:

- **Go concurrency** and simple code layout  
- **Reliable messaging** (ack/retry, idempotency, dead-letter queue)  
- **Containerized deployment** (Docker Compose) that you can extend to Kubernetes  

It’s a great portfolio piece — and a solid foundation for queue-backed services.

---

## 🏗 Architecture

         +--------------------+
         |   REST API (Go)    |  POST /v1/jobs
         +---------+----------+
                   |
                   v   publish (MsgID for idempotency)
             +----------- JetStream -----------+
             |   Stream: JOBS                  |
             |   Subjects: jobs.submit, jobs.dlq|
             +----------------+-----------------+
                              |
                              v   durable consumer (retry/backoff)
                      +-------+--------+
                      |   Worker (Go)  |
                      |  handle(job)   |
                      +-------+--------+
                              |
                success  ---> ACK
                failure  ---> NAK (retry) → DLQ after max

---

## ✨ Features

- **REST API** to submit jobs (`POST /v1/jobs`)
- **JetStream** stream `JOBS` with subjects: `jobs.submit`, `jobs.dlq`
- **Durable consumer** with **retry + backoff** and **MaxDeliver**
- **Idempotent publishes** via `WithMsgID` (duplicate detection)
- **DLQ publishing** for permanently failed jobs
- Clean, **production-ready layout** for Go microservices

---

## 🔌 Endpoints

### `GET /healthz`
Health probe. Returns `ok`.

### `POST /v1/jobs`
Submit a job.

**Request:**
```json
{
  "type": "email",
  "payload": { "to": "user@example.com" },
  "idempotency_key": "optional-string"
}