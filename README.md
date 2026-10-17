# The Hive

The Hive is an iPhone-first workout planner for creating reusable workout
templates, scheduling them on a calendar, recording sets, timing rest periods,
and reviewing daily training totals. It combines an Expo/React Native client
with a Go REST API and PostgreSQL.

The project began as a university dissertation application. This repository is
a ground-up rebuild of that earlier prototype: Firebase/Convex-era data access
and phone authentication were replaced with an explicit Go/PostgreSQL backend,
revocable sessions, a typed API boundary, versioned migrations, automated
checks, and a reproducible Docker development environment while retaining the
original visual direction.

<table>
  <tr>
    <td><img src="docs/screenshots/onboarding.png" alt="The Hive onboarding screen" width="260"></td>
    <td><img src="docs/screenshots/auth-choice.png" alt="The Hive authentication choice screen" width="260"></td>
    <td><img src="docs/screenshots/login.png" alt="The Hive login screen" width="260"></td>
  </tr>
</table>

## Features

### Implemented

- Email/password registration and login with bcrypt password hashing.
- High-entropy opaque sessions stored as SHA-256 digests, restored securely on
  device, and revoked immediately on logout.
- Ordered workout-template creation, editing, deletion, and exercise reordering.
- Exercise targets for sets, repetitions, and weight with draft validation.
- Monday-first monthly calendar with planned, completed, and missed states.
- One workout assignment per user/date and support for unassigning or replacing
  a future assignment.
- Transactional assignment snapshots, so later template edits do not rewrite
  scheduled or historical workouts.
- Set-by-set completion/skipping, actual weight and repetitions, workout
  finalization, configurable rest periods, and a pause/extend/skip countdown.
- Daily exercise, repetition, and lifted-volume aggregates from the API.
- Loading, empty, validation, offline/network, timeout, expired-session, and
  server-error handling.
- Typed auth, tab, modal, and workout-execution navigation.
- Accessibility labels/roles/states on core controls and safe-area-aware layouts.

### Release work still required

- Validate the complete flow on supported iOS simulators and real devices.
- Replace example iOS/Android application identifiers and template store assets.
- Configure production HTTPS, database credentials, secrets, signing, and
  privacy disclosures.
- Confirm redistribution rights for the retained onboarding photo collage.
- Expand integration and UI coverage beyond the current focused test suite.

## Technology stack

| Area | Technologies |
| --- | --- |
| Mobile | Expo SDK 57, React Native 0.86, React 19, TypeScript |
| Navigation | React Navigation 7 (native stack and bottom tabs) |
| Server state | TanStack Query |
| Session storage | Expo Secure Store (native), in-memory fallback for web dev |
| API | Go 1.26, `net/http`, `log/slog` |
| Database | PostgreSQL 18, pgx, explicit SQL |
| Contract | OpenAPI 3.1 |
| Development | npm workspaces, Docker Compose |
| CI | GitHub Actions |

## Architecture

```text
Expo React Native client
  ├─ typed React Navigation flows
  ├─ AuthProvider + secure token storage
  ├─ TanStack Query cache/invalidation
  └─ typed fetch client with timeout and structured errors
                       │ REST/JSON
                       ▼
Go net/http API
  ├─ request ID, CORS, recovery, access log, auth middleware
  ├─ domain validation and stable error envelopes
  └─ explicit transactional PostgreSQL store
                       │
                       ▼
PostgreSQL tables, constraints, indexes, and assignment snapshots
```

The API deliberately uses the standard library instead of a large web framework
and explicit SQL instead of an ORM. Queries keep ownership visible, while
multi-row operations use transactions. API successes use a `{ "data": ... }`
envelope and failures expose stable public error codes without leaking SQL or
stack details.

TanStack Query owns remote data lifecycle and targeted invalidation; local form
and workout interaction state remains inside screens. Global client state is
limited to authentication, avoiding a broader store where it is not needed.

### Authentication

Registration and login return a random opaque token. Only its SHA-256 digest is
stored in PostgreSQL. Middleware digests the bearer token, checks expiry and
revocation, and attaches the current user to the request. Native clients store
the raw token with Expo Secure Store. This design makes logout revocation
immediate, with the trade-off of one indexed database lookup per authenticated
request.

### Assignment snapshots

Assigning a workout copies the template name, order, exercises, and set targets
into assignment rows in one transaction. Editing or deleting a template therefore
does not corrupt already scheduled work. Deleting a source template uses a
nullable reference so historical assignments remain available.

### Database and migrations

- Application-generated UUID primary keys.
- Case-insensitive per-user workout-name uniqueness.
- Ordered exercises and sets protected by uniqueness constraints.
- One assignment per user/date.
- Cascades for user-owned live data and assignment children.
- `ON DELETE SET NULL` from assignments to source templates.
- Indexes for sessions, workout order/ownership, assignment dates, and set order.
- Ordered migrations with recorded SHA-256 checksums; modifying an applied
  migration fails loudly.

More detail is available in [the architecture notes](docs/architecture.md),
[legacy discovery audit](docs/discovery.md), and
[OpenAPI contract](docs/openapi.yaml).

## Repository layout

