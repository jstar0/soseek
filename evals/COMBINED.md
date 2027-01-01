# Searching with one provider vs. three

We tested whether searching three providers together put more of the facts needed to answer a question into the text an agent receives.

Combining providers lets you search across their results without choosing one in advance. It returned slightly more of the expected facts on questions with several parts. It didn't consistently outperform the best individual provider for a given question.

[Results](combine-2027-01-01.json) · [Evaluation script](combine.mjs)

## Results

| Providers | Questions with all facts | Facts found | Distinct pages found | Characters returned to the agent | Time |
| --- | ---: | ---: | ---: | ---: | ---: |
| A | 92/108 | 254/286 | 7 | 1,421 | 0.63 s |
| B | 87/108 | 250/286 | 8 | 1,600 | 0.46 s |
| C | 70/108 | 221/286 | 8 | 1,595 | 0.68 s |
| A, B, and C | 93/108 | 260/286 | 20 | 1,634 | 1.13 s |

Question and fact counts are totals across the test. Page counts, character counts, and times are medians per question.

Across all 108 questions, the combined search returned 260 of 286 predefined facts. The individual providers returned 254, 250, and 221. The combined search returned every expected fact on 93 questions, one more than A.

### Questions with several parts

Thirty-three questions each asked for four or more facts. Together they covered 172 facts.

| Providers | Facts found | Questions with all facts |
| --- | ---: | ---: |
| A | 144/172 | 20/33 |
| B | 137/172 | 13/33 |
| C | 120/172 | 7/33 |
| A, B, and C | 148/172 | 20/33 |

The combined search returned four more facts than A, eleven more than B, and 28 more than C. It matched A on the number of questions for which every expected fact appeared in the output.

### Simpler questions

The other 75 questions covered 114 facts.

| Providers | Facts found | Questions with all facts |
| --- | ---: | ---: |
| A | 110/114 | 72/75 |
| B | 113/114 | 74/75 |
| C | 101/114 | 63/75 |
| A, B, and C | 112/114 | 73/75 |

For these questions, the combined search returned one fewer fact than B and two more than A. B also returned every expected fact on one more question than the combined search.

If a single provider already covers the question well, querying several can add cost and waiting time without bringing back any additional facts.

### What if you could pick the best provider for each question?

For each question, we looked at which individual provider returned the most expected facts. The provider could differ from one question to the next.

| Search method | Questions where the method found fewer facts than the best individual provider for that question |
| --- | ---: |
| Always use A | 9/108 |
| Always use B | 13/108 |
| Always use C | 32/108 |
| Combine A, B, and C | 10/108 |

The combined search returned more facts than every individual provider on two questions. On ten questions, at least one individual provider returned more facts than the combined search.

Combined search gives soseek more pages to choose from without requiring you to predict which provider will do best. It can still leave out a useful result that would have appeared in an individual provider's output.

### Questions held back from development

We looked separately at the [20 questions](final-questions.json) that had never been used to improve soseek.

| Providers | Facts found | Questions with all facts |
| --- | ---: | ---: |
| A | 58/65 | 17/20 |
| B | 56/65 | 14/20 |
| C | 48/65 | 10/20 |
| A, B, and C | 58/65 | 15/20 |

The combined search tied A on total facts found. A returned every expected fact on two more questions.

### Pages found and text returned

Of the 2,068 page results counted across all questions, 92% were found by a single provider.

Searching all three gave soseek a median of 20 distinct pages to rank, compared with seven or eight from an individual provider. By default, soseek shows up to five results.

The median length of the text returned to the agent was 1,634 characters for the combined search and 1,421 to 1,600 characters for individual providers. Finding more pages did not always put more of the expected facts into those five results.

## How we tested

We ran soseek 0.6.0 on January 1, 2027, in two batches. We refer to the providers as A, B, and C because some providers restrict the publication of performance comparisons.

The 108 questions came from five sets.

| Question set | Questions |
| --- | ---: |
| [Software releases and settings](compare-questions.json) | 13 |
| [Everyday knowledge and technical problems](combine-questions.json) | 36 |
| [Additional questions for the agent comparison](agent-questions.json) | 19 |
| [Further questions used to identify problems](unseen-questions.json) | 20 |
| [Questions held back from development](final-questions.json) | 20 |

For each question, we searched all three providers together once, then ran a separate search with each provider. We requested up to eight results per provider and kept the default display limit of five. All three providers responded on every question.

We checked the text soseek returned to the agent against a list of facts prepared before the test. A question counted as complete when the text contained every fact on its list.

We counted pages using the provider labels in the combined results. A page found by several providers counted toward each provider's page count and once toward the combined count. We measured facts present, output length, and elapsed time separately for each configuration.

## Limits

- **What we measured.** We checked whether the expected facts appeared in the search output. We didn't evaluate whether the agent understood them or gave a correct final answer.
- **Ranking.** We used the original 49 questions to choose the ranking weights. The last 20 questions were kept out of all development work.
- **Passage selection.** Improvements to passage selection benefited individual searches as well as combined searches. The gap between them narrowed as a result. Some questions in the earlier sets helped identify problems with passage selection.
- **Timing.** We ran each configuration once per question, in two batches. Provider response times vary, and earlier searches may have populated provider caches.
- **Cost.** A combined search incurs charges from all participating providers. The extra cost may bring little benefit for questions that one provider already covers well.

## Repeat the test

Run the [evaluation script](combine.mjs) from the repository root.

```sh
node evals/combine.mjs NAME,NAME,NAME results.json compare-questions.json combine-questions.json agent-questions.json unseen-questions.json final-questions.json
```

Replace the three names with provider names from `soseek local`. The script makes real searches, writes the results to `results.json`, and labels the providers A, B, and C.

Allow about 25 minutes for the full run. The searches cost about $0.04 per question.
