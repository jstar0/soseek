// What asking several search services at once adds, and what it costs the agent.
// node evals/combine.mjs NAME,NAME,NAME [OUT.json [QUESTIONS.json ...]]   needs these services set up; two searches each, about $0.04 per question
// The results call them A, B, and C: not every service allows publishing how it performed.
import { execFile } from 'node:child_process';
import { readFile, writeFile } from 'node:fs/promises';
import { promisify } from 'node:util';

const run = promisify(execFile);
const [names, out, ...files] = process.argv.slice(2);
if (!names) throw new Error('name the services, separated by commas');
const services = names.split(',');
const letter = (name) => String.fromCharCode(65 + services.indexOf(name));
const bin = process.env.SOSEEK ?? 'soseek';
const pause = Number(process.env.PAUSE_MS ?? 12500); // two searches per service, below 10 requests a minute
const load = async (name) => JSON.parse(await readFile(new URL(name, import.meta.url)));
const questions = (await Promise.all((files.length ? files : ['compare-questions.json', 'combine-questions.json']).map(load))).flat();
const search = async (question, ...args) => {
  const started = performance.now();
  const { stdout } = await run(bin, ['search', question, ...args], { maxBuffer: 1 << 26 }).catch((e) => e);
  return { stdout, seconds: (performance.now() - started) / 1000 };
};
const median = (list) => { const s = [...list].sort((a, b) => a - b), m = s.length >> 1; return s.length % 2 ? s[m] : (s[m - 1] + s[m]) / 2; };

// The facts the answer needs, as far as they appear in the text that the agent gets.
const facts = (text, expect) => expect.filter((e) => new RegExp(e, 'i').test(text)).length;

const rows = [];
for (const [i, { id, question, expect }] of questions.entries()) {
  const next = new Promise((done) => setTimeout(done, i < questions.length - 1 ? pause : 0));
  const shown = { all: await search(question, '--providers', names) }; // what an agent reads
  const all = JSON.parse((await search(question, '--providers', names, '--limit', '50', '--full', '--json')).stdout); // the same answers, from the cache
  for (const s of services) shown[letter(s)] = await search(question, '--provider', s);
  const each = (f) => Object.fromEntries(Object.entries(shown).map(([name, r]) => [name, f(r)]));
  rows.push({
    id, status: all.status, pages: all.results.length,
    by: Object.fromEntries(services.map((s) => [letter(s), all.results.filter((r) => r.found_by.includes(s)).length])),
    shared: all.results.filter((r) => r.found_by.length > 1).length,
    failed: all.attempts.filter((a) => a.error).map((a) => `${letter(a.provider)}: ${a.error.code}`),
    facts: expect.length, facts_shown: each((r) => facts(r.stdout, expect)),
    characters: each((r) => r.stdout.length), seconds: each((r) => +r.seconds.toFixed(2)),
  });
  console.error(id, JSON.stringify(rows.at(-1)));
  await next;
}
const sum = (f) => rows.reduce((n, r) => n + f(r), 0);
const letters = services.map(letter);
const each = (f) => Object.fromEntries(['all', ...letters].map((s) => [s, f(s)]));
const summary = {
  services: letters, questions: rows.length, pages: sum((r) => r.pages), only_one_service: sum((r) => r.pages - r.shared) / sum((r) => r.pages),
  median_pages: { all: median(rows.map((r) => r.pages)), ...Object.fromEntries(letters.map((s) => [s, median(rows.map((r) => r.by[s]))])) },
  answered: each((s) => rows.filter((r) => r.facts_shown[s] === r.facts).length),
  facts: sum((r) => r.facts), facts_shown: each((s) => sum((r) => r.facts_shown[s])),
  median_characters: each((s) => median(rows.map((r) => r.characters[s]))),
  median_seconds: each((s) => median(rows.map((r) => r.seconds[s]))),
};
console.log(JSON.stringify(summary, null, 2));
if (out) await writeFile(out, JSON.stringify({ date: new Date().toISOString().slice(0, 10), summary, rows }, null, 1) + '\n');
