// Whether `soseek read URL --about "..."` shows the facts that a page has. Reads 56 real pages, about $0.06.
// node evals/pages.mjs [OUT.json]
import { execFile } from 'node:child_process';
import { readFile, writeFile } from 'node:fs/promises';
import { promisify } from 'node:util';

const run = promisify(execFile);
const out = process.argv[2];
const pages = JSON.parse(await readFile(new URL('page-questions.json', import.meta.url)));
const soseek = async (...args) => (await run(process.env.SOSEEK ?? 'soseek', args, { maxBuffer: 1 << 28 }).catch(e => e)).stdout;
const facts = (text, expect) => expect.filter(e => new RegExp(e, 'i').test(text)).length;
const rows = [];
for (const { id, url, about, expect } of pages) {
  const shown = await soseek('read', url, '--about', about);
  const page = JSON.parse(await soseek('read', url, '--full', '--json')).results?.[0]?.content ?? ''; // the same page, from the cache
  rows.push({ id, facts: expect.length, on_page: facts(page, expect), shown: facts(shown, expect), page_characters: page.length, characters: shown.length });
  console.error(id, JSON.stringify(rows.at(-1)));
}
const sum = f => rows.reduce((n, r) => n + f(r), 0);
const summary = { pages: rows.length, facts: sum(r => r.facts), on_page: sum(r => r.on_page), shown: sum(r => r.shown), characters_per_page: Math.round(sum(r => r.characters) / rows.length) };
console.log(JSON.stringify(summary, null, 2));
if (out) await writeFile(out, JSON.stringify({ date: new Date().toISOString().slice(0, 10), summary, rows }, null, 1) + '\n');
