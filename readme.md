# ecommerce-api-go

REST API for an e-commerce backend written in Go with PostgreSQL and JWT authentication.

## Stack

- Go (`net/http` standard library routing)
- PostgreSQL (`jmoiron/sqlx`, `lib/pq`, `rubenv/sql-migrate`)
- Custom HS256 JWT auth & `bcrypt` password hashing
- Docker

## Structure

```text
cmd/            Server bootstrap and dependency wiring
config/         Environment configuration loader
domain/         Core entities (user, product, category, cart, order, etc.)
infra/db/       Postgres connection and migration runner
migrations/     SQL up/down migrations
repo/           PostgreSQL repositories
rest/           HTTP server, middleware, and resource handlers
user/, product/, category/, cart/, order/   Service layer and ports
util/           JWT, bcrypt, response, and context helpers
```

## Setup

Create a `.env` file in the project root:

```env
VERSION=1.0.0
SERVICE_NAME=ECOMMERCE
HTTP_PORT=8080
JWT_SECRET_KEY=your-secret-key
AUTH_CONTEXT_KEY=auth_context_key

DB_HOST=localhost
DB_PORT=5432
DB_NAME=ecommerce
DB_USER=postgres
DB_PASSWORD=postgres
DB_ENABLE_SSL_MODE=false
```

Run locally (migrations run automatically on startup):

```bash
go run .
```

Or build with Docker:

```bash
docker build -t ecommerce-api-go .
docker run --env-file .env -p 8080:8080 ecommerce-api-go
```

## Endpoints

**Auth & Users**
- `POST /auth/register` — Register user
- `POST /auth/login` — Login and get JWT
- `PUT /auth/status-change` — Update user role (auth)
- `GET /users` — List users (auth)
- `GET /users/{id}` — Get user by ID

**Categories**
- `GET /categories`, `GET /categories/{id}`
- `POST /categories`, `PUT /categories/{id}`, `DELETE /categories/{id}`

**Products**
- `GET /products`, `GET /products/{id}`
- `POST /products`, `PUT /products/{id}`, `DELETE /products/{id}` (auth)

**Carts**
- `GET /carts`, `GET /carts/{id}`
- `POST /carts`, `PUT /carts/{id}`, `DELETE /carts/{id}`

**Orders** *(auth required)*
- `GET /orders`, `GET /orders/{id}`
- `POST /orders`, `PUT /orders/{id}`, `DELETE /orders/{id}`