```text
.
├── apps/mobile/              Expo React Native application
│   └── src/
│       ├── api/              typed HTTP client and models
│       ├── auth/             session bootstrap and persistence
│       ├── components/       shared visual primitives
│       ├── features/         domain-oriented screens and interactions
│       ├── navigation/       typed navigation graphs
│       └── theme/            design tokens
├── backend/
│   ├── cmd/api/              API process
│   ├── cmd/migrate/          migration process
│   ├── internal/             auth, domain, HTTP, storage, configuration
│   └── migrations/           ordered SQL schema changes
├── docs/                     design audit, architecture, API, screenshots
├── bin/                      local development and verification scripts
├── .github/workflows/        CI pipeline
└── docker-compose.yml
```

## Getting started

### Docker Compose

Requirements:

- Docker Engine or Docker Desktop with Compose v2
- An iOS simulator or physical device for native behavior

```bash
cp .env.example .env
./bin/start.sh
```

| Service | Local address |
| --- | --- |
| Expo/Metro | `http://localhost:8081` |
| API | `http://localhost:8080` |
| PostgreSQL | `localhost:5433` |

Useful commands:

```bash
./bin/logs.sh
./bin/logs.sh backend
./bin/restart.sh
./bin/stop.sh
```

`./bin/stop.sh` keeps the database volume. `./bin/reset-db.sh` asks for explicit
confirmation before removing it.

Docker runs Metro, not the iOS simulator. A physical phone must be on the same
network and needs `EXPO_PUBLIC_API_URL` to use the development machine's LAN
address. The Compose hostname `backend` is not reachable from the phone.

### Run from source

Requirements: Node.js 22.13+, npm, Go 1.26, and PostgreSQL.

Start the API and apply migrations with a host-reachable connection string:

```bash
cp .env.example .env
cd backend
DATABASE_URL='postgres://the_hive:development-only-password@localhost:5432/the_hive?sslmode=disable' go run ./cmd/migrate
DATABASE_URL='postgres://the_hive:development-only-password@localhost:5432/the_hive?sslmode=disable' go run ./cmd/api
```

In another terminal from the repository root:

```bash
npm ci
cp apps/mobile/.env.example apps/mobile/.env
npm run start --workspace @the-hive/mobile
```

The shown credentials are development placeholders only.

## Environment

| Variable | Purpose |
| --- | --- |
| `DATABASE_URL` | PostgreSQL connection used by API and migrations |
| `APP_ENV` | logging mode: `development`, `testing`, or `production` |
| `HTTP_ADDR` | API listen address, normally `:8080` |
| `SESSION_TTL_HOURS` | opaque session lifetime |
| `ALLOWED_ORIGINS` | comma-separated web-development CORS allowlist |
| `EXPO_PUBLIC_API_URL` | client-visible API URL including `/v1` |

Do not commit environment files or live credentials. Production requires TLS,
HTTPS, managed secrets, and reviewed origin/application identifiers.

## Testing and continuous integration

Run the repository verification suite:

```bash
./bin/lint.sh
./bin/test.sh
```

Or:

```bash
npm run format
npm run lint
npm run typecheck
npm run test:mobile

cd backend
go vet ./...
go test ./...
go build ./cmd/api ./cmd/migrate
```

The suite passed during the documentation audit on 16 October 2026. Current
mobile tests cover structured API errors, network/malformed-response behavior,
workout draft validation/totals, Monday-first date behavior, local date
formatting, and Roman numerals. Go tests cover password hashing, registration and
workout validation, session-token digests/UUIDs, health behavior, and protected
route enforcement. Store-level database transactions and full screen flows are
not yet covered by automated integration tests.

GitHub Actions runs formatting, linting, TypeScript, mobile tests, Expo web
export, Go formatting/vet/race tests/build, production backend image build,
Compose validation, and repository hygiene checks.

## Deployment

The backend Dockerfile includes a statically compiled, non-root production
image, and CI verifies that target. Docker Compose is for local development; the
repository does not contain a complete production hosting configuration or a
verified public application URL.

## Technical decisions and trade-offs

- **Opaque sessions over JWTs:** immediate revocation and no signing-key rotation,
  at the cost of a database lookup on authenticated requests.
- **Explicit SQL over an ORM:** transactions and query behavior remain visible,
  at the cost of more mapping code.
- **Snapshot assignments:** preserves scheduled/history semantics, at the cost of
  duplicated template data.
- **TanStack Query without Redux:** matches the app's server-heavy state model;
  complex offline editing would require revisiting that choice.
- **Hand-written typed client:** small and easy to inspect now; OpenAPI code
  generation may become worthwhile as the contract grows.
- **Dockerized Metro:** gives reproducible dependencies but cannot replace native
  simulator/device testing.

## Legacy comparison

The earlier `HiveV2` repository used Expo Router, Clerk/Firebase authentication,
and Convex documents/functions. It implemented phone auth, workout creation,
and calendar assignment, but its own README listed incomplete workout editing,
deletion, execution, completion state, and error communication. The rebuild uses
email/password auth, React Navigation, a Go API, relational PostgreSQL snapshots,
explicit error states, CI, and focused tests. See
[`docs/discovery.md`](docs/discovery.md) for the source audit and resolved legacy
inconsistencies.

## Security

Report vulnerabilities privately as described in [SECURITY.md](SECURITY.md).
Do not include credentials or personal data in a public issue.
