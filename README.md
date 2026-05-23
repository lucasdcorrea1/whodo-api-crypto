# whodo-api-crypto

[![Go](https://img.shields.io/badge/Go-1.22-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![MySQL](https://img.shields.io/badge/MySQL-8-4479A1?logo=mysql&logoColor=white)](https://www.mysql.com/)
[![License](https://img.shields.io/badge/license-MIT-green.svg)](LICENSE)

Token/blockchain microservice for the **Whodo** SaaS platform. Issues, validates, and persists tokenized assets backed by a blockchain layer, with JWT-based access control aligned with `whodo-api-auth`.

> Part of the [Whodo](https://whodo.com.br/) microservices suite. Module path: `whodo-token`.

## Architecture

```
.
├── cmd/                 # Service entry point
├── internal/
│   ├── blockchain/      # Blockchain integration layer
│   ├── config/          # Configuration loaders
│   ├── domain/          # Domain entities and contracts
│   ├── interfaces/      # Adapters (HTTP, MQ)
│   ├── persistence/     # Repository implementations
│   └── usecase/         # Use case definitions
├── shared/              # Cross-cutting helpers
├── go.mod / go.sum      # Module manifest and lockfile
```

## Tech stack

| Layer            | Tool                                                     |
| ---------------- | -------------------------------------------------------- |
| Language         | Go 1.22                                                  |
| Database         | MySQL 8                                                  |
| Auth             | JWT (aligned with `whodo-api-auth`)                      |
| Blockchain       | Custom integration under `internal/blockchain/`          |

## Requirements

- [Go](https://go.dev/dl/) **1.22+**
- A running MySQL 8 instance
- Shared JWT secret with `whodo-api-auth`

## Getting started

```bash
git clone https://github.com/lucasdcorrea1/whodo-api-crypto.git
cd whodo-api-crypto
cp .env.example .env  # edit with your values
go run ./cmd
```

## Environment variables

```env
PORT=8051
DB_DSN="user:password@tcp(host:3306)/whodotoken?parseTime=true"
JWT_SECRET=replace-with-the-same-secret-used-by-whodo-api-auth
JWT_ISSUER=whodo
JWT_AUDIENCE=clientes
JWT_API_VALIDATOR_URL=
CORS_ORIGIN=http://localhost:3001
```

> Use a strong, randomly generated `JWT_SECRET` — and make sure it matches the one configured in `whodo-api-auth`.

## Author

**Lucas Damas Correa**
- GitHub: [@lucasdcorrea1](https://github.com/lucasdcorrea1)
- LinkedIn: [lucas-damas](https://www.linkedin.com/in/lucas-damas/)
