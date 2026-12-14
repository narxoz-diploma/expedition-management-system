# Expeditions: a platform for hiking clubs and tour organizers

A Full Stack web application where hiking clubs and tour organizers create
their own organization, publish events and run sign-ups with a waitlist,
attendance tracking and strikes for late cancellations and no-shows.

- **Team:** individual project, author: Andrey.
- **Course:** Full Stack Development, Narxoz University.
- **Deployment:** local, one command with Docker Compose (see "Running locally").

The project grew out of the website of Step Up, a student mountain club,
which ran on Supabase with real members for half a year. For this project
the backend was rewritten in Go, and the club frontend was moved to the new
API and extended to many organizations. The original club notes are kept in
[docs/STEPUP.md](docs/STEPUP.md) (in Russian).

## Problem and target users

Clubs and tour organizers run sign-ups in messengers and spreadsheets. Spots
for a popular trip are gone in minutes, then half of the group cancels the
night before, the waitlist is moved by hand, and the leader on the trail does
not know whom to call in an emergency. The platform puts sign-ups in one place
with a fair waitlist and clear rules.

| Who | What they do |
|---|---|
| Guest | Browses organizations and events, signs up for an account |
| Participant | Fills in the profile and an emergency contact, joins and leaves events, marks their gear |
| Organization leader | Creates and publishes events, sees the roster with contacts, marks attendance, manages the waitlist |
| Organization admin | Everything a leader does, plus members, roles, admission and waiver forms |
| Platform admin | Manages platform users and their roles, deletes accounts |

## Aim and objectives

The aim is a working sign-up system that removes manual bookkeeping. Objectives:

1. Registration, password sign-in, tokens with refresh.
2. Organizations with roles inside each one.
3. Events with full CRUD, publishing and cancellation.
4. Sign-up without overbooking under concurrent clicks, a waitlist, a cancellation cutoff.
5. Two-phase attendance and strikes for late cancellations and no-shows, configured per organization.
6. Files: event photos, avatars, waiver forms.
7. Tests on every level and a one-command launch.

## Requirements

### Functional

| ID | Course requirement | Where it is implemented |
|---|---|---|
| F1 | Registration, login, logout | `/login`, `/auth/register`, `/auth/login`, `/auth/logout`, token refresh `/auth/refresh` |
| F2 | At least two roles | Platform role `user` / `admin` and organization role `participant` / `leader` / `admin` |
| F3 | CRUD for the main entity | Events: create, read, update, delete a draft, publish and cancel |
| F4 | Related data | Organization → events → registrations → attendance, user → memberships in organizations |
| F5 | Search, filtering, pagination | Organization catalog with search and pages, `/api/v1/events` with filters, sorting and pages, member directory with filters |
| F6 | Client and server validation | Zod and input attributes on the frontend, validation in Go services with per-field errors |
| F7 | Interface states | Loading (`loading.tsx`, `aria-busy`), success, empty, validation and API errors, a shared error page |
| F8 | Administration | Organization management section, the statistics dashboard `/admin/stats` and the platform users section `/admin/users` |

### Non-functional

- Passwords are stored only as bcrypt hashes, refresh tokens only as SHA-256 hashes.
- The access token lives 15 minutes, the refresh token 7 days and is rotated
  on every refresh. Reusing a revoked refresh token signs the user out of all sessions.
- Tokens live in httpOnly cookies, so browser JavaScript cannot read them.
- API errors share one format and expose no internal details.
- Database access goes only through GORM with parameters, no SQL string concatenation.
- The schema changes only through migrations, demo data comes from a separate seed.
- Phone numbers, emergency contacts, tokens and passwords never reach the logs.
- The interface works on phones, has light and dark themes and three languages
  (Russian, English, Kazakh).

## Main use cases

1. **Newcomer.** Signs up, picks an organization in the catalog, fills in the
   profile with an emergency contact and joins an event open to newcomers.
   Sees the meeting point, which is hidden from people who are not registered.
2. **Leader.** Creates a draft event, publishes it, follows the roster and the
   waitlist, gathers the group chat the day before and marks attendance on
   the day of the trip.
3. **Waitlist.** When the event is full, a person joins the waitlist. If
   someone cancels before the cutoff, the first person in the queue gets the
   spot automatically. After registration closes the queue freezes, and the
   leader takes people from it by hand.
4. **Strikes.** A late cancellation and a no-show give strikes with weights
   from the organization settings. A person who reaches the threshold can only
   join the waitlist until the strikes expire or a leader excuses them.
5. **Admin.** Accepts people by request, invite code or a list of phone
   numbers, appoints leaders, bans rule breakers.
