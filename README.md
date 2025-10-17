# DERIVED

## Project Structure

```
├── cmd
│   └── api
│       └── main.go          # Entry file to routes
│
├── internal
│   ├── config
│   │   └── config.go        # Contains loading of env file
│   │
│   ├── data
│   │   ├── migrations       # Migration files (also schema files for sqlc)
│   │   └── queries          # Contain domain queries
│   │
│   ├── db
│   │   └── db.go            # Database initialization code
│   │
│   ├── gen                  # SQL generated files
│   │
│   └── pkg                  # feature packages
|
├── README.md
└── sqlc.yaml                # SQLC configuration file
```

## Getting Started

### Prerequisites

- Go 1.20 or higher
- Air (for live reloading during development)
- Make
- PostgreSQL

### Installation

1. Clone the repository:

   ```bash
   git clone https://github.com/getderived-com/go-derived.git
   cd go-derived
   ```

2. Install dependencies:

   ```bash
   go mod tidy
   ```

3. Install development tools:

   **Option 1:** Using Make (recommended):

   ```bash
   make install-tools
   ```

   **Option 2:** Manual installation:

   ```bash
   go install github.com/kyleconroy/sqlc/cmd/sqlc@latest
   go install github.com/pressly/goose/v3/cmd/goose@latest
   go install github.com/air-verse/air@latest
   ```

4. Configure your environment:
   Create a .env file in the project root with the necessary environment variables (see .env.example if available).

## Development

### Running with Air

[Air](https://github.com/cosmtrek/air) provides live reloading for Go applications during development. To use Air:

1. Install Air if you haven't already:

   ```bash
   go install github.com/cosmtrek/air@latest
   ```

2. Run the application with Air:
   ```bash
   air
   ```

This will start the application and automatically reload it whenever you make changes to your code.

## Database

The project uses [SQLC](https://sqlc.dev/) for type-safe SQL in Go. Database migrations are stored in the internal/data/migrations directory.

### Running Migrations

To apply migrations:

```bash
make migrate-up
```

To rollback migrations:

```bash
make migrate-down
```

### Generating SQL Code

After modifying the SQL queries in the internal/data/queries directory, generate the Go code with:

```bash
make sqlc
```

### Test cases

We are using snake case to name testcase files since go recognizes only snake cases while running test cases
