# Task T3: Feature: sign-in

Feature: platform-admin | Plan row: T3 (steps T3.1-T3.5) | Deployables: api, gateway, admin | Endpoint: `AuthService.SignIn`, `POST /v1/auth/login`, sign-in page | Est: 20 h
Status: implemented and reviewed (2026-12-14): task and authz review Accept in round 2; project check and live tests pass. S2, S9, S18 and section 5 changed at review; the changes listed under "Changed after review" were not re-reviewed
Parent docs read: requirements AC1, AC16; system-design "Sign-in", "Login and tokens", "Configuration", "API contract"; db-design Q1; plan T3, "DB design coverage", "Test plan"

## 1. Task
A user signs in with a username and password, gets a one-hour token, and signs out in the web app. Sign-in is the only public route and ships with its rate limit. No RPC verifies the token yet: the authorizer is T4.

Done when:
- On the web: sign in as `admin`, try a wrong password, repeat until limited, sign out.
- The project check and `make live-test` pass.
- `api` refuses to start without `DATABASE_URL` or a token secret of at least 32 bytes.

Baseline (2026-12-14, `main` at `2002c22`): `scripts/check.sh` passed.

## 2. Business logic

### api (T3.1, T3.2)
- S1: the handler validates `username` (required, at most 64 characters) and `password` (required, at most 128). Failure: `INVALID_ARGUMENT` (400). It does not count against the limit.
- S2: the handler takes the client address: the last entry of `x-forwarded-for` (added by the gateway) when it is an IP address, without any zone, else the gRPC peer host. (Changed at review: any other text was kept in the limiter, which unbounded its memory.)
- S3: the service admits the attempt for the key (lower-case username, client address). Refused (`RESOURCE_EXHAUSTED`, 429) when recorded failures of the last 15 minutes plus attempts in progress reach 5. Check and reservation are one step.
- S4: it reads the user by `lower(username)` (Q1): ID, password hash, status.
- S5: it verifies the password. At most 4 verifications run at once; a fifth is refused (429) and not counted.
- S6: with no such user, the same argon2id work runs against a dummy hash and never matches.
- S7: unknown user, wrong password or deactivated user: record one failure, answer `UNAUTHENTICATED` (401) with one message, `invalid username or password`.
- S8: otherwise clear the key's failures and answer `access_token` and `expires_in = 3600`. The token is an HS256 JWT with `sub` (user ID), `iat`, `exp` (1 hour) and `iss = knowledge-hub-api`.
- S9: Postgres failure: `UNAVAILABLE` (503). Any other failure (including token signing): `INTERNAL`. In both, and on a request cancelled before the password is checked, the reservation is released without counting a failure. (Reworded at review: once checking has started, a wrong password still counts.)
- S10: the limiter holds at most 10,000 keys. Keys with no failure in the window and no attempt in progress are dropped. When still full, a new key evicts the one with the fewest failures, the oldest of those; a key with an attempt in progress is never evicted.
- S11: `api` reads `DATABASE_URL` and `AUTH_TOKEN_SECRET` and exits naming the one that is missing or too short. It does not connect at start. `make run` starts Postgres, loads `.env.local` and runs `cmd/api`.

```mermaid
flowchart TD
  A[SignIn] --> V{input valid}
  V -- no --> E400[400]
  V -- yes --> L{attempt left for user + address}
  L -- no --> E429[429]
  L -- yes --> U[read user by lower username]
  U -- store down --> E503[503, not counted]
  U --> S{verification slot free}
  S -- no --> E429
  S -- yes --> P[verify argon2id, dummy hash if no user]
  P --> M{matches and active}
  M -- no --> F[count failure] --> E401[401]
  M -- yes --> C[clear failures] --> T[200 token]
```

### gateway (T3.3)
- S12: registers `AuthService`; `POST /v1/auth/login` reaches `api`. `401` and `429` pass through with their message.
- S13: a request body over 1 MiB is refused with `413` before `api` is called (every route).
- S14: REST JSON uses the proto field names (`access_token`). The other marshaler defaults stay, so `/v1/greeting` answers as before.
- S15: the server gets a 10 s `ReadTimeout`, so a slow body on the public route cannot hold a connection for ever.

