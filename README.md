# User Management API

A RESTful API built with Go that manages users with their names and dates of birth, calculating ages dynamically.

## Tech Stack

- [GoFiber](https://gofiber.io/) - Web framework
- PostgreSQL - Database
- [SQLC](https://sqlc.dev/) - Type-safe SQL in Go
- [Uber Zap](https://github.com/uber-go/zap) - Logging
- [go-playground/validator](https://github.com/go-playground/validator) - Input validation

## Prerequisites

- Go 1.21 or later
- PostgreSQL
- Docker (optional)

## Setup

1. Install Go:
   - Download from https://golang.org/dl/
   - Follow installation instructions for your OS

2. Install PostgreSQL:
   ```sh
   # Example for Ubuntu
   sudo apt-get update
   sudo apt-get install postgresql postgresql-contrib
   ```

3. Create database:
   ```sql
   CREATE DATABASE userapi;
   ```

4. Install migration tool:
   ```sh
   go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
   ```

5. Run migrations:
   ```sh
   migrate -database "postgresql://postgres:postgres@localhost:5432/userapi?sslmode=disable" -path db/migrations up
   ```

6. Install dependencies:
   ```sh
   go mod download
   ```

## Environment Variables

- `PORT` - Server port (default: 3000)
- `DATABASE_URL` - PostgreSQL connection string (default: postgresql://postgres:postgres@localhost:5432/userapi?sslmode=disable)

## Running the Application

### Local Development

```sh
go run cmd/server/main.go
```

### Using Docker

```sh
docker build -t userapi .
docker run -p 3000:3000 userapi
```

## API Endpoints

### Create User
```http
POST /users
Content-Type: application/json

{
    "name": "Alice",
    "dob": "1990-05-10"
}
```

### Get User
```http
GET /users/:id
```

### List Users
```http
GET /users
```

### Update User
```http
PUT /users/:id
Content-Type: application/json

{
    "name": "Alice Updated",
    "dob": "1991-03-15"
}
```

### Delete User
```http
DELETE /users/:id
```

## Features

- RESTful API endpoints for CRUD operations
- Dynamic age calculation
- Input validation
- Request logging with request ID
- Clean error handling
- Docker support
- Structured logging with Uber Zap

## Project Structure

```
.
├── cmd/
│   └── server/
│       └── main.go
├── config/
├── db/
│   ├── migrations/
│   ├── sqlc/
│   └── queries/
└── internal/
    ├── handler/
    ├── repository/
    ├── service/
    ├── routes/
    ├── middleware/
    ├── models/
    └── logger/
```