# OpalChat

OpalChat is a username-first direct messaging MVP inspired by the simplicity of WhatsApp without phone numbers, contact syncing, feeds, groups, bots, calls, or enterprise sprawl.

## Structure

```text
opalchat/
  backend/   Go, Gin, Gorilla WebSocket, PostgreSQL
  frontend/  Flutter, Riverpod, GoRouter, SQLite cache
  infra/     Render blueprint
  docs/      Run and API notes
```

## Run

```sh
cp .env.example .env
docker compose up --build
```

In another terminal:

```sh
cd frontend
flutter pub get
flutter run --dart-define=BACKEND_URL=http://localhost:8080
```

Render backend URL:

```text
https://opalchat.onrender.com
```

Health:

```sh
curl http://localhost:8080/health
```

See [docs/RUN.md](docs/RUN.md) and [docs/API.md](docs/API.md).