### admin web app (T3.4, T3.5)
- S16: Vite proxies `/v1` to `127.0.0.1:8080`.
- S17: one API client sends `Authorization: Bearer <token>` when a token is kept, and turns an error answer into a typed error with the status and a readable message (a network failure too).
- S18: a `401` on a request that carried a token drops the token and returns to sign-in. A `401` from sign-in itself shows a message on the form.
- S19: the sign-in page (`/login`) posts the form, keeps the token in `sessionStorage` and opens the home page. `401`, `429` and other failures show a message and keep the form. The button is disabled while the request runs.
- S20: without a token every other address goes to `/login`; with one, `/login` goes home. This is navigation only, not an access check.
- S21: "Sign out" drops the token and returns to `/login`. No server call.

Unchanged: `SayHello` and health on `api`, `GET /v1/greeting` and `/healthz` on the gateway, the home page's sample data.

### TLA+ model
`T3.tla` + `T3.cfg`; model-checked: yes (TLC 2.19, 2026-12-14). It models the attempts of one key inside one window: S3, S5, S7-S9, with 4 requests, limit 2, 2 slots.
Variables -> repo: `fails`, `reserved` = the key's entry in the in-memory limiter; `Verifying` = the verification slots.

Naive model (`Reserve = FALSE`, check the failures now and record later): `BoundedFailures` is violated, `fails = 3` with limit 2. `r1` fails; `r2` and `r3` are both admitted while `fails = 1`; both fail. So parallel requests get more guesses than the limit. The control: count the attempts in progress and reserve in the same step as the check, under the limiter's mutex. With it TLC reports no error (636 distinct states).

Atomicity map:
| Action | Code unit that makes it atomic | Step |
| --- | --- | --- |
| `Admit` | one limiter method, under one mutex | S3 |
| `TakeSlot` / `NoSlot` | one non-blocking send on a channel of size 4, in the argon2 adapter; `NoSlot` then releases in a second step | S5 |
| `Wrong`, `Right`, `Abort` | one limiter method, under the same mutex, called once per admitted attempt (deferred) | S7-S9 |

Guard map:
| Action | Guard and where it lives |
| --- | --- |
| `Admit` | failures in window + in progress < 5: `infrastructure/memory`; the numbers are set by `service` |
| `TakeSlot` | a free slot: `infrastructure/argon2` |
| `Wrong` / `Right` / `Abort` | the outcome: `service` |

Invariant map (the limiter is the real store, so the race test calls it concurrently, with `-race`):
| Invariant | Test (name) |
| --- | --- |
| `BoundedFailures` | `TestSignInLimiterConcurrentAttempts` (memory); `TestSignInConcurrentWrongPasswords` (`cmd/api`, real limiter and argon2: at most 5 get 401) |
| `BoundedSlots` | `TestPasswordVerifierRefusesWhenBusy` |
| `NoLeak` | `TestPasswordSignIn` (every path, incl. store down, busy and signing failure, finishes its reservation) |

Window expiry and eviction are outside the model; unit tests with a fake clock cover them.

## 3. Access
| Entry point / data access | Permission key (object) | Who may do it, conditions | Step that checks it | Denied-case test |
| --- | --- | --- | --- | --- |
| `AuthService.SignIn`, `POST /v1/auth/login` | public (`permissions-list.md` "Public sign-in", approved) | anyone; answers only a token; rate limited | S3, S5, S7 | wrong, unknown and deactivated give the same 401; the attempt after 5 failures and a 5th parallel verification give 429 |
| `users` read by username (hash, status) | none: only inside sign-in | the sign-in service | S4 | the response and errors carry no hash or user data |
| `/login` page | public: a static page | anyone | - | - |
| Other web pages | none: no data is read (sample data until T4) | any kept token, navigation only | S20 | without a token the address goes to `/login` |
| `SayHello`, health, `/healthz` | unchanged exceptions | as today | - | existing tests |

The token grants nothing in this task: nothing verifies it. Any active user can sign in, also a non-admin.

