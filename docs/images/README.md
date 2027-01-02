# Illustrations and source notes

Run `node docs/images/draw.mjs` from a checkout with Node 24+, FFmpeg, librsvg (`rsvg-convert`), `cwebp`, Source Han Serif SC and Helvetica Neue. Font substitutions may change the line lengths. Check both themes at desktop and phone widths before committing. Add `--figures` to skip the banners, or `--share` for the 1280 × 640 repository preview in `output/launch/share.png`.

| Image | Source |
| --- | --- |
| `mark` | [Console favicon](../../web/public/favicon.svg) |
| `sources` | The wordmark sits beside a page of type drawn from the [SQLite excerpt](agents/sqlite-read.txt). |
| `search` | The December 26, 2026 search in the [film](https://soseek.jstar0.com/en/#film). Three services returned eight results each. B and C both returned “How often should you change your password? What NIST says” at position seven. The illustration shortens the titles to topic labels. Candidate counts precede the output limit. |
| `passage` | Two clauses from [SQLite WAL, §2.2](https://sqlite.org/wal.html#concurrency). The [December illustration](https://soseek.jstar0.com/en/#read) measured 2,277 characters returned from roughly 32,000. The current CLI example uses a different query. |
| `context` | Bar lengths use the [five-question medians](../../evals/sessions-2027-01-01.json) for Claude Code, including skill loading. [Test design and limitations](../../evals/COMPARISON.md). |
| `overview` | Frame composed for the demo about password expiry. It quotes NIST and FTC public-domain material and UK NCSC guidance on regular password expiry under the [Open Government Licence v3.0](https://www.nationalarchives.gov.uk/doc/open-government-licence/version/3/). |
| `console` | Answer and sources in the demo console. |

See [agent records](agents/README.md) and [console screenshots](ui/README.md) for capture instructions and sample data.
