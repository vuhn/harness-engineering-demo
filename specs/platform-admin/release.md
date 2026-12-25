# Release: platform-admin

Status: written 2026-12-17, waiting for approval.

Only the local environment exists; cloud deployment is out of scope. Nothing here is for production.

## Release note

A platform admin can now sign in to the admin web app (`http://localhost:3000`) and run the system:

- **Tenants:** list, create with a first tenant admin, view, rename, suspend, reactivate and delete (soft, by typing the name), and switch the AI assistant on or off.
- **Users:** list, search, create, view, rename, deactivate and reactivate.
- **Memberships:** add an existing user to a tenant, change the role (tenant admin or member), remove.
- **Platform admins:** grant and revoke. The last active platform admin, and a tenant's last active tenant admin, cannot be removed.

Who is affected and what behaves differently:

- **Breaking:** `GET /v1/greeting` and the gRPC `GreetingService.SayHello` are removed. Their only clients were in this repo.
- The admin web app now needs sign-in and a running stack. Sample data is gone.
- `api` now needs Postgres, OpenFGA and a token secret, and refuses to start without them.
- Sign-in gives a one-hour token. There is no refresh, and signing out only drops the token in the browser.
- Five failed sign-ins in 15 minutes for one username and address are refused with `429`. The count is in memory.

Known limits:

- A user cannot change their password, so the platform admin knows every initial password. Accepted for a local demo only.
- No TLS between the web app, gateway and `api`.
- A tenant page left open after the tenant is deleted elsewhere keeps showing it until reloaded.
- On a 400 px screen the open menu squeezes the page.

