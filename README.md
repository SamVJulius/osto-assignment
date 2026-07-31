# Containerized CLI Login System

This project is a secure command-line login system built with Go, PostgreSQL, and Docker. It features user registration, secure authentication, optional TOTP-based 2FA, session management, and account lockout.

## Architecture

The system uses a layered architecture:

- **CLI Layer** (`github.com/c-bata/go-prompt`): Interactive shell with auto-completion.
- **Service Layer**: Business logic (auth, MFA, password validation).
- **Repository Layer**: Abstraction over the database using GORM.
- **Database**: PostgreSQL (running via Docker).

## Folder Structure

- `cmd/cli`: Main entrypoint for the CLI application.
- `internal/`: Core application logic (auth, user, session, mfa, repository, service, database, cli, config, models, middleware, logger).
- `migrations/`: SQL migrations using `golang-migrate`.
- `docker/`: Docker-related files (if any extra).
- `scripts/`: Utilities like `start.sh` for Docker.
- `docs/`: Additional documentation.

## Database Schema

The database uses PostgreSQL with `UUID` primary keys. Migration scripts are located in `/migrations`.

### `users` Table
| Column | Type | Constraints | Description |
|---|---|---|---|
| `id` | `UUID` | PRIMARY KEY | Unique user ID |
| `username` | `VARCHAR(255)` | UNIQUE, NOT NULL | Login handle |
| `password_hash` | `VARCHAR(255)` | NOT NULL | Bcrypt-hashed password |
| `mfa_enabled` | `BOOLEAN` | DEFAULT FALSE | Indicates if TOTP MFA is active |
| `totp_secret` | `VARCHAR(255)` | NULLABLE | Secret key used for TOTP 2FA |
| `failed_attempts` | `INT` | DEFAULT 0 | Failed login attempt counter |
| `locked_until` | `TIMESTAMP` | NULLABLE | Timestamp until account is locked |
| `last_login` | `TIMESTAMP` | NULLABLE | Timestamp of last successful login |
| `created_at` | `TIMESTAMP` | NOT NULL | User registration time |
| `updated_at` | `TIMESTAMP` | NOT NULL | Record last update time |

### `sessions` Table
| Column | Type | Constraints | Description |
|---|---|---|---|
| `id` | `UUID` | PRIMARY KEY | Unique session ID |
| `user_id` | `UUID` | FOREIGN KEY (`users.id`) | Reference to user |
| `session_token` | `VARCHAR(255)` | UNIQUE, NOT NULL | Hex token identifying session |
| `expires_at` | `TIMESTAMP` | NOT NULL | Expiration time of session |
| `created_at` | `TIMESTAMP` | NOT NULL | Session creation time |

## Requirements

- Docker & Docker Compose
- Or Go 1.24+ if running locally against a local database

## Setup Instructions

### Environment Variables

The project uses `.env` files for configuration. A sample `.env.example` is provided. The application loads config in this order:
1. `.env.local`
2. `.env`

If running with Docker Compose, it uses `.env.docker`.

### Running with Docker

1. Ensure `.env.docker` is present in the root directory.
2. Build and run the containers:
   ```bash
   docker compose up --build
   ```
   *Note: Because this is an interactive CLI, you may want to attach to it explicitly if you are not running in interactive mode by default. You can run:*
   ```bash
   docker compose run --rm app
   ```

### Running Locally (without Docker)

1. Start a PostgreSQL instance.
2. Configure `.env.local` with your database credentials (`DATABASE_HOST=localhost`).
3. Run migrations:
   ```bash
   migrate -path migrations -database "postgres://postgres:postgres@localhost:5432/osto_auth?sslmode=disable" up
   ```
4. Build and run the app:
   ```bash
   go run cmd/cli/main.go
   ```

## Authentication Flow

1. **Register**: User creates an account. Password is validated and hashed via bcrypt.
2. **Login**: User enters credentials.
   - If correct and MFA is disabled, a session is created.
   - If correct and MFA is enabled, the user is prompted for a TOTP token.
   - On multiple failures (configurable), the account is locked for a duration.
3. **Session**: Sessions are persisted in the DB with an expiration time.

## Security Considerations

- **Passwords**: Hashed with bcrypt.
- **MFA**: TOTP compatible with Google Authenticator.
- **Lockout**: Brute-force protection via account lockouts.
- **Logging**: Secrets (passwords, tokens) are never logged.

## Future Improvements

- Add robust unit testing.
- Add JWT as an alternative to database-backed sessions.
- Implement more robust password recovery mechanisms.
