# Secure Task Management API

Week 7 assessment: authentication and authorization with Go, Gin and PostgreSQL.

## Features
- Registration and login; passwords stored as salted bcrypt hashes
- JWT access tokens (HS256, 1 hour by default); signature, algorithm, expiry, issuer and audience are all checked
- Roles `admin` and `user`, with role and ownership checks in the backend
- Task CRUD, plus two admin-only endpoints
- Optional status filter and pagination on the task list

## Requirements
- Go 1.23 or newer
- PostgreSQL installed and running
- Postman

## Setup (Windows PowerShell)
1. Create the database (enter your PostgreSQL password when asked):
```powershell
psql -U postgres -c "CREATE DATABASE taskdb;"
```
If `psql` is not recognised, create a database named `taskdb` in pgAdmin instead.

2. Create the settings file, then replace `YOUR_PASSWORD` in `.env` with your PostgreSQL password:
```powershell
Copy-Item .env.example .env
```
3. Download the libraries and start the server:
```powershell
go mod tidy
go run ./cmd/server
```
On macOS or Linux use `cp .env.example .env`. The server starts on http://localhost:8080 and creates the tables itself.

## Configuration
| Variable | Meaning |
|---|---|
| `PORT` | HTTP port (default 8080) |
| `DATABASE_URL` | PostgreSQL connection string |
| `JWT_SECRET` | Token signing key, at least 32 characters |
| `TOKEN_TTL` | Token lifetime, for example `15m` or `1h` |
| `ADMIN_NAME`, `ADMIN_EMAIL`, `ADMIN_PASSWORD` | First admin account, created at startup if the email is not registered |

Registration always creates a `user`. An admin comes only from these variables or from another admin.

## Testing
All 11 assessment test cases, no database needed:
```powershell
go test -v ./...
```
Against the running server: import `postman/Secure_Task_API.postman_collection.json` into Postman and run the whole collection in order (Collection Runner). If you change `JWT_SECRET` or the admin details in `.env`, change the collection variables to match.

| # | Test case | Postman requests | Expected |
|---|---|---|---|
| 1 | Register a user | 01, 01b | 201 |
| 2 | Duplicate email | 02 | 409 |
| 3 | Valid login | 03, 03b, 03c | 200 |
| 4 | Wrong password | 04 | 401 |
| 5 | No token | 05 | 401 |
| 6 | Invalid or expired token | 06a, 06b | 401 |
| 7 | User creates a task | 07, 07b | 201 |
| 8 | User sees own tasks | 08, 08b, 08c | 200 |
| 9 | Another user's task | 09a to 09c | 403 |
| 10 | Admin-only operation as user | 10a, 10b | 403 |
| 11 | Admin manages another user's task | 11a to 11d | 200 |

## Frontend
A small Angular 20 app (standalone components, signals) in `frontend/` that demonstrates login, authentication and authorization.

### Run
Needs Node.js 20.19 or newer. Start the Go server first (port 8080), then in a second terminal:

```powershell
cd frontend
npm install
npm start
```
Open http://localhost:4200. `proxy.conf.json` forwards `/api` to the Go server, so no CORS setup is needed.

### Screens
| Screen | Who | What it shows |
|---|---|---|
| Register, Log in | Everyone | Account creation, login, error responses |
| Tasks | Logged in | Create, view, update, delete; users see their own, admins see all |
| Users | Admin | List users and change roles |
| Access checks | Logged in | Direct API calls showing 401 and 403 |

### Demonstration
1. Register two users. Use two browser tabs; each tab keeps its own login.
2. In each tab, log in and create a task. Note the ID of the second user's task.
3. In the first tab, open **Access checks** and run every button, using that ID.
4. Log in as the admin (from the backend `.env`) and update or delete that task.

**Expired token:** set `TOKEN_TTL=1m` in the backend `.env`, restart it, log in, wait just over a minute and open Tasks. You are signed out with "session has expired". Set it back to `1h` afterwards.

### Security notes
- Route guards only hide screens; every rule is enforced by the backend.
- The token is kept in `sessionStorage` and sent in the `Authorization` header. Scripts on the page can read it, so a production app should consider an HttpOnly cookie.

