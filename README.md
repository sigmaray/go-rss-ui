# Go RSS UI Application

A comprehensive RSS feed management web application built with Go, Gin, Gorm, and PostgreSQL. The application provides user authentication, RSS feed management, automatic feed fetching, and detailed logging.

## Features

### Core Features
- **Home Page**: Displays the application title and navigation
- **Authentication**: Session-based login system with automatic redirects
- **User Management**: 
  - Create, edit, and delete users
  - Username uniqueness validation
  - Password hashing with bcrypt
  - Pagination support

### RSS Feed Management
- **Feed Management**: 
  - Add, view, and delete RSS feeds
  - Automatic feed fetching with background worker
  - Feed status tracking (last successful fetch, errors)
  - Bulk operations (delete all feeds, seed default feeds)
- **Item Management**:
  - View RSS items with pagination
  - Automatic item creation and updates
  - Detailed item view with full content
  - Manual feed fetching
  - Bulk delete operations
- **Cascade Deletion**: When a feed is deleted, all associated items are automatically deleted (database-level cascade)

### Logging
- **Redis-backed feed fetch logs**:
  - Success and error tracking for each feed fetch attempt
  - Maximum 1000 entries (oldest entries automatically removed)
  - Detailed information: created/updated item counts, error messages
  - Accessible via authenticated UI pages: `/admin/feed-fetching-log` and `/admin/zerolog`

### Background Processing
- **Automatic Feed Fetching**: 
  - Configurable background worker
  - Periodic feed updates
  - Concurrent processing (up to 10 workers)
  - Error handling and retry logic

## Tech Stack

- **Backend**: Go with Gin web framework
- **Database**: PostgreSQL with Gorm ORM
- **Authentication**: Session-based with Gin sessions
- **Templates**: HTML templates for server-side rendering
- **RSS Parsing**: gofeed library
- **Testing**: Cypress for end-to-end testing

## Prerequisites

- Go 1.25 or later
- PostgreSQL database
- Node.js and npm (for testing)

## Installation

### Option 1: Using Docker Compose (Recommended)

The easiest way to run the application is using Docker Compose:

1. Clone the repository:
   ```bash
   git clone <repository-url>
   cd go-rss-ui
   ```

2. Start the application (choose one compose file):
   - Production-like stack with persistent Postgres + Redis managed by Compose:
     ```bash
     docker compose -f docker-compose.with-infra.yml up -d
     ```
   - Local development stack with source mounted into the app and live reload:
     ```bash
     docker compose -f docker-compose.dev.yml up -d
     ```
   - Production (expects external infra network + shared Postgres/Redis):
     ```bash
     docker compose -f docker-compose.yml up -d
     ```

3. Database migrations run automatically on container startup (see `docker-entrypoint.sh`).

4. (Optional) Seed default admin user (local dev):
   ```bash
   docker compose -f docker-compose.with-infra.yml exec app ./go-rss-ui users-seed
   ```

The application will be available at `http://localhost:8082`.

To stop the application (local dev):
```bash
docker compose -f docker-compose.with-infra.yml down
```

To view logs (local dev):
```bash
docker compose -f docker-compose.with-infra.yml logs -f app
```

### Option 2: Manual Installation

1. Clone the repository:
   ```bash
   git clone <repository-url>
   cd go-rss-ui
   ```

2. Install Go dependencies:
   ```bash
   go mod download
   ```

3. Set up PostgreSQL database and configure the connection string:
   ```bash
   export GO_RSS_UI_DATABASE_URL="host=localhost user=youruser password=yourpass dbname=yourdb port=5432 sslmode=disable"
   ```
   Or use individual variables:
   ```bash
   export GO_RSS_UI_DB_HOST=localhost
   export GO_RSS_UI_DB_USER=youruser
   export GO_RSS_UI_DB_PASSWORD=yourpass
   export GO_RSS_UI_DB_NAME=yourdb
   export GO_RSS_UI_DB_PORT=5432
   export GO_RSS_UI_DB_SSLMODE=disable
   export GO_RSS_UI_DB_TIMEZONE=Asia/Shanghai
   export GO_RSS_UI_SESSION_SECRET=replace-with-a-long-random-secret-at-least-32-characters
   ```

4. Run database migrations:
   ```bash
   go run . migrate
   ```

5. (Optional) Seed default admin user:
   ```bash
   go run . users-seed
   ```

6. Run the application:
   ```bash
   go run . server
   ```

