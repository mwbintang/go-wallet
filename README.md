# Go-Wallet

A RESTful API for managing user wallets and transactions built with Go. This service provides wallet balance management with secure transaction handling and database persistence.

## Features

- **Wallet Management**: Create and manage user wallets with balance tracking
- **Transactions**: Record withdrawal transactions with balance snapshots
- **Transaction Safety**: ACID-compliant transactions with row-level locking to prevent race conditions
- **Database Migrations**: Automated schema management using golang-migrate
- **Data Precision**: Uses decimal precision for financial calculations
- **UUID Support**: Unique identifiers for users and wallets

## Technology Stack

- **Language**: Go 1.24.0
- **HTTP Router**: [Chi Router](https://github.com/go-chi/chi) v5
- **Database**: PostgreSQL
- **Migrations**: [golang-migrate](https://github.com/golang-migrate/migrate)
- **Utilities**:
  - [google/uuid](https://github.com/google/uuid) - UUID generation and parsing
  - [shopspring/decimal](https://github.com/shopspring/decimal) - Precise decimal arithmetic
  - [lib/pq](https://github.com/lib/pq) - PostgreSQL driver
  - [godotenv](https://github.com/joho/godotenv) - Environment configuration

## Project Structure

```
.
├── cmd/server/              # Application entry point
│   └── main.go             # Server initialization and CLI commands
├── internal/
│   ├── config/             # Configuration management
│   ├── database/           # Database connection and migrations
│   │   ├── postgres.go     # PostgreSQL connection
│   │   ├── migrate.go      # Migration utilities
│   │   └── seed.go         # Database seeding
│   ├── helpers/            # Utility functions
│   │   └── response.go     # HTTP response helpers
│   ├── models/             # Data models
│   │   ├── user.go         # User model
│   │   ├── wallet.go       # Wallet model
│   │   └── transaction.go  # Transaction model
│   ├── modules/            # Feature modules
│   │   └── wallet/         # Wallet module
│   │       ├── handler.go  # HTTP request handlers
│   │       ├── service.go  # Business logic
│   │       ├── route.go    # Route definitions
│   │       └── dto.go      # Data transfer objects
│   └── repositories/       # Data access layer
│       ├── wallet_repository.go
│       └── transaction_repository.go
├── migrations/             # SQL migration files
│   ├── 000001_create_users.up.sql
│   ├── 000002_create_wallets.up.sql
│   └── 000003_create_transactions.up.sql
└── go.mod                  # Go module definition
```

## Setup & Installation

### Prerequisites

- Go 1.24.0 or higher
- PostgreSQL 12 or higher

### Installation Steps

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd go-wallet
   ```

2. **Install dependencies**
   ```bash
   go mod download
   ```

3. **Configure environment variables**
   Create a `.env` file in the project root:
   ```env
   PORT=8080
   DB_HOST=localhost
   DB_PORT=5432
   DB_USER=postgres
   DB_PASSWORD=your_password
   DB_NAME=wallet_db
   ```

4. **Run database migrations**
   ```bash
   go run cmd/server/main.go migrate up
   ```

5. **Seed the database (optional)**
   ```bash
   go run cmd/server/main.go seed
   ```

6. **Start the server**
   ```bash
   go run cmd/server/main.go
   ```

The server will start on the configured PORT (default: 8080).

## API Endpoints

### Health Check
- **GET** `/` - Server health status
  - Response: `{"status":"ok"}`

### Wallet Operations

#### Get Wallet Balance
- **GET** `/wallet/balance`
- **Query Parameters**:
  - `user_id` (string, required) - UUID of the user
- **Response**:
  ```json
  {
    "balance": "1000.50"
  }
  ```

#### Withdraw from Wallet
- **POST** `/wallet/withdraw`
- **Request Body**:
  ```json
  {
    "user_id": "550e8400-e29b-41d4-a716-446655440000",
    "amount": "50.00"
  }
  ```
- **Response** (Success):
  ```json
  {
    "new_balance": "950.50"
  }
  ```
- **Response** (Error):
  ```json
  {
    "status": 400,
    "error": "Insufficient balance"
  }
  ```

## Database Schema

### Users Table
```sql
CREATE TABLE users (
  id UUID PRIMARY KEY,
  phone_number VARCHAR NOT NULL UNIQUE,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
)
```

### Wallets Table
```sql
CREATE TABLE wallets (
  id UUID PRIMARY KEY,
  user_id UUID REFERENCES users(id),
  balance DECIMAL NOT NULL DEFAULT 0,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
)
```

### Transactions Table
```sql
CREATE TABLE transactions (
  id UUID PRIMARY KEY,
  wallet_id UUID REFERENCES wallets(id),
  type VARCHAR NOT NULL,
  amount DECIMAL NOT NULL,
  balance_before DECIMAL NOT NULL,
  balance_after DECIMAL NOT NULL,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
)
```

## Key Features

### Transaction Safety
The withdraw operation uses database transactions with row-level locking (FOR UPDATE) to prevent race conditions and ensure atomicity:
- Locks the wallet row
- Validates sufficient balance
- Updates balance and creates transaction record
- Commits atomically

### Decimal Precision
Financial operations use the `shopspring/decimal` package to ensure accurate calculations without floating-point precision issues.

### Error Handling
The API provides meaningful error responses with appropriate HTTP status codes:
- `400 Bad Request` - Invalid input or business logic violation
- `404 Not Found` - Resource not found
- `500 Internal Server Error` - Server error

## CLI Commands

### Database Migrations
```bash
# Run all pending migrations
go run cmd/server/main.go migrate up

# Rollback the last migration
go run cmd/server/main.go migrate down
```

### Database Seeding
```bash
# Populate the database with initial data
go run cmd/server/main.go seed
```

## Development

### Running Tests
```bash
go test ./...
```

### Build for Production
```bash
go build -o bin/wallet-server cmd/server/main.go
```
