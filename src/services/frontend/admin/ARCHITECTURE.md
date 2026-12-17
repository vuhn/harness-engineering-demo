# Platform admin web app

The React app for the platform admin (`docs/features-list.md`, PA1 to PA7). Today it has sign-in, sign-out, a home page, the tenants (list, create, view, rename, assistant switch, suspend, reactivate, delete and members), the users (list and search, create, view, rename, deactivate and reactivate) and the platform admins (list, grant and revoke), all from the API. `docs/harness/layer-structure.md` does not apply to frontend apps.

Stack: React and TypeScript, built by Vite; Ant Design for the UI; React Router; Vitest and Testing Library; oxlint (rules in `.oxlintrc.json`, including the Rules of Hooks). Needs Node 22.22 or later.

```bash
npm ci          # install
npm run dev     # http://localhost:3000
npm run check   # lint, tests, type check and build (part of scripts/check.sh)
```

| Path | Content |
| --- | --- |
| `src/main.tsx`, `src/App.tsx` | Entry point, theme provider and routes |
| `src/theme.ts`, `src/styles.css` | Ant Design tokens and the few layout styles |
| `src/api/` | The only calls to the gateway (`client.ts`), sign-in (`auth.ts`), tenants (`tenants.ts`), users and platform admins (`users.ts`) and the kept token (`session.ts`) |
| `src/layout/` | The sidebar and content frame |
| `src/pages/` | One component per route |
| `src/components/` | Parts of pages: `TenantList.tsx`, `TenantMembers.tsx`, the tenant and user forms, `UserStatusActions.tsx`, `GrantAdminForm.tsx`, `ConfirmDialog.tsx` for destructive actions, `UserPicker.tsx`, and the loading and failure handling (`useLoad.ts`, `LoadError.tsx`) |

## Rules

- The app decides no access. `api` checks every permission; hiding a button is not a check.
- The app reaches the backend only through the REST `gateway`, by way of the Vite proxy (`/v1` to `127.0.0.1:8080`), so no CORS.
- The token is kept in `sessionStorage`. A `401` on a request that carried it drops it and shows the sign-in page.
- To sign in locally, run `api` (`make fga-setup`, `make fga-load`, `make run`) and the gateway.
