# OpalChat API

Base URLs:

- DEV: `http://localhost:8080`
- PROD: `https://opalchat.onrender.com`

## Health

`GET /health`

```json
{
  "ok": true,
  "service": "OpalChat API"
}
```

## Auth

- `POST /api/auth/register`
- `POST /api/auth/login`
- `POST /api/auth/logout`
- `GET /api/me`
- `PUT /api/me`

## Users

- `GET /api/users/check?username=opal`
- `GET /api/users/search?q=opal`
- `GET /api/users/:username`

## Direct Messages

- `GET /api/conversations`
- `POST /api/conversations/dm`
- `GET /api/conversations/:id/messages`
- `POST /api/conversations/:id/messages`
- `POST /api/conversations/:id/read`

## Media

- `POST /api/media`
- `GET /uploads/:filename`

## WebSocket

Connect:

`GET /ws?token=<jwt>`

Send message:

```json
{
  "type": "message.send",
  "client_id": "local-1",
  "conversation_id": "conversation-id",
  "content": "Hello",
  "message_type": "text"
}
```

Server event:

```json
{
  "type": "message.created",
  "client_id": "local-1",
  "message": {}
}
```
