# Contributing

Bug reports and small fixes are welcome. For a larger change, open an issue first
so we can agree on the approach. Contributions are published under the project's
license, the [GNU AGPL, version 3](LICENSE).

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

## Documentation

`README.md` comes first. When a command, number, limit, or link in it changes, change it
in `README.zh-CN.md` and [`docs/i18n`](docs/i18n) too. The translations in `docs/i18n`
have not been read by native speakers yet, so corrections are welcome.

## Platforms

macOS comes first. Windows is tried and tuned by contributors who use it. These rules
keep soseek the same everywhere; how you work is up to you.

- **Shared:** commands, options, output, defaults, limits, file formats, and the web
  console. Each lives once in shared code and behaves the same on every system.
- **May differ:** how local mode starts and stops its service
  (`internal/local/process_*.go`), how files are kept private (`internal/private`), how
  the browser opens (`cmd/soseek/open.go`), and the install scripts. Ask in an issue
  before anything else differs.
- **Doing less is fine, doing something else is not.** If something cannot work on a
  system, say so in [the usage guide](docs/USAGE.md). A new option, default, or feature
  lands in shared code for every system.
- CI runs all tests on Windows, macOS, and Linux. A test that cannot run on one of them
  calls `t.Skip` with the reason.
- Say in the pull request which system you ran it on. What nobody has tried on a real
  computer is "untested", also in the release notes.

## Expectations

- Never retry a request that may have been billed.
- Keep unknown costs, partial results, and missing evidence visible.
- Keep keys out of arguments, logs, errors, and results.
- Add a test that fails without your change.
