# Notification Dispatch System

## Project Overview

A Go-based notification dispatch service that accepts messages via a REST API and fans them out to all users subscribed to the message's category through multiple channels (SMS, email, push). All dispatch attempts are audit-logged with status and retry details, and the system is designed to be fault-tolerant — a failure on one channel never blocks other users or channels.

---

## Architecture

```
Routes → Controllers → Services → Repositories
```

| Layer | Responsibility |
|-------|---------------|
| Routes | URL mapping, middleware wiring |
| Controllers | HTTP parsing, response encoding, error mapping |
| Services | Business logic, orchestration |
| Repositories | All DB access via GORM |

Folder layout:
```
src/
├── controllers/
├── services/
│   └── notification/      # Strategy pattern implementations
├── repositories/
├── interfaces/            # Contracts (Dependency Inversion)
├── models/
├── dtos/
├── errors/                # Sentinel errors
├── middleware/
├── routes/
└── tests/
```

---

## Design Patterns

| Pattern | Where | Why |
|---------|-------|-----|
| **Strategy** | `src/services/notification/` — `SMSChannel`, `EmailChannel`, `PushChannel` + `NotificationDispatcher` | Selects the right delivery channel at runtime without conditionals. New channels are added by implementing `NotificationChannel` and calling `dispatcher.Register`. |
| **Repository** | `src/repositories/` behind `src/interfaces/repositories.go` | Decouples persistence from business logic; DB can be swapped without touching services. |
| **Dependency Injection** | Constructors in `cmd/server/main.go` | All dependencies are assembled at the top of main and injected downward; nothing creates its own dependencies. |

---

## API Endpoints

| Method | Path | Description | Example |
|--------|------|-------------|---------|
| `POST` | `/messages` | Send a message to all subscribers of a category | `curl -X POST http://localhost:8080/messages -H 'Content-Type: application/json' -d '{"category_name":"Sports","body":"Big game tonight!"}'` |
| `GET` | `/logs` | Get paginated notification logs | `curl 'http://localhost:8080/logs?limit=20&offset=0'` |
| `GET` | `/categories` | List all available categories | `curl http://localhost:8080/categories` |
| `GET` | `/health` | Health check | `curl http://localhost:8080/health` |
| `GET` | `/healthz` | Health check (alias) | `curl http://localhost:8080/healthz` |

**Paginated log response shape:**
```json
{
  "items": [...],
  "total": 42,
  "limit": 20,
  "offset": 0
}
```

---

## Running

### Docker (recommended)

```bash
docker-compose up --build
```

The app will be available at http://localhost:8080.

### Local development

```bash
# Copy and configure env
cp .env.example .env

# Start a Postgres instance separately (or point .env at one)
go run ./cmd/server
```

---

## Testing

```bash
go test ./... -race -cover
```

All tests are unit tests and run without a database — all external dependencies are replaced with in-memory mocks.

---

## Notification Channels

SMS, email, and push channels are currently mocked (they log the action and return nil). To add a real channel:

1. Create a new file in `src/services/notification/`, e.g. `slack_channel.go`.
2. Implement the `interfaces.NotificationChannel` interface:
   ```go
   func (s *SlackChannel) ChannelName() string { return "slack" }
   func (s *SlackChannel) Send(ctx context.Context, user models.User, msg models.Message) error { ... }
   ```
3. Register it in `cmd/server/main.go`:
   ```go
   dispatcher.Register(notification.NewSlackChannel())
   ```
4. Add `"slack"` to any user's `Channels` slice in the seeder.

No existing code needs to change (Open/Closed Principle).

---

## Fault Tolerance

Every notification dispatch is retried up to **3 times** with **exponential backoff** (100 ms, 200 ms, 400 ms between attempts):

- If a channel succeeds on any attempt, a log entry is written with `status="sent"` and the actual number of attempts.
- If all 3 attempts fail, a log entry is written with `status="failed"` and the last error message.
- Log persistence failures are logged to stderr and never crash the server.
- A failure on one channel or one user never blocks others.
