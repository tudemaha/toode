# toode

A personal, self-hosted URL shortener and organizer built with Go, MongoDB, HTMX, Alpine.js, and Tailwind CSS.

## Features

- **Public Link Hub (`GET /`)**: Displays active, visible links grouped by collection (with uncategorized links at the top).
- **Short-Link Resolver (`GET /{shorten}`)**: Increments `access_count` and redirects (`303 See Other`) to the destination URL, falling back to `DEFAULT_REDIRECT` when a slug is missing or inactive.
- **Admin Dashboard (`GET /admin`)**: Manage collections and short links with live HTMX CRUD modals and inline active/visibility toggles.
- **Stateless Cookie Authentication (`/admin/login`)**: Protects `/admin` using `ADMIN_USERNAME` / `ADMIN_PASSWORD` and a signed `HttpOnly` HMAC-SHA256 session cookie (`toode_admin_session`, 7-day TTL) scoped to `/admin`.

## Tech Stack

- **Backend**: Go (`1.25.0`), standard library `net/http` (`ServeMux`), `html/template` (`//go:embed`)
- **Database**: MongoDB (`go.mongodb.org/mongo-driver/v2`)
- **Frontend**: HTMX `2.0.4`, Alpine.js `3.x`, Tailwind CSS Play CDN

## Environment Variables

Copy `.env.example` to `.env` and fill in your values:

| Variable | Description |
| --- | --- |
| `PAGE_TITLE` | Site identifier rendered as `to → <PAGE_TITLE>` |
| `PROFILE_NAME` | Display name used in subtitle and profile initials badge |
| `PORT` | HTTP server port (e.g. `3000`) |
| `MONGO_USER` | MongoDB username |
| `MONGO_PASS` | MongoDB password |
| `MONGO_HOST` | MongoDB host (e.g. `localhost:27017` or cluster host) |
| `MONGO_DATABASE` | MongoDB database name |
| `DEFAULT_REDIRECT` | Fallback redirect URL when a short link is not found |
| `ADMIN_USERNAME` | Admin login username (required at startup) |
| `ADMIN_PASSWORD` | Admin login password (required at startup) |
| `LOAD_DOTENV` | Set to `yes` when running locally to load `.env` via `godotenv` |

## Getting Started

### Local Development

1. Configure your environment file:
   ```sh
   cp .env.example .env
   ```
2. Run the application:
   ```sh
   LOAD_DOTENV=yes go run ./cmd/main/main.go
   ```
3. Visit `http://localhost:<PORT>` for the public page and `http://localhost:<PORT>/admin` for the dashboard.

### Docker Compose

1. Create and populate `.env` in the repository root.
2. Start the service:
   ```sh
   docker compose up -d
   ```
   The included `docker-compose.yml` binds the container to `127.0.0.1:3000:3000` and reads variables from `.env`.

## HTTP Routes

| Method & Path | Auth | Description |
| --- | --- | --- |
| `GET /` | Public | Public Linktree-style page |
| `GET /{shorten}` | Public | Resolve short link and track click |
| `GET /admin/login` | Public | Admin sign-in page |
| `POST /admin/login` | Public | Verify credentials and set session cookie |
| `POST /admin/logout` | Public | Clear session cookie and redirect to login |
| `GET /admin` | Cookie | Admin dashboard |
| `POST /admin/collections` | Cookie | Create collection |
| `PUT /admin/collections/{id}` | Cookie | Update collection |
| `PATCH /admin/collections/{id}/toggle-show` | Cookie | Toggle collection visibility |
| `DELETE /admin/collections/{id}` | Cookie | Delete collection |
| `POST /admin/redirections` | Cookie | Create short link |
| `PUT /admin/redirections/{id}` | Cookie | Update short link |
| `PATCH /admin/redirections/{id}/toggle-show` | Cookie | Toggle link visibility on `/` |
| `PATCH /admin/redirections/{id}/toggle-active` | Cookie | Toggle link active state |
| `DELETE /admin/redirections/{id}` | Cookie | Delete short link |
