# Pismo Code Assessment

REST API for managing customer accounts and financial transactions.

## Tech Stack

- **Go 1.25** with chi router
- **PostgreSQL 16** with pgx driver
- **sqlc** for type-safe SQL query generation
- **golang-migrate** for database migrations
- **testify** for unit tests + **testcontainers** for integration tests
- **Swagger/OpenAPI** via swag

## Quick Start (Docker)

```bash
docker compose up --build
```

The API will be available at `http://localhost:8080`.

Swagger UI: `http://localhost:8080/swagger/index.html`

## Local Development

### Prerequisites

- Go 1.25+
- PostgreSQL 16+
- Docker (for integration tests)

### Setup

1. Start PostgreSQL:

```bash
docker compose up postgres -d
```

2. Run the API:

```bash
make run
```

Migrations are applied automatically on startup.

### Running Tests

Unit tests only:

```bash
make test-unit
```

All tests (requires Docker for testcontainers):

```bash
make test
```

With coverage report:

```bash
make coverage
```

### Code Generation

Regenerate sqlc code after modifying SQL queries:

```bash
make sqlc
```

Regenerate Swagger docs after modifying handler annotations:

```bash
make swagger
```

## API Endpoints

### Accounts

| Method | Path               | Description       |
|--------|--------------------|-------------------|
| POST   | `/accounts`        | Create account    |
| GET    | `/accounts/:id`    | Get account by ID |

### Transactions

| Method | Path             | Description          |
|--------|------------------|----------------------|
| POST   | `/transactions`  | Create transaction   |

### Examples

**Create Account:**

```bash
curl -X POST http://localhost:8080/accounts \
  -H "Content-Type: application/json" \
  -d '{"document_number": "12345678900"}'
```

**Get Account:**

```bash
curl http://localhost:8080/accounts/1
```

**Create Transaction:**

```bash
curl -X POST http://localhost:8080/transactions \
  -H "Content-Type: application/json" \
  -d '{"account_id": 1, "operation_type_id": 4, "amount": 123.45}'
```

## Architecture

```mermaid
flowchart TB
    Client([HTTP Client]) -->|JSON| Router

    subgraph API ["cmd/api"]
        Router[chi Router<br/>+ Middleware]
    end

    subgraph Handlers ["internal/handler"]
        AH[AccountHandler]
        TH[TransactionHandler]
    end

    subgraph Services ["internal/service"]
        AS[AccountService]
        TS[TransactionService]
    end

    subgraph Domain ["internal/domain"]
        E[Entities]
        I[Interfaces]
        DE[Domain Errors]
    end

    subgraph Repos ["internal/repository"]
        AR[AccountRepo]
        OR[OperationTypeRepo]
        TR[TransactionRepo]
    end

    subgraph DB ["PostgreSQL"]
        ACC[(accounts)]
        OPS[(operation_types)]
        TXN[(transactions)]
    end

    Router --> AH & TH
    AH --> AS
    TH --> TS
    AS -.->|implements| I
    TS -.->|implements| I
    AS --> AR
    TS --> AR & OR & TR
    AR --> ACC
    OR --> OPS
    TR --> TXN
```

### Request Flow

```mermaid
sequenceDiagram
    participant C as Client
    participant H as Handler
    participant S as Service
    participant R as Repository
    participant DB as PostgreSQL

    C->>H: POST /transactions<br/>{"account_id": 1, "operation_type_id": 1, "amount": 50}
    H->>H: Parse & validate JSON
    H->>S: Create(input)
    S->>S: Validate amount > 0
    S->>R: GetAccountByID(1)
    R->>DB: SELECT ... WHERE account_id = 1
    DB-->>R: account row
    R-->>S: domain.Account
    S->>R: GetOperationTypeByID(1)
    R->>DB: SELECT ... WHERE operation_type_id = 1
    DB-->>R: operation_type row (is_debit=true)
    R-->>S: domain.OperationType
    S->>S: amount = -50 (debit)
    S->>R: CreateTransaction(tx)
    R->>DB: INSERT INTO transactions ... RETURNING ...
    DB-->>R: transaction row
    R-->>S: domain.Transaction
    S-->>H: domain.Transaction
    H-->>C: 201 Created<br/>{"transaction_id": 1, "amount": "-50", ...}
```

## Project Structure

```
cmd/api/            Entry point, main.go with graceful shutdown
internal/
  config/           Environment-based configuration
  domain/           Entities, interfaces, domain errors
  handler/          HTTP handlers, router, middleware
  service/          Business logic
  repository/       Data access layer (sqlc-backed)
    sqlcgen/        Generated code (do not edit)
db/
  migrations/       SQL migration files
  queries/          SQL queries for sqlc
docs/               Generated Swagger files
```

## Environment Variables

| Variable      | Default                                              | Description         |
|---------------|------------------------------------------------------|---------------------|
| `PORT`        | `8080`                                               | HTTP server port    |
| `DATABASE_URL`| `postgres://pismo:pismo@localhost:5432/pismo?sslmode=disable` | PostgreSQL connection string |