## Pre-release checklist
- [ ] All `plan.md` tasks merged (T1-T9: PRs #12, #13, #14, #17, #20, #25, #26)
- [ ] `scripts/check.sh` green on `main`
- [ ] `make -C src/services/go/api live-test` and `integration-test` green
- [ ] Test run accepted: `test-runs/2026-12-17-1.md` (commit 370414b: 64 pass, TC-041 not run). No product code has changed since
- [ ] Migration `00009` reviewed (`db-design.md` section 9): two indexes, no table or data change
- [ ] Restore point taken (guideline step 2)
- [ ] Config changes below applied

## Guideline (in order, for the person releasing)

Run from the repo root, on an up-to-date `main`. Needs Docker, Go and Node >= 22.22. Stop any running `api`, gateway and web app first.

1. Start Postgres and OpenFGA.
   ```bash
   make fga-up
   ```
   Verify: `docker compose -f infra/compose.yaml ps` shows `postgres` and `openfga` running.
2. Take a restore point, outside the repo.
   ```bash
   docker compose -f infra/compose.yaml exec -T postgres pg_dump -U postgres -Fc knowledge_hub > ~/knowledge_hub-before-platform-admin.dump
   ```
   Verify: the file is not empty.
3. Apply the migrations.
   ```bash
   make -C src/services/go/api migrate-up
   make -C src/services/go/api migrate-status
   ```
   Verify: `00009_platform_admin_indexes.sql` is applied. If it failed, drop whichever of `tenants_name_idx` and `users_search_trgm_idx` exist (`DROP INDEX CONCURRENTLY <name>`) and run `migrate-up` again. Do not run `migrate-down` for a failed build: it reverts the migration before.
4. Load the demo data. It holds the first platform admin, `admin`; there is no other way to create the first one.
   ```bash
   make -C src/services/go/api seed
   ```
5. Set up OpenFGA and load the access data, in this order.
   ```bash
   make -C src/services/go/api fga-setup
   make -C src/services/go/api fga-load
   ```
   Verify: `fga-setup` prints the store and model IDs, `fga-load` exits without an error, and `src/services/go/api/.env.local` exists.
6. Start `api`, the provider, first (terminal 1).
   ```bash
   make -C src/services/go/api run
   ```
   Verify: it stays up and listens on `127.0.0.1:50051`.
7. Start the gateway (terminal 2).
   ```bash
   (cd src/services/go/gateway && go run ./cmd/gateway)
   ```
   Verify: `curl -i http://127.0.0.1:8080/healthz` is `200`, and `curl -i http://127.0.0.1:8080/v1/platform/tenants` is `401`.
8. Start the web app (terminal 3).
   ```bash
   (cd src/services/frontend/admin && npm ci && npm run dev)
   ```
   Verify: `http://localhost:3000` shows the sign-in page.

Never run outside a local machine: `make seed` (published demo passwords), `migrate-down`, `docker compose down -v` (destroys all data), and the preshared key and passwords in `infra/compose.yaml`.

## Config / env / infra changes
- New container `openfga` on `127.0.0.1:8081`, with its own `openfga` database in the existing Postgres (`infra/compose.yaml`).
- `api` settings, written by `fga-setup` to the git-ignored `.env.local`: `DATABASE_URL`, `AUTH_TOKEN_SECRET` (at least 32 bytes), `FGA_API_URL`, `FGA_API_TOKEN`, `FGA_STORE_ID`, `FGA_MODEL_ID`.
- After any change to `openfga/model.fga`, run `fga-setup` again and restart `api`: the model ID is pinned.
- No feature flags. No Terraform change.

## Verification after release
1. Sign in on the web as `admin` (password: header of `src/services/go/api/seeds/00001_identity.sql`). The home page lists Acme, Globex and Initech.
2. Open "Users" and "Platform admins": both load, and `admin` is listed.
3. Create a tenant, suspend it, reactivate it, then delete it.
4. Sign out, sign in as `alice`: every page says it is not allowed.
5. In the `api` log, step 3 left one `"msg":"activity"` record per change, and no password or token.

## Rollback

The whole feature, back to the last commit before it (`0719b59`). This also leaves out the other changes merged since.

1. Stop the web app, gateway and `api`.
2. Revert the indexes while the migration file is still there. `00009` is the latest migration, so this reverts only it.
   ```bash
   make -C src/services/go/api migrate-down
   ```
3. Run the old version:
   ```bash
   git switch --detach 0719b59
   ```
4. Start the services as that commit's `CLAUDE.md` says.

To remove it from `main` instead, revert the feature's PRs newest first (#26, #25, #20, #17, #14, #13, #12) on a branch, and open a PR. Expect conflicts with the refactors merged in between, and `buf breaking` will need a temporary ignore for the removed proto files.

Data: no migration here changes or deletes rows, so the restore point is only a safeguard. Tenants, users and memberships changed through the feature stay as they are. A deleted tenant cannot be restored by the application. The `openfga` database stays and is unused by the old version.

Restore point, only if data is damaged (**overwrites the current database**):
```bash
docker compose -f infra/compose.yaml exec -T postgres pg_restore -U postgres -d knowledge_hub --clean --if-exists < ~/knowledge_hub-before-platform-admin.dump
```
Then point `api` at a new, empty OpenFGA store, because `fga-load` only adds tuples and the old store would keep access the restored database does not have:
```bash
(cd src/services/go/api && DATABASE_URL='postgres://postgres:postgres@127.0.0.1:5433/knowledge_hub?sslmode=disable' \
  FGA_API_URL=http://127.0.0.1:8081 FGA_API_TOKEN=local-fga-key go run ./cmd/fga-setup -store knowledge-hub-restored)
make -C src/services/go/api fga-load
```
Later `make fga-setup` runs go back to the default store, so repeat the `-store` command instead until the old store is deleted.

## What to watch

There is no log platform and no on-call: the person releasing reads the `api` and gateway terminals while using the app.

- **`503` on a change.** Postgres or OpenFGA was unavailable. A failed commit after the OpenFGA write can leave **more access** than the database shows. Repair it at once:

  | Failed action | Repair |
  | --- | --- |
  | grant platform admin (full platform access) | revoke that user |
  | add or promote a member | remove or demote them |
  | switch the assistant on | switch it off |

  For any other action, repeat it.
- **No platform admin can act, though Postgres shows one:** run `make -C src/services/go/api fga-load`.
- **`401` or `403` for `admin`:** check the user's status and that `api` uses the store and model of `.env.local`.
- **`429` on sign-in:** wait 15 minutes, or restart `api`.