6. **Statistics.** An organization admin or leader opens the dashboard and sees
   the past hikes for 3, 6, 12 months or all time: participants by month, how
   sign-ups ended, hikes by difficulty, popular routes, the most active
   members and leaders.

## Technologies

| Part | Choice | Why |
|---|---|---|
| Backend | Go 1.27, Gin | The stack of the Go internship; Gin is the most widely used Go web framework |
| Database access | GORM, Goose | An ORM with parameterized queries; migrations as SQL files embedded into the binary |
| Database | PostgreSQL 17 | Transactions and row locks for sign-ups without overbooking |
| Files | MinIO (S3) | S3-compatible storage that runs in Docker next to the database |
| Authentication | JWT (golang-jwt), bcrypt | Own sign-in for this version; Keycloak in the diploma version |
| API documentation | swaggo, Swagger UI | Generated from handler annotations |
| Logging | logrus | ERROR, INFO and DEBUG levels, JSON inside containers |
| Backend tests | Testify, Mockery, testcontainers-go | Repository mocks for services, a real Postgres for integration tests |
| Frontend | Next.js 16, React 19, Tailwind, Zod | The existing Step Up frontend moved to the new API |
| E2E | Playwright | A user scenario in a real browser |
| Infrastructure | Docker, Docker Compose | The whole system with one command |

## Architecture

```mermaid
flowchart LR
  B[Browser] -->|HTML, server actions| F[Next.js<br/>frontend :3000]
  F -->|REST JSON + Bearer| A[Go API<br/>backend :8080]
  F -->|/media/*| A
  A -->|GORM| P[(PostgreSQL)]
  A -->|S3| M[(MinIO)]
```

The browser talks only to the frontend. The Next.js server reads the token from
an httpOnly cookie and calls the API; `proxy.ts` refreshes the token before
rendering when it is about to expire. Files are served through `/media`, so the
storage address is never exposed.

The backend is layered, following the internship scheme:

```mermaid
flowchart LR
  H[handler<br/>Gin, DTO] --> S[service<br/>rules and permissions] --> R[repository<br/>GORM] --> D[(PostgreSQL)]
  MW[middleware<br/>token, errors, logs, CORS] --> H
  S --> ST[storage<br/>MinIO]
```

## Modules

**Backend** (`backend/`):

| Package | Contents |
|---|---|
| `cmd/api` | Entry point: config, migrations, seed, server start |
| `internal/app` | Application wiring: repositories, services, router; the tests use the same wiring |
| `internal/handler` | Gin handlers and routes, Swagger annotations |
| `internal/middleware` | Request id, access log, panic recovery, unified errors, token check, CORS |
| `internal/service` | Business rules: auth, profile, organizations, membership, events, registration, attendance, strikes, statistics, files, gear, platform admin |
| `internal/repository` | GORM queries, transactions carried in the context |
| `internal/model` | Entities and read models |
| `internal/dto` | API request and response bodies |
| `internal/auth` | bcrypt and JWT |
| `internal/storage` | MinIO |
| `migrations`, `seed` | Schema and demo data, goose |
| `tests` | Integration and API tests |

**Frontend** (`frontend/`): pages in `src/app/[lang]`, server actions in
`src/app/actions`, the API client in `src/lib/api`, data loading in `src/lib`,
components in `src/components`, E2E tests in `e2e/`.

## Data model

```mermaid
erDiagram
  USERS ||--o{ EMERGENCY_CONTACTS : has
  USERS ||--o{ REFRESH_TOKENS : has
  USERS ||--o{ ORGANIZATION_MEMBERS : joins
  ORGANIZATIONS ||--o{ ORGANIZATION_MEMBERS : has
  ORGANIZATIONS ||--|| ORGANIZATION_SETTINGS : has
  ORGANIZATIONS ||--o{ INVITE_CODES : issues
  ORGANIZATIONS ||--o{ KNOWN_MEMBER_PHONES : keeps
  ORGANIZATIONS ||--o{ WAIVER_FORMS : keeps
  ORGANIZATIONS ||--o{ GEAR_ITEMS : defines
  ORGANIZATIONS ||--o{ EVENTS : runs
  EVENTS ||--o{ EVENT_LEADERS : "led by"
  EVENTS ||--o{ REGISTRATIONS : has
  EVENTS ||--o{ ATTENDANCE : has
  EVENTS ||--o{ STRIKE_EXCUSES : has
  EVENTS ||--o{ EVENT_PHOTOS : has
  USERS ||--o{ REGISTRATIONS : makes
  USERS ||--o{ USER_GEAR : owns
  GEAR_ITEMS ||--o{ USER_GEAR : "marked in"

  USERS {
    uuid id PK
    text email UK
    text password_hash
    text platform_role
    text full_name
    text phone UK
    date birth_date
    text occupation
    text institution
    smallint study_year
  }
  ORGANIZATIONS {
    uuid id PK
    text slug UK
    text name
    text city
    text address
  }
  ORGANIZATION_MEMBERS {
    uuid organization_id PK
    uuid user_id PK
    text role
    text status
    timestamptz banned_at
  }
  EVENTS {
    uuid id PK
    uuid organization_id FK
    text slug UK
    text type
    text status
    smallint category
    timestamptz starts_at
    int capacity
    uuid leader_id FK
  }
  REGISTRATIONS {
    uuid id PK
    uuid event_id FK
    uuid user_id FK
    text status
    int waitlist_pos
    bool as_leader
    bool was_late_cancel
  }
  ATTENDANCE {
    uuid id PK
    uuid event_id FK
    uuid user_id FK
    text result
  }
```

