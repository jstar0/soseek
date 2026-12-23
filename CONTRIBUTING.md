# Contributing

Bug reports and small fixes are welcome. For a larger change, open an issue first
so we can agree on the approach.

## Set up

You need Go 1.27.1 or newer. The admin console also needs Node.js 24 and pnpm.

```sh
go test ./...
go vet ./...
./scripts/build-web.sh   # only when you change web/
```

Tests use local fixtures and need no keys. Say in the pull request which real
services you tried, if any.

## Add a search service

A service with a JSON API needs one file in
[`internal/local/presets`](internal/local/presets) and no Go code. Start from
`brave.json`, try it with `soseek local add --from FILE`, and link the service's
API and pricing pages in the pull request. The format is in
[services and models](docs/PROVIDERS.md).

## Expectations

- Never retry a request that may have been billed.
- Keep unknown costs, partial results, and missing evidence visible.
- Keep keys out of arguments, logs, errors, and results.
- Add a test that fails without your change.
