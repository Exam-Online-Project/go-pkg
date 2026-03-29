# go-pkg

Shared Go module for **ExamOnline** microservices.

## Packages

| Package | Description |
|---------|-------------|
| `logger` | Structured logging (zap wrapper) |
| `database` | PostgreSQL connection & transaction helper (sqlx) |
| `config` | YAML + env config loading (viper) with common config structs |
| `messaging` | Kafka producer & consumer (IBM/sarama) |
| `outbox` | Transactional Outbox domain + relay |
| `inbox` | Inbox domain + processor |
| `schema` | Shared Kafka topics & event type constants |

## Installation

```bash
# Set private module access
export GOPRIVATE=github.com/minhducta/*

# Add to your service
go get github.com/minhducta/go-pkg@latest
```

## Usage

```go
import (
    "github.com/minhducta/go-pkg/logger"
    "github.com/minhducta/go-pkg/database"
    "github.com/minhducta/go-pkg/config"
    "github.com/minhducta/go-pkg/messaging"
    "github.com/minhducta/go-pkg/outbox"
    "github.com/minhducta/go-pkg/inbox"
    "github.com/minhducta/go-pkg/schema"
    userevents "github.com/minhducta/go-pkg/schema/user"
)
```

## Versioning

This module follows [Semantic Versioning](https://semver.org/).

```bash
git tag v0.1.0
git push origin v0.1.0
```

Services update via:

```bash
go get github.com/minhducta/go-pkg@v0.1.0
```

## Dependencies

- Go 1.26
- `github.com/IBM/sarama` v1.47.0
- `go.uber.org/zap` v1.27.1
- `github.com/jmoiron/sqlx` v1.4.0
- `github.com/lib/pq` v1.11.2
- `github.com/spf13/viper` v1.21.0
- `github.com/google/uuid` v1.6.0