The application will start on `http://localhost:8082` (default port).

### Docker Build

To build the Docker image manually:

```bash
docker build -t go-rss-ui:latest .
```

To run the container:

```bash
docker run -d \
  --name go-rss-ui-app \
  -p 8082:8082 \
  -e GO_RSS_UI_DB_HOST=postgres \
  -e GO_RSS_UI_DB_USER=postgres \
  -e GO_RSS_UI_DB_PASSWORD=postgres \
  -e GO_RSS_UI_DB_NAME=go_rss_ui \
  -e GO_RSS_UI_DB_PORT=5432 \
  -e GO_RSS_UI_SESSION_SECRET=replace-with-a-long-random-secret-at-least-32-characters \
  go-rss-ui:latest
```

For Docker Compose, pass `GO_RSS_UI_SESSION_SECRET` from the environment or an untracked local `.env` file instead of committing a real production secret into the repository.

On Ubuntu, you can generate and provide the secret in either of these ways:

```bash
# Option 1: current shell session only
export GO_RSS_UI_SESSION_SECRET="$(openssl rand -base64 48)"
docker compose up -d
```

```bash
# Option 2: local .env file next to docker-compose.yml
printf 'GO_RSS_UI_SESSION_SECRET=%s\n' "$(openssl rand -base64 48)" >> .env
docker compose up -d
```

If you use the `.env` file approach, keep that file out of version control and store the real production value only on the target server or in your secret manager.

## Configuration

The application uses environment variables for configuration. All variables use the `GO_RSS_UI_` prefix. Create a `.env` file or set the following variables:

### Database Configuration
- `GO_RSS_UI_DATABASE_URL` - Complete PostgreSQL connection string (takes precedence over individual variables)
- `GO_RSS_UI_DB_HOST` - PostgreSQL database host (default: localhost)
- `GO_RSS_UI_DB_USER` - PostgreSQL database user (default: postgres)
- `GO_RSS_UI_DB_PASSWORD` - PostgreSQL database password (default: postgres)
- `GO_RSS_UI_DB_NAME` - PostgreSQL database name (default: go_rss_ui)
- `GO_RSS_UI_DB_PORT` - PostgreSQL database port (default: 5432)
- `GO_RSS_UI_DB_SSLMODE` - PostgreSQL SSL mode (default: disable)
- `GO_RSS_UI_DB_TIMEZONE` - PostgreSQL timezone (default: Asia/Shanghai)

### Redis Configuration
- `GO_RSS_UI_REDIS_URL` - Complete Redis connection string (takes precedence over individual `GO_RSS_UI_REDIS_*` variables), for example `redis://:password@localhost:6379/0`
- `GO_RSS_UI_REDIS_HOST` - Redis host (default: localhost)
- `GO_RSS_UI_REDIS_PORT` - Redis port (default: 6379)
- `GO_RSS_UI_REDIS_PASSWORD` - Redis password (default: empty)

### Server Configuration
- `GO_RSS_UI_PORT` - Server port (default: 8082)
- `GO_RSS_UI_ENV` - Environment name; set to `production` in production deployments

### Session Configuration
- `GO_RSS_UI_SESSION_SECRET` - Session signing secret; required in production and should be at least 32 characters long
- `GO_RSS_UI_SESSION_SECURE` - Explicit override for the session cookie `Secure` flag; when omitted, secure cookies are enabled automatically in production

### Background Feed Fetching
- `GO_RSS_UI_BACKGROUND_FETCH_ENABLED` - Enable/disable background feed fetching (default: true)
- Feed fetch interval is configured on the `/admin/settings` page (default: 60 seconds)

### Testing
- `GO_RSS_UI_CYPRESS` - Enable Cypress mode for testing tools (default: false)

## Default Credentials

When seeding users, a default admin user is created:
- **Username**: `admin`
- **Password**: `password` (or `admin` depending on seed command)

## CLI Commands

The application supports several CLI commands:

