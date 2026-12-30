# Challenge Day 100

Scaffolding for a modular, offline-first lifestyle and fitness tracker. The
universal fitness core is separate from the optional ibadah module.

## Structure

```text
backend/
  cmd/api/                  REST API entry point
  internal/core/fitness/    Fitness domain, service, repository, handler
  internal/core/recovery/   Deload scheduling
  internal/modules/ibadah/  Per-user optional module flag
  pkg/config/               Environment configuration
  pkg/response/             JSON response helpers
mobile/
  lib/core/                 Theme, API client, calories, local store
  lib/features/fitness/     Fitness summary
  lib/features/challenges/  Daily binary checklist
  lib/features/share_card/  Private-by-default achievement card
  lib/modules/ibadah/       Optional module UI
```

## Run locally

Backend (Go 1.27+; binds to localhost by default):

```sh
cd backend
go run ./cmd/api/main.go
```

The API listens on `127.0.0.1:8080` by default. Set `HOST` or `PORT` to change
the bind address or port. In Codespaces, use `HOST=0.0.0.0` only when you need
port forwarding, and keep the forwarded port private:

```sh
HOST=0.0.0.0 go run ./cmd/api/main.go
```

Set `IBADAH_ENABLED=true` to enable the optional module by default for users
without an explicit per-user setting. Check `GET /api/v1/health` and
`GET /api/v1/logs/daily?user_id=demo`.

Mobile (Flutter stable):

```sh
cd mobile
flutter pub get
flutter run -d web-server --web-hostname 0.0.0.0 --web-port 8081
```

In Codespaces, keep forwarded port `8081` private. For a local browser, use
`flutter run -d chrome` if Chrome is installed.

The mobile app currently uses an in-memory local store as the offline-first
integration point; replace it with a durable store when selecting persistence
requirements.
