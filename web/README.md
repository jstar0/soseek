# soseek console

The web console of soseek: tasks, spending, services, people, and history. React,
TypeScript, Vite, Tailwind, and shadcn/ui. The build is embedded in the Go programs
and served under `/admin/`. The look and the reasons for it are in
[DESIGN.md](DESIGN.md); how to use the console is in [docs/ADMIN.md](../docs/ADMIN.md).

## Work on it

Start a server with invented people, tasks, and 30 days of spending. It calls no real
service and costs nothing:

```sh
./scripts/build-web.sh
go run ./internal/devserver
```

It prints an address and a token to sign in with. Run both commands again after a
change. `-tasks 0` starts empty, and `-delay 3` makes calls slower.

```sh
cd web
pnpm install --frozen-lockfile
pnpm typecheck
pnpm test
```

`pnpm dev` renders the sign-in page only: everything behind it needs the same-origin
API of the Go server.

## Where things are

| Path | Content |
| --- | --- |
| `src/app.tsx` | sign-in, navigation, page switching |
| `src/components/tasks.tsx`, `task-detail.tsx`, `answer.tsx`, `trace.tsx`, `compose.tsx` | tasks |
| `src/components/spending.tsx`, `services.tsx`, `people.tsx`, `history.tsx` | one file per page |
| `src/components/bits.tsx`, `confirm.tsx` | shared pieces |
| `src/components/ui/` | shadcn/ui (new-york-v4), only imports and colors adapted |
| `src/lib/` | API client, texts, formats, routes, themes |
| `public/theme.js` | sets the theme before the first paint |

## Rules that protect people

- Access tokens are never written to browser storage. `soseek open` uses a link that
  works once within one minute, and the page removes it from the address at once.
- Every change carries `X-Soseek-Admin: 1` and is sent once. A failed change is never
  repeated automatically.
- A new token is shown once. Keys of services are never sent to the browser.
- Results become links only for `http` and `https`. Answers and page text are rendered
  as text, never as HTML.
