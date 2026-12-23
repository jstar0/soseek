// Compares ways for a coding agent to answer the same question: its built-in web
// tools, soseek search/read, and one delegated soseek answer. Real calls cost
// money. Usage: node evals/compare.mjs OUT.json [model] [runs] [question ID pattern]
import { spawn } from 'node:child_process';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';

const [out, model = 'sonnet', runs = '1', only = ''] = process.argv.slice(2);
if (!out) throw Error('usage: node evals/compare.mjs OUT.json [model] [runs]');
const questions = JSON.parse(fs.readFileSync(new URL('./compare-questions.json', import.meta.url))).filter(q => new RegExp(only).test(q.id));
const finish = 'Answer in at most three sentences and name the source URL.';
const arms = {
  builtin: { tools: 'WebSearch,WebFetch', prompt: 'Research the question on the web with your tools.' },
  'soseek-search': { tools: 'Bash', prompt: 'Research the question only with the soseek command: `soseek search "QUERY"` returns ranked results with excerpts; `soseek read URL --about "what you need"` returns the matching parts of a page.' },
  'soseek-answer': { tools: 'Bash', prompt: 'Delegate the question with one command, `soseek answer "QUESTION" --wait-timeout 9m` (Bash timeout 600000), and report its result.' },
};
const cwd = fs.mkdtempSync(path.join(os.tmpdir(), 'soseek-compare-'));
const context = u => (u.input_tokens ?? 0) + (u.cache_read_input_tokens ?? 0) + (u.cache_creation_input_tokens ?? 0);

function run(arm, q) {
  const { tools, prompt } = arms[arm];
  const args = ['-p', '--model', model, '--tools', tools, '--allowedTools', tools === 'Bash' ? 'Bash(soseek *)' : tools, '--setting-sources', '', '--strict-mcp-config', '--disable-slash-commands', '--no-session-persistence', '--output-format', 'stream-json', '--verbose', '--append-system-prompt', `${prompt} ${finish}`];
  const started = Date.now();
  return new Promise(resolve => {
    const child = spawn('claude', args, { cwd, stdio: ['pipe', 'pipe', 'ignore'] });
    let text = '';
    child.stdout.on('data', d => { text += d; });
    child.stdin.end(q.question);
    child.on('close', () => {
      const events = text.split('\n').filter(Boolean).map(line => { try { return JSON.parse(line); } catch { return {}; } });
      const turns = events.filter(e => e.type === 'assistant' && !e.parent_tool_use_id).map(e => context(e.message.usage));
      const result = events.findLast(e => e.type === 'result') ?? {};
      const answer = result.result ?? '';
      const correct = q.expect.every(pattern => new RegExp(pattern, 'i').test(answer));
      resolve({ arm, id: q.id, correct, context_added: turns.length ? turns.at(-1) - turns[0] : null, tool_calls: events.filter(e => e.type === 'assistant').flatMap(e => e.message.content).filter(c => c.type === 'tool_use').length, agent_cost_usd: result.total_cost_usd ?? null, seconds: Math.round((Date.now() - started) / 1000), answer });
    });
  });
}

const jobs = [];
for (let n = 0; n < Number(runs); n++) for (const q of questions) for (const arm of Object.keys(arms)) jobs.push([arm, q]);
const results = [];
await Promise.all(Array.from({ length: 4 }, async () => {
  while (jobs.length) {
    const r = await run(...jobs.shift());
    results.push(r);
    fs.writeFileSync(out, JSON.stringify(results, null, 2));
  }
}));
const median = v => { const s = v.filter(x => x != null).sort((a, b) => a - b); return s.length ? s[Math.floor(s.length / 2)] : null; };
for (const arm of Object.keys(arms)) {
  const r = results.filter(x => x.arm === arm);
  console.log(JSON.stringify({ arm, correct: `${r.filter(x => x.correct).length}/${r.length}`, median_context_added: median(r.map(x => x.context_added)), max_context_added: Math.max(...r.map(x => x.context_added ?? 0)), median_seconds: median(r.map(x => x.seconds)), agent_cost_usd: +r.reduce((s, x) => s + (x.agent_cost_usd ?? 0), 0).toFixed(3) }));
}
