# Run OpalChat

## Backend

```sh
cp .env.example .env
docker compose up --build
```

Health check:

```sh
curl http://localhost:8080/health
```

Expected response:

```json
{
  "ok": true,
  "service": "OpalChat API"
}
```

## Frontend

```sh
cd frontend
flutter pub get
flutter run --dart-define=BACKEND_URL=http://localhost:8080
```

Production backend:

```sh
flutter run --dart-define=BACKEND_URL=https://opalchat.onrender.com
```

## MVP Flow

1. Create an account.
2. Choose a unique `@username`.
3. Open a DM by username.
4. Send text or image messages.
5. Restart the backend and app; messages reload from PostgreSQL and the local cache.