The full schema with all constraints is in
[backend/migrations/00001_init.sql](backend/migrations/00001_init.sql).
Key decisions:

- One active registration per person and event is enforced by a partial
  unique index, not by a check in code.
- Strikes are not stored but computed from registrations and attendance on
  read: when a rule changes, every strike is recalculated by the new rule at once.
- Statuses are `text` with `check` constraints, which are easier to change in a
  migration than enums.

## API

Swagger UI: http://localhost:8080/swagger/index.html after start, the
specification files are in [backend/docs/swagger.yaml](backend/docs/swagger.yaml).

All responses are JSON. An error always looks the same:

```json
{ "error": { "code": "MEMBERS_ONLY", "message": "Событие только для участников организации", "fields": {} } }
```

`code` is machine-readable, and the frontend translates it into the interface
language. `message` is a readable fallback.

| Group | Main routes |
|---|---|
| Auth | `POST /auth/register`, `/auth/login`, `/auth/refresh`, `/auth/logout`, `PUT /auth/password` |
| Profile | `GET /me`, `PUT /me/profile`, `PUT /me/avatar`, `GET /me/events`, `DELETE /me` |
| Organizations | `GET /orgs?q&limit&offset`, `POST /orgs`, `GET/PATCH/DELETE /orgs/{org}`, `/orgs/{org}/stats`, `/orgs/{org}/dashboard?months`, `/team` |
| Membership | `/orgs/{org}/membership/request`, `/membership/code`, `/members/directory`, `/members/{id}/role`, `/ban` |
| Events | `GET /events?q&org&category&type&scope&limit&offset`, `POST /orgs/{org}/events`, `GET/PUT/DELETE /events/{id}`, `/publish`, `/cancel` |
| Registration | `POST/DELETE /events/{id}/registration`, `/roster`, `/participants`, `/waitlist/{user}/take` |
| Attendance and strikes | `PUT /events/{id}/attendance/{user}`, `/attendance/complete-all`, `/excuses`, `/orgs/{org}/strikes` |
| Files | `POST /events/{id}/photos`, `PUT /orgs/{org}/waivers/{kind}`, `GET /media/{key}` |
| Platform admin | `GET /admin/users`, `PUT /admin/users/{id}/role`, `DELETE /admin/users/{id}` |

## Running locally

Requirements: Docker with Docker Compose and OpenSSL.

```bash
./scripts/init-env.sh
```

```bash
docker compose up --build
```

The first command creates `.env` with random secrets, the second starts
PostgreSQL, MinIO, the backend and the frontend. On start the backend applies
migrations and demo data itself, and the MinIO bucket is created automatically.

| What | Address |
|---|---|
| Website | http://localhost:3000 |
| API | http://localhost:8080/api/v1 |
| Swagger | http://localhost:8080/swagger/index.html |
| MinIO console | http://localhost:9001 (login `expedition`, password is `MINIO_PASSWORD` from `.env`) |

Stop: `docker compose down`. Wipe the database and files: `docker compose down -v`.

### Without Docker for the frontend and backend

The database and MinIO are still easier to run in Docker: `docker compose up postgres minio`.
Backend: copy `backend/.env.example` to `backend/.env`, fill in the secrets and
run `make run` in `backend/`. Frontend: Node 24, `npm ci` and `npm run dev` in
`frontend/` with `API_URL=http://localhost:8080`.

## Environment variables

Root `.env` for Docker Compose:

| Variable | Purpose |
|---|---|
| `POSTGRES_PASSWORD` | Application database password |
| `MINIO_PASSWORD` | MinIO password |
| `JWT_SECRET` | Token signing key, at least 32 characters |

