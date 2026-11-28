# AGENTS.md

Guidelines and technical reference for coding agents working in `toode`.

## Project Overview

`toode` (`github.com/tudemaha/toode`) is a personal self-hosted URL shortener and organizer written in Go (`go 1.25.0`) and backed by MongoDB (`go.mongodb.org/mongo-driver/v2`).

- **`/` (`GET /{$}`)**: Public read-only Linktree-style page displaying active, visible links grouped by collection (with uncategorized links at the top).
- **`/admin/login` (`GET`, `POST`) & `/admin/logout` (`POST`)**: Cookie-based sign-in and sign-out endpoints protecting `/admin`.
- **`/admin` (`GET /admin`)**: Protected admin dashboard mirroring the public layout with CRUD operations for collections and links, plus inline visibility/active toggles.
- **`/{shorten}` (`GET /{shorten}`)**: Short-link resolver that increments `access_count` and redirects (`303 See Other`), falling back to `DEFAULT_REDIRECT`.

## Architecture & Package Layout

```text
cmd/main/main.go                      # Entrypoint: loads .env (if LOAD_DOTENV=yes), connects MongoDB, initializes controllers, starts HTTP server
pkg/
  controllers/controller_bootstrapper.go  # Wires repositories -> services -> controllers
  mongodb/connection.go                   # MongoDB connection setup
  server/server.go                        # net/http server on :PORT
internal/
  auth/
    session.go                            # HMAC-SHA256 stateless cookie session manager & credential check
  gui/
    controller/gui_controller.go          # Public page, Admin dashboard, auth & HTMX endpoints
    dto/                                  # View models & request/response DTOs (collection_dto.go, redirection_dto.go, gui_dto.go)
    model/                                # MongoDB BSON models (collection.go, redirection.go)
    repository/                           # MongoDB persistence layer
    service/                              # Business logic layer
    templates/
      embed.go                            # //go:embed *.html
      public.html                         # Public Linktree view
      admin.html                          # Admin dashboard + HTMX #board-content block
      login.html                          # Admin sign-in view
  shortener/
    controller/shortener_controller.go    # GET /{shorten} handler
    service/                              # Short link lookup & click tracking
```

### Routing & HTTP Conventions

- Uses standard library `net/http` `ServeMux` pattern matching (`GET /{$}`, `GET /{shorten}`, `POST`, `PUT`, `PATCH`, `DELETE`).
- `/admin/login` (`GET`, `POST`) and `/admin/logout` (`POST`) are public auth endpoints; `/admin` and all `/admin/*` CRUD/toggle endpoints are wrapped in `requireAuth` middleware.
- Unauthenticated `requireAuth` responses redirect standard requests (`303 See Other` to `/admin/login`) and return `401 Unauthorized` with `HX-Redirect: /admin/login` for HTMX requests (`HX-Request: true`).
- Note that `//go:embed *.html` embeds templates at compile time; live-reload servers (`air`) must rebuild the binary when HTML templates change.

### Authentication (`internal/auth/session.go` & `internal/gui/templates/login.html`)

- Stateless HMAC-SHA256 cookie session stored in `toode_admin_session` (`Path: "/admin"`, `HttpOnly: true`, `SameSite: Lax`, 7-day TTL, `Secure` when `r.TLS != nil` or `X-Forwarded-Proto: https`).
- The signing key is derived via HMAC-SHA256 KDF (`"toode-session-kdf"`) from `ADMIN_USERNAME + ":" + ADMIN_PASSWORD`, so rotating either credential invalidates all active cookies.
- Credentials (`ADMIN_USERNAME` and `ADMIN_PASSWORD`) are validated at startup in `pkg/controllers/controller_bootstrapper.go` and verified in constant time using `subtle.ConstantTimeCompare` on SHA-256 digests.

## UI & Frontend Conventions

