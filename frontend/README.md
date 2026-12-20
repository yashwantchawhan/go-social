# Go Practice Social — React frontend

A responsive React + TypeScript + Vite frontend for the existing Go/Chi/PostgreSQL backend. All visible social actions use HTTP requests. There is no bundled production data, authentication server, or SendGrid key.

## Run locally on your Mac

1. Extract this archive. Copy the included `frontend/` directory into your existing Go project (alongside `cmd/`, `internal/`, `go.mod` and `Makefile`).
2. Start PostgreSQL and the existing Go API, using your normal workflow:

   ```sh
   # From go-practice-social/
   make run
   ```

   Ensure your API is listening at http://localhost:3000. If you use another port, configure it in step 3.

3. In a second terminal:

   ```sh
   cd go-practice-social/frontend
   cp .env.example .env.local
   npm ci
   npm run dev
   ```

   Open http://localhost:5173. Node 22.6+ is required for the included tests; Node 22 LTS or newer is recommended.

The Vite development proxy forwards `/v1/*` requests from the browser to `GO_API_TARGET` (default http://localhost:3000), so local development does not require broad CORS settings. Both applications must run on your Mac. A hosted frontend cannot directly reach a Go server running on someone else's localhost.

## API integration

The API wrapper is in `src/api.ts`. It unwraps the backend's `{"data": ...}` envelope, recognizes `{"error":"..."}`, and handles empty 204 responses. Login sends the email and password to Go, then calls GET /v1/users/me with the returned Bearer token. Only an active profile from that protected endpoint opens the feed. The token is kept in memory (a reload signs out); credentials and tokens are not logged or persisted by this frontend. A 401 from a request carrying the current token signs the user out.

| Action | HTTP contract |
| --- | --- |
| Register | POST /v1/auth/register — username, email, password |
| Activate | POST /v1/auth/activate — token |
| Login | POST /v1/auth/login — email, password (configurable) |
| Get current profile | GET /v1/users/me — Authorization: Bearer <token> |
| Look up another profile | GET /v1/users/{userID} |
| Personalized feed | GET /v1/users/{userID}/feed?limit=10&offset=0&sort=desc |
| Feed filtering | search, title, content, tags (CSV), since, until (RFC3339) |
| Create post | POST /v1/posts/ — title, content, tags |
| View post and comments | GET /v1/posts/{postID} |
| Update post | PATCH /v1/posts/{postID} — title, content, tags |
| Delete post | DELETE /v1/posts/{postID} |
| Add comment | POST /v1/posts/{postID}/comments — content |
| Follow | PUT /v1/users/{targetID}/follow — {"user_id": currentUserID} |
| Unfollow | PUT /v1/users/{targetID}/unfollow — {"user_id": currentUserID} |

### Login contract — confirmed from Postman

The Go login response has the following structure (synthetic example):

```json
{"data":{"token":"<JWT>","token_type":"Bearer","user":{"id":119,"username":"test_user","is_active":true}}}
```

The client intentionally does not rely on the user included in the login response. It sends `Authorization: Bearer <JWT>` to `GET /v1/users/me` and expects:

```json
{"data":{"id":119,"username":"test_user","email":"test@example.test","is_active":true}}
```

If either request fails, or the profile is inactive or malformed, the sign-in form remains visible. The earlier optional unauthenticated development-user mode has been removed. The default routes match the Go API in Postman and can be configured in `.env.local` if they change. Restart Vite after any environment configuration change.

To integrate an update without replacing your local setup: back up your frontend changes, copy the updated `src/api.ts`, `src/types.ts`, `src/Auth.tsx`, and `src/App.tsx` into your existing frontend. Keep your local `.env.local` and ensure `GO_API_TARGET=http://localhost:3000`. The included Vite proxy must forward `/v1` to your Go backend. If your project still contains the Vite starter, use the entire frontend directory instead. Run `npm ci`, then `npm run dev`.

### Activation email

Existing email links targeting the Go activation page can continue unchanged. To instead use the React activation screen locally, set the Go mailer's configured frontend URL to `http://localhost:5173` and restart the Go API. The link becomes `http://localhost:5173/activate?token=...`. The page shows a confirmation button, removes the token from the visible URL, and sends the token only in a POST to `/v1/auth/activate`. Do not enable activation on GET. Do not log the full activation URL or token in production.

## Important backend assumptions

- Your earlier create-post handler had a hardcoded `UserID: 1`. Ensure BOTH create-post and create-comment handlers obtain the author from the authenticated user context. The frontend does not send an author ID for these requests and cannot enforce authorship.
- The existing follow/unfollow endpoints accept the follower ID in the request body. For production, derive the acting user from the verified token, not from a client-supplied ID; verify authorization and ownership for updates/deletes and feed access.
- There is no supplied endpoint for a user directory or existing relationship state. The People screen looks up users by ID, lists authors from your loaded feed, and offers explicit Follow/Unfollow actions rather than pretending to know their initial relationship status.
- If your authenticated API changes endpoint or payload contracts, edit `src/api.ts` rather than the UI components.
- The Go server's current optimistic-locking query checks the version it loads during the update request. For end-to-end stale editor detection, a future API contract should accept an expected version/If-Match from the client. This UI handles 409 responses from the current API without inventing an unsupported version field.
- For production, serve the static `dist/` from a web server with an SPA fallback for `/activate` and route `/v1` to the Go API over HTTPS. Production authentication, session expiry/revocation, rate limiting, token handling, and authorization remain backend responsibilities. Do not place database passwords, SendGrid keys, or JWT signing secrets in any VITE_* variable.

## Source layout

```text
frontend/
  src/
    api.ts      # API wrapper, login adapter, error handling
    types.ts    # TypeScript models
    App.tsx     # navigation, feed, filters, profiles, follow/unfollow
    Auth.tsx    # login, registration, activation
    Posts.tsx   # post editor, cards, comments
    styles.css  # responsive design
    main.tsx
  tests/
    api.test.ts
    mock-api.mjs
    browser_smoke.py
  vite.config.ts
  .env.example
  package.json
  package-lock.json
```

## Test and build

```sh
npm test
npm run build
```

The included API unit tests verify query serialization, the two-step login flow, rejected credentials, rejected tokens and inactive profiles, request headers and payloads, 204 responses and errors. To test in isolation from PostgreSQL, run the **test-only** fixture in a terminal:

```sh
node tests/mock-api.mjs
```

Then in another terminal:

```sh
GO_API_TARGET=http://127.0.0.1:3199 npm run dev
```

The fixture accepts only the synthetic credentials used in the tests and returns synthetic records. It requires the test Bearer token on protected routes. Never expose it publicly or submit real passwords. The normal app uses your Go server by default.


### Optional browser smoke test

With the local mock server and Vite running as above, install Python Playwright and its test browser in a separate virtual environment:

```sh
python3 -m venv .venv
source .venv/bin/activate
pip install playwright
python -m playwright install chromium
python tests/browser_smoke.py
```

The test performs mock-only registration, rejected login, successful login plus authenticated /me, activation, search, comments, follow/unfollow, post CRUD, sign-out, rejected-session sign-out, and a narrow-screen overflow check. Restart the fixture before repeating tests. Never run this against a real database or production API. For this authentication update, the TypeScript build and all six API tests passed, as did real HTTP calls through the Vite proxy to the isolated fixture (successful login, /me and feed; rejection of wrong credentials, missing token and invalid token). The updated full browser smoke test could not run because a working Chromium binary was unavailable. End-to-end testing against your Go/PostgreSQL instance still needs to be done on your Mac.