- `go run . server` (or `go run . s`) - Start the web server
- `go run . migrate` - Run pending database migrations (goose)
- `go run . migrate-status` - Show database migration status
- `go run . migrate-down` - Roll back the last database migration
- `go run . automigrate` - Runs migrations (same as `migrate`, goose)
- `go run . db-create` - Create the application database
- `go run . db-drop` - Drop the application database
- `go run . db-dump-structure` - Dump database schema to `structure.sql` (schema-only)
- `go run . drop-all-tables` - Drop all tables from the current database
- `go run . users-seed` - Create default admin user
- `go run . users-create` - Create a user interactively (reads from stdin)
- `go run . users-clear` - Clear all data from the users table
- `go run . feeds-seed` - Create default RSS feeds
- `go run . feeds-fetch` - Fetch and process all RSS feeds (creates/updates items)
- `go run . execute-sql "SELECT * FROM feeds"` - Execute a SQL query (argument form)
- `go run . execute-sql` - Execute a SQL query interactively (reads from stdin until `;` or Ctrl+D)

## Routes (UI + REST API)

### Public UI
- `GET /` - Home page
- `GET /feeds` - Public feeds list
- `GET /login` / `POST /login` - Login form and login handler
- `POST /logout` - Logout
- `GET /health` and `HEAD /health` - Health checks

### Authenticated UI (`/admin/*`)
Admin pages under `/admin` require authentication:

#### User management
- `GET /admin/users`
- `GET /admin/users/new`
- `POST /admin/users`
- `GET /admin/users/:id/edit`
- `POST /admin/users/:id/edit`
- `POST /admin/users/:id/delete`

#### Feed management
- `GET /admin/feeds`
- `GET /admin/feeds/new`
- `POST /admin/feeds`
- `GET /admin/feeds/:id/edit`
- `POST /admin/feeds/:id/edit`
- `GET /admin/feeds/:id`
- `POST /admin/feeds/:id/fetch`
- `POST /admin/feeds/:id/delete`
- `POST /admin/feeds/delete-all`
- `POST /admin/feeds/seed`

#### Item management
- `GET /admin/items`
- `GET /admin/items/:id`
- `POST /admin/items/fetch`
- `POST /admin/items/delete-all`

#### Logs / info pages
- `GET /admin/feed-fetching-log` - Feed fetching logs (latest 1000 entries)
- `GET /admin/zerolog` - Raw structured logs from Redis
- `GET /admin/charts` - Charts
- `GET /admin/info` - Info page
- `POST /admin/info/dump-db-structure` - Generate `structure.sql`

### Cypress tools UI (only when `GO_RSS_UI_CYPRESS=true`)
- `GET /test_feeds/*filepath` - Test RSS feed fixtures (served from `./test_feeds`)
- `GET /tools` - Tools page
- `POST /tools/clear-all-tables` - Clear all database tables
- `POST /tools/clear-table` - Clear a specific table (form field `name`: `users`, `feeds`, `items`)
- `POST /tools/seed-users` - Seed users
- `POST /tools/seed-users-and-login` - Seed users and log in as admin
- `POST /tools/seed-feeds` - Seed feeds
- `POST /tools/drop-db` - Drop database
- `POST /tools/drop-all-tables` - Drop all tables
- `POST /tools/create-db` - Create database
- `POST /tools/automigrate` - Runs migrations (goose)
- `POST /tools/migrate` - Runs migrations (goose)
- `POST /tools/dump-db-structure` - Dump schema to `structure.sql`
- `POST /tools/execute-sql` - Execute SQL queries

### REST API (`/api/v1`) (cookie auth)
- `POST /api/v1/auth/login`
- `POST /api/v1/auth/logout`
- Protected endpoints (cookie required):
  - Users:
    - `GET /api/v1/users`
    - `POST /api/v1/users`
    - `GET /api/v1/users/:id`
    - `PUT /api/v1/users/:id`
    - `DELETE /api/v1/users/:id`
  - Feeds:
    - `GET /api/v1/feeds`
    - `POST /api/v1/feeds`
    - `GET /api/v1/feeds/:id`
    - `PUT /api/v1/feeds/:id`
    - `DELETE /api/v1/feeds/:id`
    - `POST /api/v1/feeds/:id/fetch`
  - Items:
    - `GET /api/v1/items`
    - `GET /api/v1/items/:id`
- Swagger UI: `GET /swagger/*any`

## Database Models

### User
- `ID` - Primary key
- `Username` - Unique username (enforced at database level)
- `Password` - Bcrypt hashed password
- `CreatedAt`, `UpdatedAt`, `DeletedAt` - Timestamps

### Feed
- `ID` - Primary key
- `URL` - Unique feed URL
- `Title` - Feed title
- `Description` - Feed description
- `LastSuccessfullyFetchedAt` - Timestamp of last successful fetch
- `LastError` - Last error message
- `LastErrorAt` - Timestamp of last error
- `Items` - Related items (cascade delete)

