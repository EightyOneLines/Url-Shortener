# URL Shortener

A URL shortener REST API in Go with JWT authentication, per-user link management, click analytics, rate limiting, and a Redis cache.

## Features
- Register/login with bcrypt-hashed passwords and JWT auth
- Per-user links, enforced in SQL (`WHERE code = ? AND user_id = ?`)
- Base62 short codes derived from auto-increment IDs, so they never collide
- 302 redirects so every click reaches the server
- Async click counting: buffered channel, background worker, batched transactional flush
- Token-bucket rate limiter (per IP) on auth and create endpoints
- Redis cache-aside for redirects, which falls back to the DB if Redis is down

## Endpoints
| Method | Path | Auth | Description |
|---|---|---|---|
| POST | /register | no | Create account |
| POST | /login | no | Returns JWT |
| POST | /shorten | yes | Create short link |
| GET | /{code} | no | Redirect (302) |
| GET | /stats/{code} | no | Click stats |
| GET | /my/urls | yes | List your links |
| DELETE | /urls/{code} | yes | Delete your link |

## Run
```
docker run -d --name redis -p 6379:6379 redis:7
go run .
```
Environment variables: `JWT_SECRET` (set this in real use), `REDIS_ADDR` (default `localhost:6379`).

## Design decisions
- **302, not 301:** browsers don't cache it, so every click is counted and targets can change.
- **Base62 from the DB id:** no collision checks needed, and codes stay short.
- **Batched click writes:** keeps the database write off the redirect path. Trade-off: counts lag by up to 2s, and a crash can lose that window.
- **In-memory rate limiter:** fine for one instance. For several, the buckets would move to Redis.
- **SQLite first:** zero setup. Postgres is the upgrade for concurrent writers and multiple instances.
