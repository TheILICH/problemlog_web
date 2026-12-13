# Problem Log

Web app to track competitive programming problems (Codeforces style). Each user signs up, logs their problems,
tags them, logs attempts (AC, WA, TLE...) and has a profile.

Stack: Go (chi + pgx), PostgreSQL 17, JWT + bcrypt, plain HTML/JS frontend on nginx, Docker Compose.

## Data model

![ER diagram](docs/er-diagram.png)

- **users ↔ profiles** (1-1): `profiles.user_id` is the primary key and a foreign key at once, so one profile per user
- **users → problems** (1-N): every problem has `user_id`, a user only sees and changes their own problems
- **problems → attempts** (1-N): adding an attempt also updates the problem status (AC → `solved`)
- **problems ↔ tags** (N-N): through `problem_tags`, tags are shared by all users
- deleting a user deletes their profile, problems, attempts and tag links (`ON DELETE CASCADE`)

Every table is prepopulated (`migrations/00002_seed_demo.sql`): 10 users, 10 profiles, 12 problems, 13 attempts,
12 tags, 20 problem-tag links.

## Main paths

🔒 = needs `Authorization: Bearer <token>`

| Path | Methods |
|---|---|
| `/auth/signup`, `/auth/login` | POST |
| `/me` | GET 🔒, PATCH 🔒 (username), DELETE 🔒 |
| `/me/password`, `/me/profile` | PUT 🔒 |
| `/problems` | GET 🔒, POST 🔒 |
| `/problems/{id}` | GET 🔒, PUT 🔒, PATCH 🔒, DELETE 🔒 |
| `/problems/{id}/attempts` | GET 🔒, POST 🔒 |
| `/problems/{id}/attempts/{attemptId}` | DELETE 🔒 |
| `/problems/{id}/tags` | GET 🔒 |
| `/problems/{id}/tags/{tagId}` | PUT 🔒 (attach), DELETE 🔒 (detach) |
| `/tags` | GET (public), POST 🔒 |
| `/tags/{id}` | GET (public), PATCH 🔒, DELETE 🔒 |
| `/tags/{id}/problems` | GET 🔒 |
| `/stats`, `/review` | GET 🔒 |
| `/health` | GET (public) |

Errors are always `{"error": "message"}`: `400` bad input, `401` no or bad token / wrong login,
`404` not found or belongs to another user, `409` duplicate username, problem or tag.

## Services

| Service | Port | What it is |
|---|---|---|
| `frontend` | 3000 | nginx serves `frontend/public/` and forwards `/api/...` to the backend |
| `backend` | 8080 | Go API, runs migrations on startup |
| `db` | none | PostgreSQL, reachable only from the backend |

The frontend sees only the backend (`frontend-net`), the backend sees the database (`backend-net`).

## Authentication

**Signup / login** → `POST /auth/signup` or `POST /auth/login`

```json
{ "username": "demo", "password": "password123" }
```

Response (`201` for signup, `200` for login):

```json
{
  "token": "eyJhbGciOiJIUzI1NiIs...",
  "expires_at": "2026-12-14T10:00:00Z",
  "user": { "id": 1, "username": "demo", "created_at": "...", "profile": { "...": "..." } }
}
```

- username: 3-30 of `a-z 0-9 _`, saved lowercase, unique
- password: 8-72 characters, stored as a bcrypt hash
- the token is a JWT signed with HS256 and `JWT_SECRET`, valid for 24 hours, `sub` = user id
- wrong username and wrong password give the same `401`, so usernames can not be guessed

**Protected requests** send `Authorization: Bearer <token>`. `requireAuth` (`internal/api/middleware.go`) checks the
signature, the expiry and that the user still exists, then passes the user id to the handler.

| File | What it does |
|---|---|
| `internal/auth/auth.go` | bcrypt hash / check, JWT issue / parse |
| `internal/api/middleware.go` | `requireAuth` |
| `internal/api/users.go` | signup, login, `/me` handlers |
| `internal/store/users.go` | SQL for users and profiles |

## Current user

| Request | Body | Response |
|---|---|---|
| `GET /me` | | `200` user with profile |
| `PATCH /me` | `{"username": "new_name"}` | `200` user, `409` if taken |
| `PUT /me/password` | `{"current_password": "...", "new_password": "..."}` | `204`, `400` if current is wrong |
| `PUT /me/profile` | `{"codeforces_handle": "...", "target_rating": 1600, "bio": "..."}` | `200` user |
| `DELETE /me` | | `204`, deletes everything of this user |

```json
{
  "id": 1,
  "username": "demo",
  "created_at": "2026-12-13T10:00:00Z",
  "profile": { "codeforces_handle": "demo_cf", "target_rating": 1600, "bio": "...", "updated_at": "..." }
}
```

## Frontend

Plain HTML + JavaScript modules, no build step (`frontend/public/`).

| Route | Access | What it does |
|---|---|---|
| `#/login`, `#/signup` | guests | log in / create account |
| `#/tags` | public | list of tags, logged-in users can add tags |
| `#/problems` | protected | my problems, add and delete |
| `#/problems/:id` | protected | edit problem (PUT), log and delete attempts |
| `#/profile` | protected | user info, change username, change password, edit profile, delete account |

- **JWT**: saved in `localStorage` after login and sent with every request (`js/api.js`). Protected routes check
  the token before they render. On a `401` the token is removed and the login page opens with "session expired".
  After login the user goes back to the page they wanted.
- **Errors**: the message from the API is shown under the form or on the page.
- **Loading**: pages show "Loading..." while data loads, buttons are disabled while a request runs.

| File | What it does |
|---|---|
| `js/app.js` | hash router, route guard, nav bar |
| `js/api.js` | `fetch` wrapper: token, JSON, errors, 401 handling |
| `js/ui.js` | HTML escaping, loading / error helpers, form submit with loading state |
| `js/pages/*.js` | one file per page |

## Run

```bash
cp .env.example .env
docker compose up --build
```

- Frontend: http://localhost:3000, log in with **demo / password123** (every seeded user has this password)
- API: http://localhost:8080

Reset the database: `docker compose down -v`.

## Postman

Import `postman/problem-log.postman_collection.json` → **Run collection**: 54 requests, 104 tests.
Signup creates a new user and saves the JWT into `{{token}}`. The collection sends it on every request,
public requests are set to **No Auth**. The last folder deletes that user, so the collection can run many times.