## 4. Impact
| Endpoint / RPC / page / feature | Table / caller | Change | Must stay the same | Proof |
| --- | --- | --- | --- | --- |
| `AuthService.SignIn` | `users` (read) | new | proto unchanged | `cmd/api` e2e, live test on seeds |
| `api` start-up | `cmd/api`, `CLAUDE.md` command | needs `DATABASE_URL` and a secret; `make run` | `API_ADDR`; no OpenFGA needed | config test |
| `SayHello` | gateway | none | same answers | existing e2e |
| `POST /v1/auth/login` | gateway, web app | new | - | gateway e2e |
| all gateway routes | JSON marshaler, body limit, read timeout | proto field names, 1 MiB, 10 s | greeting and error bodies | gateway e2e |
| web app, all pages | `App.tsx`, `AdminLayout` | sign-in required, sign-out button | menu, sample home page | Vitest, updated `App.test.tsx` |
| Docs | `permissions-list.md` (drop "Not built yet"), `service-contracts.md`, the three `ARCHITECTURE.md`, `docs/ARCHITECTURE.md` section 4, `CLAUDE.md` intro and commands, `decisions.md` (eviction rule) | describe what exists | - | review |

## 5. Risk
- Merge safety (plan): `api` now needs a database and a secret; the web app needs sign-in and a running stack. Rollback: revert the PR. No migration.
- Authorization: a new public entry point. Same answer and same argon2id cost for unknown, wrong and deactivated.
- Limit, accepted: it is per username and address, in memory, for one `api` instance; a restart resets it. A caller that reaches `api` directly (bound to 127.0.0.1) can choose `x-forwarded-for` and avoid it. Someone on the same address can block one account for 15 minutes. An attacker who fills 10,000 keys can only evict keys with as few or fewer failures.
- Four sign-ins kept in flight with made-up usernames fill the verification slots, so everyone else gets 429 meanwhile (added at review).
- Through the Vite proxy the gateway sees every browser as 127.0.0.1, so there the limit is per username (added at review).
- Each verification uses 64 MiB, so sign-in uses at most about 256 MiB.
- No TLS: passwords cross in clear text, local only (as designed).
- Out of scope: token verification and admin routes (T4), server-side logout, CORS, TLS, a shared limit, password change.

## 6. Tests
- Unit: `TestPasswordSignIn` (gomock: each outcome, order, reservation finished); limiter (window, success clears, eviction, concurrency); argon2 adapter (a seed hash verifies, wrong password, dummy, busy, malformed or oversized parameters); JWT adapter (claims, HS256, lifetime); handler and mapper (validation, client address); `ToStatus` (401, 429, 503); config loading.
- Integration (`make live-test`): Q1 against the seeds (mixed case, unknown, a NUL byte answers not found); the whole sign-in through `cmd/api` with real Postgres (`admin` succeeds, wrong is 401, deactivated is 401, then 429).
- Gateway e2e: login reaches `api` with the body, `access_token` in the answer, 401 and 429 pass through, 503 is generic, over 1 MiB is 413 with no call.
- Web (Vitest): client (header, errors, 401 drops the token), sign-in page (success, 401, 429), guard, sign out.
- E2E through the real entry point: `make run` + gateway + `npm run dev`, then `curl` and the browser check of the plan.
- Commands: `scripts/check.sh`, `make -C src/services/go/api live-test`.

New dependencies: `github.com/golang-jwt/jwt/v5`, `golang.org/x/crypto/argon2` (already indirect), both only in `infrastructure/`.

## Changed after review (user, 2026-12-14)
- The model is `User`, read through `UserRepository.FindUser`, which returns `*model.User`.
- Error handling moved out of `infrastructure/` (`layer-structure.md` rule 14): adapters return dependency errors as they are and a missing user as `nil, nil`; the service logs and maps them. Statuses in S9 are unchanged. It applies to the T2 adapters too, so a unit of work or `AccessWriter` failure is now the store's own error and `AccessLoader` names it `ErrUnavailable`.
- Every `api` function that returns a struct with an error returns a pointer, `nil` with the error (`layer-structure.md` "Operation signatures"), including the T2 and greeting code.

## Questions answered (only what the parent docs did not)
Defaults chosen here, to confirm at approval:
- A successful sign-in clears the failures of its key; a refused attempt does not extend the window.
- Eviction when the limiter is full (S10).
- A body over 1 MiB is `413`, on every route (S13); the 10 s read timeout (S15).
- `iss` is `knowledge-hub-api`.

## Blockers / Next step
No blockers. Left: confirm the browser check of "Done when", then merge the PR. For T4: nothing verifies the token yet, and the authorizer must read the user status on each request.
