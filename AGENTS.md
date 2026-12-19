## Development

When starting the dev server, use background mode:

```
astro dev --background
```

Manage the background server with `astro dev stop`, `astro dev status`, and `astro dev logs`.

Run the Go API separately (`go run . -migrate -seed`, port 20130); the Astro dev
server proxies `/api` to it.

## Checks

```
pnpm check && pnpm build     # frontend: types then build
go vet ./... && go test ./... # backend
```

Both must pass before a change is called done.

## Architecture

### Backend (Go)

```
main.go            flags + ListenAndServe only. No wiring.
internal/app/      app.go (deps) + routes.go (the route table). ONE place to add an endpoint.
internal/api/      respond.go (JSON/OK/Created/Error), problem.go (codes + status mapping),
                   middleware.go (Chain), log.go (RequestID/Recover/AccessLog).
internal/push/     Web Push subscriptions + scheduled sender (admin notifications).
internal/db/       connection, goose migrations, seeders.
internal/<domain>/ model + repo (SQL only) + handler (decode -> call -> respond).
```

Rules:

- A handler never writes SQL and a repo never imports `net/http`.
- Every error returned to a client is an `api.Problem`: a human Indonesian
  message in `error` plus a stable `code`. Add codes to `internal/api/problem.go`.
- Never return a raw driver error. `api.Fail` already maps anything unknown to a
  generic 500, so 5xx bodies never leak internals.
- New endpoint checklist:
  1. `internal/api/problem.go` — add any new code.
  2. `internal/<domain>/repo.go` — sentinel `api.NewProblem(...)` errors.
  3. `internal/<domain>/handler.go` — exported `Method(w, r)`.
  4. `internal/app/routes.go` — add one `route{...}` line (`auth: true` for admin).
  5. `internal/app/api_test.go` — add the failure case to `TestErrorShape`.
  6. `src/lib/types.ts` — add the response type.
- Web Push needs `VAPID_PUBLIC` / `VAPID_PRIVATE` / `VAPID_SUBJECT`; generate with
  `go run ./cmd/vapid`. Without them `/api/push/*` returns 503 and the sender is idle.
- Response shapes: `{"error","code"}` for failures, `{"data": [...]}` for lists,
  the object itself for a single resource, `204` for deletes.

### Frontend (Astro + Svelte 5)

```
src/lib/            api.ts (the only fetch wrapper), types.ts (Go API shapes),
                    format.ts (dates/digits), draft.ts (localStorage drafts).
src/lib/admin/      view models: users, surat, wilayah, session (class + $state).
src/lib/surat/      view models: form, wilayah, riwayat.
src/components/ui/  primitives usable anywhere: Select, Modal.
src/components/surat/  public surat-pengantar feature.
src/components/admin/  admin-only tables and forms.
src/layouts/        Layout, AdminLayout, LoginLayout.
src/pages/          routes; pages stay thin, logic lives in components.
```

Rules:

- All HTTP goes through `api()` / `apiList()` in `src/lib/api.ts`. Never call
  `fetch` in a component. Pass `auth: true` for admin endpoints; it handles the
  401 -> `/admin/login` redirect.
- Types come from `src/lib/types.ts`, never re-declared in a component.
- Reusable primitives go in `src/components/ui/`. Do not import from another
  feature folder to reuse something — move it to `ui/` first.
- `pnpm check` must stay at 0 errors and 0 warnings. `src/scripts/webmcp.js` is
  vendored and excluded in `tsconfig.json`; do not edit it.
- Soft cap ~250 lines per `.svelte`. Split by section or tab, as
  `surat/SuratForm.svelte` does (form shell + `SuratFields` + `RiwayatList`).

### View models

State, rules and API calls live in an exported class in `src/lib/<area>/<name>.svelte.ts`.
The component imports it, instantiates it once, calls actions in markup.

```ts
// src/lib/admin/users.svelte.ts
export class UsersTable {
  users = $state<User[]>([]);
  loading = $state(true);
  error = $state('');
  async load() { /* api<{ data: User[] }>(...) */ }
  async save(e: SubmitEvent) { /* POST or PUT, then load() */ }
}
```

```svelte
<script lang="ts">
  const vm = new UsersTable();
  onMount(() => vm.load());
</script>
{#each vm.users as u (u.id)}...{/each}
```

Rules:

- The `.svelte.ts` extension is required; plain `.ts` has no `$state`.
- A component holds no `$state` of its own except tiny local UI (none today).
- Pass the event through: `<form onsubmit={(e) => vm.save(e)}>`. Never
  `onsubmit={vm.save}` — `this` would be unbound.
- Bind into the object once (`bind:form={vm.form}`, `bind:value={vm.form.name}`);
  a getter cannot be bound two-way.
- One VM per component, named after it (`WilayahTable` -> `new WilayahTable()`).
- Keep the VM free of markup, Svelte components and `document` access except in
  the action that must touch it (`window.scrollTo` in `SuratForm.submit`).

## Documentation

Full documentation: https://docs.astro.build
