// What asking several search services at once adds, and what it costs the agent.
// node evals/combine.mjs NAME,NAME,NAME [OUT.json]   needs these services set up; one search each, about $0.02 per question
// The results call them A, B, and C: not every service allows publishing how it performed.
import { execFile } from 'node:child_process';
import { readFile, writeFile } from 'node:fs/promises';
import { promisify } from 'node:util';

const run = promisify(execFile);
const [names, out] = process.argv.slice(2);
if (!names) throw new Error('name the services, separated by commas');
const services = names.split(',');
const letter = (name) => String.fromCharCode(65 + services.indexOf(name));
const bin = process.env.SOSEEK ?? 'soseek';
const pause = Number(process.env.PAUSE_MS ?? 6500); // stays below 10 requests a minute
const questions = JSON.parse(await readFile(new URL('compare-questions.json', import.meta.url)));
const search = async (question, ...args) => {
  const started = performance.now();
  const { stdout } = await run(bin, ['search', question, ...args], { maxBuffer: 1 << 26 }).catch((e) => e);
  return { stdout, seconds: (performance.now() - started) / 1000 };
};
const median = (list) => { const s = [...list].sort((a, b) => a - b), m = s.length >> 1; return s.length % 2 ? s[m] : (s[m - 1] + s[m]) / 2; };

const rows = [];
for (const [i, { id, question }] of questions.entries()) {
  const next = new Promise((done) => setTimeout(done, i < questions.length - 1 ? pause : 0));
  const text = await search(question, '--providers', names); // what an agent reads
  const all = JSON.parse((await search(question, '--providers', names, '--limit', '50', '--full', '--json')).stdout); // the same answers, from the cache
  const one = await search(question, '--provider', services[0]);
  rows.push({
    id, status: all.status, pages: all.results.length,
    by: Object.fromEntries(services.map((s) => [letter(s), all.results.filter((r) => r.found_by.includes(s)).length])),
    shared: all.results.filter((r) => r.found_by.length > 1).length,
    failed: all.attempts.filter((a) => a.error).map((a) => `${letter(a.provider)}: ${a.error.code}`),
    characters: { one: one.stdout.length, all: text.stdout.length }, seconds: { one: one.seconds, all: text.seconds },
  });
  console.error(id, JSON.stringify(rows.at(-1)));
  await next;
}
const sum = (f) => rows.reduce((n, r) => n + f(r), 0);
const letters = services.map(letter);
const summary = {
  services: letters, questions: rows.length, pages: sum((r) => r.pages), only_one_service: sum((r) => r.pages - r.shared) / sum((r) => r.pages),
  median_pages: { all: median(rows.map((r) => r.pages)), ...Object.fromEntries(letters.map((s) => [s, median(rows.map((r) => r.by[s]))])) },
  median_characters: { one: median(rows.map((r) => r.characters.one)), all: median(rows.map((r) => r.characters.all)) },
  median_seconds: { one: median(rows.map((r) => r.seconds.one)), all: median(rows.map((r) => r.seconds.all)) },
};
console.log(JSON.stringify(summary, null, 2));
if (out) await writeFile(out, JSON.stringify({ date: new Date().toISOString().slice(0, 10), summary, rows }, null, 1) + '\n');