### Item
- `ID` - Primary key
- `FeedID` - Foreign key to Feed (cascade delete)
- `Title` - Item title
- `Link` - Item link
- `Description` - Item description
- `Content` - Item content
- `Author` - Item author
- `PublishedAt` - Publication date
- `GUID` - Unique identifier from feed
- `Feed` - Related feed

## Testing

### End-to-End Tests with Cypress

1. Install Node.js dependencies:
   ```bash
   npm install
   ```

2. Start the web server for Cypress tests with the required environment variables:
   ```bash
   GO_RSS_UI_PORT=8083 GO_RSS_UI_DB_NAME=go_rss_ui_test GO_RSS_UI_CYPRESS=1 go run . server
   ```

   The server will start on `http://localhost:8083` (as configured in `cypress.config.js`).

3. Run Cypress tests:
   ```bash
   # Interactive mode
   npm run cypress:open

   # Headless mode
   npm run cypress:run
   ```

### Test Coverage

The Cypress tests cover:
- Home page functionality
- Authentication flow (login/logout)
- User management (create, edit, delete, username uniqueness)
- Feed management (create, delete, bulk operations)
- Item management (view, fetch, delete)
- Logs viewing
- Error handling
- Complete user journey integration tests

## Example `.env`

See [`.env.example`](./.env.example) for the current variable names and defaults. The application expects `GO_RSS_UI_*` variables such as `GO_RSS_UI_DB_HOST`, `GO_RSS_UI_DATABASE_URL`, `GO_RSS_UI_CYPRESS`, and `GO_RSS_UI_PORT`.

## Project Structure

```
go-rss-ui-2/
├── api/                 # REST API + Swagger (/api/v1, /swagger/*any)
├── app/                 # Logger + app initialization
├── commands/           # CLI commands
├── config/             # Env configuration
├── database/           # DB connection + goose migrations embed
│   └── migrations/    # goose SQL migrations (*.sql)
├── handlers/           # UI handlers + Cypress-only tools handlers
├── models/             # GORM models (User/Feed/Item)
├── services/           # Feed processing, background worker, stats/logging
├── templates/          # HTML templates
├── static/             # Static assets
├── cypress/            # Cypress e2e tests
├── router.go           # UI route setup (gin)
├── cli.go              # CLI argument dispatch
└── main.go             # Program entry point
```

## Development

### Adding New Features

1. Update routes in `router.go`
2. Add new templates in `templates/` directory
3. Update models in `models/` if needed
4. Add corresponding Cypress tests in `cypress/e2e/`

### Database Migrations

The application uses [goose](https://github.com/pressly/goose) for SQL migrations. Migration files live in `database/migrations/`.

```bash
go run . migrate
go run . migrate-status
go run . migrate-down
```

To add a new migration, create a file in `database/migrations/` with the next sequential number, for example `00002_add_column.sql`:

```sql
-- +goose Up
ALTER TABLE feeds ADD COLUMN example TEXT;

-- +goose Down
ALTER TABLE feeds DROP COLUMN example;
```

### Key Features Implementation

- **Cascade Deletion**: Implemented at database level using GORM constraints (`constraint:OnDelete:CASCADE`)
- **Username Uniqueness**: Enforced at both application and database levels
- **Redis-backed Logging**: Feed fetch logs + structured stats stored in Redis
- **Background Fetching**: Configurable worker pool with concurrent processing
- **Pagination**: Implemented for users, feeds, and items using the paginate library

## Screenshots

<img width="1306" height="1074" alt="image" src="https://github.com/user-attachments/assets/5166352d-f0f6-4524-b48b-c24babaaa4a4" />

<img width="1306" height="1074" alt="image" src="https://github.com/user-attachments/assets/7a71ae73-a971-40fd-9161-2ea64b2d07c7" />

<img width="1306" height="1074" alt="image" src="https://github.com/user-attachments/assets/3bcbf654-2c8e-428a-a5be-6589513fcaaa" />

<img width="1306" height="1130" alt="image" src="https://github.com/user-attachments/assets/eb9bff67-512f-4867-8605-8ce3891a1eae" />

<img width="1306" height="1130" alt="image" src="https://github.com/user-attachments/assets/cc29b8d6-cd7f-4526-8d9b-cf9c35bc4eb2" />

## License

This project is open source and available under the MIT License.
