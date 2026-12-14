# API documentation

Base URL: `http://localhost:8080`. Bodies are JSON. Protected endpoints need `Authorization: Bearer <token>`.

## Endpoints
| Method | Path | Access | Success |
|---|---|---|---|
| POST | `/api/auth/register` | Public | 201 |
| POST | `/api/auth/login` | Public | 200 |
| GET | `/api/auth/me` | Logged in | 200 |
| POST | `/api/tasks` | Logged in | 201 |
| GET | `/api/tasks` | Admin: all tasks. User: own tasks | 200 |
| GET | `/api/tasks/{id}` | Admin or owner | 200 |
| PUT | `/api/tasks/{id}` | Admin or owner | 200 |
| DELETE | `/api/tasks/{id}` | Admin or owner | 200 |
| GET | `/api/admin/users` | Admin | 200 |
| PUT | `/api/admin/users/{id}/role` | Admin | 200 |

## Register: `POST /api/auth/register`
Name 2-100 characters; valid unique email (case is ignored); password at least 8 characters, at most 72 bytes.
```json
{"name": "Asha", "email": "asha@example.com", "password": "Password@1"}
```
201:
```json
{"data": {"id": 2, "name": "Asha", "email": "asha@example.com", "role": "user", "created_at": "2026-12-14T10:00:00Z"}}
```

## Login: `POST /api/auth/login`
```json
{"email": "asha@example.com", "password": "Password@1"}
```
200:
```json
{"data": {"token": "eyJhbGciOi...", "token_type": "Bearer", "expires_in": 3600,
  "user": {"id": 2, "name": "Asha", "email": "asha@example.com", "role": "user", "created_at": "2026-12-14T10:00:00Z"}}}
```

## Current user: `GET /api/auth/me`
Returns `{"data": <user>}` in the same shape as registration.

## Create task: `POST /api/tasks`
`title` required (max 150); `description` optional (max 2000); `status` is `Pending` (default), `In Progress` or `Completed`.
```json
{"title": "Write report", "description": "Week 7", "status": "Pending"}
```
201:
```json
{"data": {"id": 1, "title": "Write report", "description": "Week 7", "status": "Pending", "created_by": 2, "created_at": "2026-12-14T10:05:00Z"}}
```

## List tasks: `GET /api/tasks`
Optional query parameters. A user only ever gets their own tasks.

| Parameter | Meaning |
|---|---|
| `status` | `Pending`, `In Progress` or `Completed` (write the space as `%20`) |
| `page` | Page number, from 1 |
| `limit` | Tasks per page, 1 to 100 (default 10 when `page` is given) |

Without `page` and `limit`, all matching tasks are returned. `total` is the number of matches.

`GET /api/tasks?status=Pending&page=1&limit=5`

200:
```json
{"data": [{"id": 1, "title": "Write report", "description": "Week 7", "status": "Pending", "created_by": 2, "created_at": "2026-12-14T10:05:00Z"}],
 "page": 1, "limit": 5, "total": 1}
```

## Get task: `GET /api/tasks/{id}`
200: `{"data": <task>}`

## Update task: `PUT /api/tasks/{id}`
Replaces title, description and status; `title` and `status` are required.
```json
{"title": "Write report", "description": "Draft done", "status": "In Progress"}
```
200: `{"data": <task>}`

## Delete task: `DELETE /api/tasks/{id}`
200: `{"message": "task deleted"}`

## List users: `GET /api/admin/users`
200: `{"data": [<user>, ...]}`

## Change role: `PUT /api/admin/users/{id}/role`
```json
{"role": "admin"}
```
200: `{"data": <user>}`. Admins cannot change their own role.

## Errors
```json
{"error": {"code": "FORBIDDEN", "message": "you do not have permission to perform this action"}}
```
| Status | Code | When |
|---|---|---|
| 400 | `BAD_REQUEST` | Invalid JSON, field or id |
| 401 | `UNAUTHORIZED` | Missing, invalid or expired token |
| 401 | `INVALID_CREDENTIALS` | Wrong email or password |
| 403 | `FORBIDDEN` | Not your task, or admin role needed |
| 404 | `NOT_FOUND` | Task, user or endpoint does not exist |
| 409 | `EMAIL_TAKEN` | Email already registered |
| 500 | `INTERNAL_ERROR` | Unexpected server error |
