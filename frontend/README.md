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

The API wrapper is in `src/api.ts`. It unwraps the backend's `{"data": ...}` envelope, recognizes `{"error":"..."}`, and handles empty 204 responses. Login uses a Bearer token in memory (a reload signs out); credentials and tokens are not logged or persisted by this frontend.

| Action | HTTP contract |
| --- | --- |
| Register | POST /v1/auth/register — username, email, password |
| Activate | POST /v1/auth/activate — token |
| Login | POST /v1/auth/login — email, password (configurable) |
| Get current profile | GET /v1/users/{userID} |
| Personalized feed | GET /v1/users/{userID}/feed?limit=10&offset=0&sort=desc |
| Feed filtering | search, title, content, tags (CSV), since, until (RFC3339) |
| Create post | POST /v1/posts/ — title, content, tags |
| View post and comments | GET /v1/posts/{postID} |
| Update post | PATCH /v1/posts/{postID} — title, content, tags |
| Delete post | DELETE /v1/posts/{postID} |
| Add comment | POST /v1/posts/{postID}/comments — content |
| Follow | PUT /v1/users/{targetID}/follow — {"user_id": currentUserID} |
| Unfollow | PUT /v1/users/{targetID}/unfollow — {"user_id": currentUserID} |

### Login contract — verify with Swagger

The previous Go examples did not include your final login handler. The default is `/v1/auth/login`; if your implementation uses `/v1/auth/token`, update `VITE_LOGIN_PATH` in `.env.local`, then restart Vite.

Supported login response examples:

```json
{"data":{"token":"<JWT>","user":{"id":1,"username":"yashwant"}}}
```

```json
{"data":{"access_token":"<JWT>","user_id":1}}
```

A token string in the `data` envelope is also supported if the JWT has a numeric `sub`, `user_id`, `userID`, or `id` claim, or if the configured `VITE_ME_PATH` returns a user profile. Reading a JWT subject here is only for choosing the profile path; the Go backend must verify the token. If your response structure differs, only the login adapter in `src/api.ts` needs to change.

If login is not yet available, enable `VITE_ALLOW_DEV_USER=true` in `.env.local` to browse a local unprotected API by a test user ID. This is deliberately labeled unauthenticated and is disabled in production builds.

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

The included API unit tests verify query serialization, token response normalization, request headers and payloads, 204 responses and errors. To test in isolation from PostgreSQL, run the **test-only** fixture in a terminal:

```sh
node tests/mock-api.mjs
```

Then in another terminal:

```sh
GO_API_TARGET=http://127.0.0.1:3199 npm run dev
```

The fixture accepts fake login credentials and returns synthetic records. Never expose it publicly or submit real passwords. The normal app uses your Go server by default.


### Optional browser smoke test

With the local mock server and Vite running as above, install Python Playwright and its test browser in a separate virtual environment:

```sh
python3 -m venv .venv
source .venv/bin/activate
pip install playwright
python -m playwright install chromium
python tests/browser_smoke.py
```

The test performs mock-only registration, login, activation, search, comments, follow/unfollow, post CRUD, sign-out, and a narrow-screen overflow check. Restart the fixture before repeating tests. Never run this against a real database or production API. The environment used for delivery passed these browser flows with a headless Chromium binary and the supplied mock API.