Backend (`backend/.env.example`):

| Variable | Purpose | Default |
|---|---|---|
| `HTTP_ADDR` | Server address | `:8080` |
| `DATABASE_URL` | PostgreSQL connection string | required |
| `JWT_SECRET` | Token signing key | required |
| `ACCESS_TOKEN_TTL`, `REFRESH_TOKEN_TTL` | Token lifetimes | `15m`, `168h` |
| `MIGRATE_ON_START`, `SEED_ON_START` | Apply migrations and demo data on start | `true`, `false` |
| `MINIO_ENDPOINT`, `MINIO_ACCESS_KEY`, `MINIO_SECRET_KEY`, `MINIO_BUCKET` | File storage | bucket `media` |
| `CORS_ORIGINS` | Allowed frontend origins | `http://localhost:3000` |
| `LOG_LEVEL`, `LOG_FORMAT` | Log level and format | `info`, `text` |

Frontend (`frontend/.env.example`): `API_URL` is the backend address,
`COOKIE_SECURE=true` makes cookies HTTPS-only.

## Database and seed

The schema is goose migrations in `backend/migrations`, the demo data lives in
`backend/seed` with its own version table. In Docker both are applied when the
backend starts. Manually, from `backend/`:

```bash
MIGRATE_ON_START=true SEED_ON_START=true make run
```

Demo data: two organizations (the student club Step Up and the tour club Tau
Trek), past and upcoming events, registrations, a waitlist, attendance and
strikes. People and phone numbers are fictional.

Optionally, the real history of the Step Up club can be loaded on top of the
seed. `scripts/stepup-export.sql` is run in the club's Supabase SQL editor and
exports one JSON without phones, emails and emergency contacts;
`scripts/import_stepup.py` turns it into SQL for this database. Names, phones
and emergency contacts get fictional values, and five events are added around
the defense date so that every stage of an event is visible. The export file
itself is not stored in the repository.

```bash
python3 scripts/import_stepup.py scripts/stepup-export.csv > /tmp/stepup.sql
docker compose exec -T postgres psql -U expedition -d expedition < /tmp/stepup.sql
```

## Tests

| Type | What it checks | Command |
|---|---|---|
| Backend unit | Services on repository mocks: sign-up, waitlist, late cancellation, strikes, attendance, membership, auth, statistics; tokens and middleware | `cd backend && go test ./...` |
| Integration and API | A real Postgres in Docker: registration, login, refresh, roles and permissions, event CRUD, sign-up, 20 concurrent sign-ups for 5 spots, phone list admission, the organization dashboard | `cd backend && make test-integration` |
| Frontend unit | Pure frontend logic: sign-up states, attendance, strikes, phone numbers, formatting | `cd frontend && npm test` |
| E2E | A newcomer signs up, picks an organization, fills in the profile, joins and leaves an event open to newcomers; a failed login; organization search | `cd frontend && npx playwright test` with the system running |

Integration tests start Postgres themselves through testcontainers, so Docker
must be running. The concurrency test was checked to be able to fail: without
the event row lock, ten people got five spots. The E2E test picks the event
from the list instead of a fixed address, so it passes both on the seed and
on the imported Step Up data.

Latest run, December 14, 2026: 78 backend unit checks, the integration and
API tests, 305 frontend unit tests and E2E 3 of 3 pass.

## Address

The project is deployed locally: http://localhost:3000 after
`docker compose up --build`.

## Test accounts

For local use only, created by the seed data.

| Role | Email | Password |
|---|---|---|
| Platform admin and Step Up admin | `admin@expedition.kz` | `Admin2026!` |
| Step Up leader | `leader@stepup.kz` | `Leader2026!` |
| Step Up participant | `member@stepup.kz` | `Member2026!` |
| Guest without an organization | `guest@example.kz` | `Guest2026!` |
| Tau Trek admin | `tau@example.kz` | `Leader2026!` |

## Known limitations and next steps

- Sign-in is by email and password only. The diploma version will use
  Keycloak with Google sign-in ([docs/BACKEND.md](docs/BACKEND.md), in Russian).
- No password reset by email: the local version has nowhere to send emails.
- Official MinIO images stopped being published at the end of 2025, so the
  compose file uses the Bitnami build of MinIO.
- The current organization is kept in a cookie, not in the page address, so a
  link to a club page opens the organization the person has selected.
- Messages the leader copies into WhatsApp (announcements, invitations) are
  generated in Russian on every interface language.

## Contribution

Individual project: design, backend, frontend migration, tests and
documentation were done by the author.
