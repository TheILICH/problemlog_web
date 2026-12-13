# Problem Log

Full-stack app to track competitive programming problems: sign up, log your problems, tag them, log attempts
(AC, WA, TLE...) and keep a profile.

Stack: Go (chi + pgx), PostgreSQL 17, JWT (HS256) + bcrypt, plain HTML/JS frontend on nginx, Docker Compose.

## Requirements

| Requirement | Where |
|---|---|
| 3+ entities with one-to-one, one-to-many, many-to-many | users **1 ↔ 1** profiles, users **1 → N** problems, problems **1 → N** attempts, problems **N ↔ N** tags |
| 10+ records in every table | `migrations/00002_seed_demo.sql`: 10 users, 10 profiles, 12 problems, 13 attempts, 12 tags, 20 problem-tag links |
| Full CRUD, public GET, auth for POST/PUT/PATCH/DELETE | `internal/api/api.go`: public group and `requireAuth` group |
| Signup, login, JWT | `internal/auth/auth.go`, `internal/api/users.go`, `internal/api/middleware.go` |
| Frontend with 2+ protected routes | `#/profile`, `#/problems`, `#/problems/:id` (route guard in `frontend/public/js/app.js`) |
| Show user, change username and password | Profile page: `GET /me`, `PATCH /me`, `PUT /me/password` |
| API errors, loading states, JWT handling | `frontend/public/js/api.js`, `frontend/public/js/ui.js` |
| Frontend, backend, database as separate services | `compose.yaml`: `frontend`, `backend`, `db` |

## Data model

![ER diagram](docs/er-diagram.png)

- **users ↔ profiles** (1-1): `profiles.user_id` is the primary key and a foreign key at once, so one profile per user
- **users → problems** (1-N): every problem has `user_id`, a user only sees and changes their own problems
- **problems → attempts** (1-N): `attempts.problem_id` references `problems`
- **problems ↔ tags** (N-N): through `problem_tags`, composite primary key `(problem_id, tag_id)`
- deleting a user deletes the profile, problems, attempts and tag links (`ON DELETE CASCADE`)

## Authentication

- `POST /auth/signup` and `POST /auth/login` return a JWT, signed with HS256 and `JWT_SECRET`, valid for 24 hours.
  Its `sub` claim is the user id.
- Protected requests send `Authorization: Bearer <token>`. `requireAuth` checks the signature and expiry and that
  the user still exists, then puts the user id into the request context.
- Passwords are stored as bcrypt hashes. Changing the password needs the current password.
- Frontend: the token is kept in `localStorage` and added to every request. A `401` logs the user out and opens the
  login page. Protected routes check the token before they render.

## Run

```bash
cp .env.example .env
docker compose up --build
```

- Frontend: http://localhost:3000, log in with **demo / password123** (all 10 seeded users have this password)
- API: http://localhost:8080 (for Postman)

Reset everything: `docker compose down -v`.

The database only accepts connections from the backend (`backend-net`). The frontend container only talks to the
backend: nginx forwards `/api/...` to `backend:8080` (`frontend-net`).

## Frontend routes

| Route | Access | What it does |
|---|---|---|
| `#/login`, `#/signup` | guests | log in / create account |
| `#/tags` | public | list of tags, logged-in users can add tags |
| `#/problems` | protected | my problems, add and delete |
| `#/problems/:id` | protected | edit problem (PUT), log and delete attempts |
| `#/profile` | protected | user info, change username, change password, edit profile, delete account |

## Postman

Import `postman/problem-log.postman_collection.json` → **Run collection**: 54 requests, 104 tests.
Signup creates a new user and saves the JWT into `{{token}}`. The collection sends it on every request,
public requests are set to **No Auth**. The last folder deletes that user, so the collection can run many times.

## API

Base URL `http://localhost:8080`, JSON in and out. Errors: `{"error": "message"}`.

| Code | When |
|---|---|
| 400 | bad JSON, unknown field, bad id, value out of range, wrong current password |
| 401 | missing, invalid or expired token, wrong login |
| 404 | not found, or it belongs to another user |
| 409 | duplicate username, problem (`platform` + `external_id` per user) or tag name |

`*` = required field. 🔒 = needs `Authorization: Bearer <token>`.

| Method | URL | Body | Response |
|---|---|---|---|
| GET | `/health` | | 200 `{"status":"ok","db":"up"}` |
| POST | `/auth/signup` | `username*`, `password*` | 201 `{token, expires_at, user}` |
| POST | `/auth/login` | `username*`, `password*` | 200 `{token, expires_at, user}` |
| GET | `/tags`, `/tags/{id}` | | 200 tag[] / tag |
| GET 🔒 | `/me` | | 200 user with profile |
| PATCH 🔒 | `/me` | `username*` | 200 user |
| PUT 🔒 | `/me/password` | `current_password*`, `new_password*` | 204 |
| PUT 🔒 | `/me/profile` | `codeforces_handle`, `target_rating`, `bio` | 200 user |
| DELETE 🔒 | `/me` | | 204 |
| GET 🔒 | `/problems` | query: `tag`, `status`, `min_rating`, `max_rating` | 200 problem[] |
| POST 🔒 | `/problems` | `external_id*`, `title*`, `platform`, `rating`, `tags`, `notes` | 201 problem |
| GET 🔒 | `/problems/{id}` | | 200 problem |
| PUT 🔒 | `/problems/{id}` | same as POST + `status*`, replaces all fields | 200 problem |
| PATCH 🔒 | `/problems/{id}` | any of `title`, `rating`, `tags`, `status`, `notes` | 200 problem |
| DELETE 🔒 | `/problems/{id}` | | 204 |
| GET 🔒 | `/problems/{id}/attempts` | | 200 attempt[], newest first |
| POST 🔒 | `/problems/{id}/attempts` | `verdict*`, `minutes`, `attempted_at` | 201 attempt + `problem_status` |
| DELETE 🔒 | `/problems/{id}/attempts/{attemptId}` | | 204 |
| GET 🔒 | `/problems/{id}/tags` | | 200 tag[] |
| PUT 🔒 | `/problems/{id}/tags/{tagId}` | | 200 problem (attach, idempotent) |
| DELETE 🔒 | `/problems/{id}/tags/{tagId}` | | 204 (detach) |
| POST 🔒 | `/tags` | `name*`, `description` | 201 tag |
| PATCH 🔒 | `/tags/{id}` | `name`, `description` | 200 tag |
| DELETE 🔒 | `/tags/{id}` | | 204 |
| GET 🔒 | `/tags/{id}/problems` | | 200 my problems with this tag |
| GET 🔒 | `/stats`, `/review` | | 200 my stats / problems to redo |

Validation: username 3-30 of `a-z 0-9 _` (saved lowercase) · password 8-72 characters · `rating` and
`target_rating` 800-3500 · `status` todo / attempted / solved · `verdict` AC, WA, TLE, MLE, RE, CE · `minutes` 0-1440 ·
max 10 tags per problem.

```jsonc
// user (GET /me)
{ "id": 1, "username": "demo", "created_at": "2026-12-13T10:00:00Z",
  "profile": { "codeforces_handle": "demo_cf", "target_rating": 1600, "bio": "...", "updated_at": "..." } }

// problem
{ "id": 1, "platform": "codeforces", "external_id": "4A", "title": "Watermelon", "rating": 800,
  "tags": ["brute force", "math"], "status": "solved", "notes": "", "created_at": "..." }
```
