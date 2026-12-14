# Secure Task Manager: frontend

A small Angular 20 app (standalone components, signals) for the Week 7 API.

## Run
Needs Node.js 20.19 or newer. Start the Go server first (port 8080), then in a second terminal:

```powershell
cd frontend
npm install
npm start
```
Open http://localhost:4200. `proxy.conf.json` forwards `/api` to the Go server, so no CORS setup is needed.

## Screens
| Screen | Who | What it shows |
|---|---|---|
| Register, Log in | Everyone | Account creation, login, error responses |
| Tasks | Logged in | Create, view, update, delete; users see their own, admins see all |
| Users | Admin | List users and change roles |
| Access checks | Logged in | Direct API calls showing 401 and 403 |

## Demonstration
1. Register two users. Use two browser tabs; each tab keeps its own login.
2. In each tab, log in and create a task. Note the ID of the second user's task.
3. In the first tab, open **Access checks** and run every button, using that ID.
4. Log in as the admin (from the backend `.env`) and update or delete that task.

**Expired token:** set `TOKEN_TTL=1m` in the backend `.env`, restart it, log in, wait just over a minute and open Tasks. You are signed out with "session has expired". Set it back to `1h` afterwards.

## Security notes
- Route guards only hide screens; every rule is enforced by the backend.
- The token is kept in `sessionStorage` and sent in the `Authorization` header. Scripts on the page can read it, so a production app should consider an HttpOnly cookie.
