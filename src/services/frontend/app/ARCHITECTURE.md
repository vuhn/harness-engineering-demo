# Tenant web app

The React app for tenant users (`docs/features-list.md`, layer A). Today it has sign-in, sign-out, the tenant choice with a switch to the others, and the folders of a tenant: browse, create, rename, move, delete. Documents are listed but have no page yet. Documents, comments, search, members and roles follow (`specs/documents-management/plan.md`). `docs/harness/layer-structure.md` does not apply to frontend apps.

Stack, as the platform admin app: React and TypeScript, built by Vite; Ant Design; React Router; Vitest and Testing Library; oxlint. Needs Node 22.22 or later. The two apps share no code (`docs/harness/decisions.md`): a fix in `src/api/client.ts`, `src/api/session.ts` or the sign-in page is usually needed in both.

```bash
npm ci          # install
npm run dev     # http://localhost:3001
npm run check   # lint, tests, type check and build (part of scripts/check.sh)
```

| Path | Content |
| --- | --- |
| `src/main.tsx`, `src/App.tsx` | Entry point, theme provider and routes |
| `src/theme.ts`, `src/styles.css` | Ant Design tokens and the few layout styles |
| `src/api/` | The only calls to the gateway (`client.ts`), sign-in (`auth.ts`), the caller's tenants (`tenants.ts`), folders (`folders.ts`) and the kept token (`session.ts`) |
| `src/pages/` | One component per route; `TenantPage.tsx` is the frame of the routes inside a tenant and finds the tenant for them |
| `src/components/` | The frame (`Shell.tsx`: bar, tenant tab, sign out), loading and failure handling (`useLoad.ts`, `LoadError.tsx`), the content of a folder (`FolderContent.tsx`, `ItemTable.tsx`, `useItems.ts` for its pages) and its changes (`FolderMenu.tsx`, `ChangeDialog.tsx` and the dialogs built on it, `explain.ts` for refusals) |

| Address | Page |
| --- | --- |
| `/login` | Sign-in |
| `/` | The tenant choice |
| `/tenants/:tenantId` | The top-level folders of one tenant |
| `/tenants/:tenantId/folders/:folderId` | One folder: the folders above it that the user may view, and its content |

## Rules

- The app decides no access. `api` checks every request; hiding a button is not a check.
- A list does not say what may be done with a folder, so opening its menu asks (`allowed_actions`).
- A change that failed may have been kept (a lost answer), so the list is read again when its dialog closes.
- The open tenant is the one in the address and is kept nowhere else, so two browser tabs can show two tenants.
- The app reaches the backend only through the REST `gateway`, by way of the Vite proxy (`/v1` to `127.0.0.1:8080`), so no CORS. The one other address it will call is S3, with presigned URLs; the files bucket allows this origin.
- The token is kept in `sessionStorage`. A `401` on a request that carried it drops it and shows the sign-in page.
- To sign in locally, run `api` (`make fga-setup`, `make fga-load`, `make run`) and the gateway. `alice` / `demo-password` is in two tenants.