- **Stack**: Go `html/template` + HTMX `2.0.4` + Alpine.js `3.x` + Tailwind CSS Play CDN (`https://cdn.tailwindcss.com`). Keep dependencies out of npm/build toolchains unless explicitly requested.
- **Design System**: Joko UI component patterns.
- **Primary Color Palette**: `#F4B41A` (`primary-500`) with full `50`–`950` shade scale defined in `tailwind.config`:
  - `50: "#fef9ec"`, `100: "#fdf0c8"`, `200: "#fbe08d"`, `300: "#f8ca52"`, `400: "#f6be30"`, `500: "#F4B41A"`, `600: "#d99011"`, `700: "#b46b11"`, `800: "#925315"`, `900: "#784415"`, `950: "#452307"`.
  - Use dark foreground text (`text-gray-950`) on `bg-primary-500` badges and buttons for contrast.
- **Strict Rule — Sharp Corners Only**: **Never** add `rounded` or `rounded-*` classes anywhere in `internal/gui/templates/*.html`. All avatars, cards, buttons, badges, inputs, modals, and toggle switches must remain unrounded.

### Public Page (`internal/gui/templates/public.html`)

- `<body>` uses `bg-gray-50 text-gray-900 dark:bg-gray-900 dark:text-gray-100` (`#111827` in dark mode).
- Link cards use `bg-primary-50 text-primary-700 hover:bg-primary-100 dark:bg-primary-500/15 dark:text-primary-400 dark:hover:bg-primary-500/25`.

### Admin Page (`internal/gui/templates/admin.html`)

- **Header**: Title `to → {{ .PageTitle }}`, subtitle `{{ .ProfileName }} Personal Link Organizer`, initials badge `{{ .ProfileInitial }}`, plus **Preview** (`GET /`) and **Logout** (`POST /admin/logout`) actions.
- **Buttons & Actions**:
  - Edit and Delete actions are icon-only SVG buttons.
  - Copy short-link control shows only the slug and clipboard icon with `cursor-copy` (no `"copy"` label text).
  - Delete confirmations use custom Alpine.js modals (do **not** use browser-native `hx-confirm`).
  - Do not place `opacity-*` utility classes directly on an outer `x-data` wrapper that contains `fixed inset-0 z-50` modals, as `opacity < 1` creates a new stacking context that traps modals behind sibling cards.
- **HTMX + Alpine Toggle Switches**:
  - List toggle switches (`is_active`, `is_show`) must use `<input type="checkbox" name="..." value="true" class="sr-only peer" x-model="...">` with `hx-patch` and `hx-swap="none"` so toggling one switch does not re-render `#board-content` and reset sibling switches.
  - Rely on native checkbox form submission (`value="true"` when checked, omitted when unchecked) rather than `hx-vals="js:..."`, matching `r.FormValue(...) == "true"` in `gui_controller.go`.
  - Keep `cursor-pointer` on `<label>` toggle switches (both on the list and inside modals).

## Environment Variables

Defined in `.env.example`:

- `PAGE_TITLE`: Site identifier rendered in `to → {{ .PageTitle }}`
- `PROFILE_NAME`: User display name (used in subtitle and `ProfileInitial`)
- `PORT`: HTTP server port
- `MONGO_USER`, `MONGO_PASS`, `MONGO_HOST`, `MONGO_DATABASE`: MongoDB connection settings
- `DEFAULT_REDIRECT`: Fallback redirect URL when a short link is not found
- `ADMIN_USERNAME`: Username used for `/admin` authentication
- `ADMIN_PASSWORD`: Password used for `/admin` authentication
- `LOAD_DOTENV`: Set to `"yes"` in local environments to load `.env` via `godotenv`

## Verification & Git Workflow

Run these checks after code or template changes:

```sh
! grep -n "rounded" internal/gui/templates/*.html
go build -buildvcs=false ./...
go vet ./...
go test ./...
```

- Pass `-buildvcs=false` to `go build` when running inside sandboxed environments where VCS stamping is restricted.
- Do not stage or commit untracked local development artifacts (such as `.air.toml` or `tmp/`).
