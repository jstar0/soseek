# Searching with one service vs. three

We ran the same 13 questions with three search services on December 25, 2026, once per
question. We call them A, B, and C because some providers restrict the publication of
performance comparisons.
[Questions](compare-questions.json) · [results](combine-2026-12-25.json) ·
[script](combine.mjs)

| Search configuration | Pages found | Text returned to the agent | Time |
| --- | ---: | ---: | ---: |
| Service A | 6 | 1,477 characters | 0.8 s |
| Services A, B, and C | 17 | 1,413 characters | 6.3 s |

All figures are medians. Of the 220 results counted across all questions, 89% were found
by only one service.

Both configurations showed up to five results, the default. The median lengths were
similar, although the combined search returned more text for 8 of the 13 questions.

## Limits

- This test measures search coverage, output length, and latency. It does not measure
  answer accuracy.
- Page counts per service come from the combined results: a median of 6 pages from A, 8
  from B, and 6 from C. Only A was also run alone, for its output length and time.
- The questions are about software releases and settings.
- Each service was asked for at most eight results.
- One service was much slower than the others, 5.7 s on average. A combined search waits
  for the slowest.
- For one question a service had reached its rate limit. The other two answered without
  it.

## Repeat it

```sh
node evals/combine.mjs NAME,NAME,NAME results.json
```

Use the names from `soseek local`. This makes real, billed searches, about $0.02 per
question. The saved file calls the services A, B, and C.