## Screenshots

### Registration and login

**01 Register user a**

![01 Register user a](screenshots/01-register-user-a-201.png)

**01b Register user b**

![01b Register user b](screenshots/01b-register-user-b-201.png)

**02 Duplicate email**

![02 Duplicate email](screenshots/02-duplicate-email-409.png)

**03 Login user a**

![03 Login user a](screenshots/03-login-user-a-200.png)

**03b Login user b**

![03b Login user b](screenshots/03b-login-user-b-200.png)

**03c Login admin**

![03c Login admin](screenshots/03c-login-admin-200.png)

**04 Wrong password**

![04 Wrong password](screenshots/04-wrong-password-401.png)

### Token checks

**05 No token**

![05 No token](screenshots/05-no-token-401.png)

**06a Invalid token**

![06a Invalid token](screenshots/06a-invalid-token-401.png)

**06b Expired token**

![06b Expired token](screenshots/06b-expired-token-401.png)

### Tasks

**07 Create task user a**

![07 Create task user a](screenshots/07-create-task-user-a-201.png)

**07b Create task user b**

![07b Create task user b](screenshots/07b-create-task-user-b-201.png)

**08 List own tasks**

![08 List own tasks](screenshots/08-list-own-tasks-200.png)

**08b Get own task**

![08b Get own task](screenshots/08b-get-own-task-200.png)

**08c Update own task**

![08c Update own task](screenshots/08c-update-own-task-200.png)

### Authorization

**09a View other user task**

![09a View other user task](screenshots/09a-view-other-user-task-403.png)

**09b Update other user task**

![09b Update other user task](screenshots/09b-update-other-user-task-403.png)

**09c Delete other user task**

![09c Delete other user task](screenshots/09c-delete-other-user-task-403.png)

**10a User lists users**

![10a User lists users](screenshots/10a-user-lists-users-403.png)

**10b User changes role**

![10b User changes role](screenshots/10b-user-changes-role-403.png)

### Admin

**11a Admin lists users**

![11a Admin lists users](screenshots/11a-admin-lists-users-200.png)

**11b Admin views user task**

![11b Admin views user task](screenshots/11b-admin-views-user-task-200.png)

**11c Admin updates user task**

![11c Admin updates user task](screenshots/11c-admin-updates-user-task-200.png)

**11d Admin deletes user task**

![11d Admin deletes user task](screenshots/11d-admin-deletes-user-task-200.png)

### Errors and own-task delete

**12a Deleted task not found**

![12a Deleted task not found](screenshots/12a-deleted-task-not-found-404.png)

**12b Missing title**

![12b Missing title](screenshots/12b-missing-title-400.png)

**12c Delete own task**

![12c Delete own task](screenshots/12c-delete-own-task-200.png)



## Project structure
```
cmd/server          start-up and wiring
frontend            Angular app
internal/config     environment settings
internal/model      data types and errors
internal/auth       password hashing and JWT
internal/service    business rules and authorization
internal/repository PostgreSQL queries
internal/httpapi    routes, middleware, handlers, tests
migrations          database schema
docs                API documentation
postman             Postman collection
```

## How a protected request is handled
1. The middleware reads `Authorization: Bearer <token>` and validates the token (401 if it fails).
2. It loads the user and current role from the database (401 if the account is gone).
3. Admin routes check the role (403).
4. The task service loads the task (404) and checks ownership (403).
5. Only then is the operation run.

## Security decisions
- The token payload holds only the user ID, because anyone can read a JWT payload.
- Unknown email and wrong password return the same response.
- Unknown JSON fields are rejected, so a client cannot set `role` or `created_by`.
- All SQL uses parameters. Internal errors are logged and a generic message is returned.
- Logs never contain passwords or tokens.

## Limitations
- No refresh tokens or logout endpoint: a token stays valid until it expires (deleting the user blocks it at once).
- No login rate limiting, account lockout or MFA.
- Runs over plain HTTP locally; use HTTPS in production.
- The admin user list is not paginated.