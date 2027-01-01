// What web searches add to an agent's context in a session with several questions: soseek, including
// its skill, and the built-in web tools. Real calls cost money and use the soseek on your PATH.
// node evals/sessions.mjs OUT.json QUESTIONS.json [QUESTIONS_PER_SESSION] [RUNS] [METHODS] [MODEL]
// METHODS: builtin, soseek (search and read), and answer, which needs a research model in soseek.
import { spawn } from 'node:child_process';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';

const [out, file, size = '5', runs = '1', methods = 'builtin,soseek', model = 'sonnet'] = process.argv.slice(2);
if (!file) throw Error('usage: node evals/sessions.mjs OUT.json QUESTIONS.json [QUESTIONS_PER_SESSION] [RUNS] [METHODS] [MODEL]');
const here = name => new URL(name, import.meta.url);
const questions = JSON.parse(fs.readFileSync(here(file)));
const count = Math.ceil(questions.length / Number(size));
const groups = Array.from({ length: count }, (_, g) => questions.filter((_, i) => i % count === g));
const arms = Object.fromEntries(methods.split(',').map(arm => [arm, arm === 'builtin' ? 'WebSearch,WebFetch' : 'Bash,Skill']));
const folder = {};
for (const arm of Object.keys(arms)) {
  folder[arm] = fs.mkdtempSync(path.join(os.tmpdir(), `sessions-${arm}-`));
  if (arm === 'builtin') continue;
  fs.mkdirSync(path.join(folder[arm], '.claude/skills/soseek'), { recursive: true });
  fs.copyFileSync(here('../skills/soseek/SKILL.md'), path.join(folder[arm], '.claude/skills/soseek/SKILL.md'));
}

const context = u => (u.input_tokens ?? 0) + (u.cache_read_input_tokens ?? 0) + (u.cache_creation_input_tokens ?? 0);

function session(arm, group, pass) {
  const args = ['-p', '--model', model, '--tools', arms[arm], '--allowedTools', arm !== 'builtin' ? 'Bash(soseek *),Skill' : arms[arm], '--setting-sources', 'project', '--strict-mcp-config', '--no-session-persistence', '--input-format', 'stream-json', '--output-format', 'stream-json', '--verbose', '--append-system-prompt', `Look each question up on the web${arm === 'answer' ? ' with soseek answer' : ''}. Answer in at most three sentences and name the source URL.`];
  return new Promise(resolve => {
    const child = spawn('claude', args, { cwd: folder[arm], stdio: ['pipe', 'pipe', 'ignore'] });
    const steps = [];
    let text = '', first, last, skill, calls = [], cost = 0, started;
    const ask = () => {
      started = Date.now();
      child.stdin.write(JSON.stringify({ type: 'user', message: { role: 'user', content: groups[group][steps.length].question } }) + '\n');
    };
    child.stdout.on('data', data => {
      const lines = (text += data).split('\n');
      text = lines.pop();
      for (const line of lines) {
        let event;
        try { event = JSON.parse(line); } catch { continue; }
        if (event.type === 'assistant' && !event.parent_tool_use_id) {
          const now = context(event.message.usage);
          if (skill?.before < now) skill = { tokens: now - skill.before };
          first ??= now;
          last = now;
          for (const c of event.message.content) {
            if (c.type !== 'tool_use') continue;
            if (c.name === 'Skill') skill ??= { before: now };
            calls.push(c.input.command ?? `${c.name} ${c.input.query ?? c.input.url ?? ''}`.trim());
          }
        }
        if (event.type === 'result') {
          const q = groups[group][steps.length], answer = event.result ?? '';
          cost = event.total_cost_usd ?? cost;
          steps.push({ id: q.id, facts: q.expect.length, right: q.expect.filter(e => new RegExp(e, 'i').test(answer)).length, context: last - first, seconds: Math.round((Date.now() - started) / 1000), calls, answer });
          calls = [];
          if (steps.length < groups[group].length) ask(); else child.stdin.end();
        }
      }
    });
    child.on('close', () => resolve({ arm, group, pass, context: last - first, skill: skill?.tokens ?? 0, cost_usd: cost, steps }));
    ask();
  });
}

const jobs = Array.from({ length: Number(runs) }, (_, pass) => groups.flatMap((_, g) => Object.keys(arms).map(arm => [arm, g, pass]))).flat();
const sessions = [];
await Promise.all(Array.from({ length: 4 }, async () => {
  while (jobs.length) sessions.push(await session(...jobs.shift()));
}));
const median = list => { const s = [...list].sort((a, b) => a - b), m = s.length >> 1; return s.length % 2 ? s[m] : (s[m - 1] + s[m]) / 2; };
const summary = Object.fromEntries(Object.keys(arms).map(arm => {
  const own = sessions.filter(s => s.arm === arm), steps = own.flatMap(s => s.steps);
  return [arm, {
    sessions: own.length, questions: steps.length, correct: steps.filter(s => s.right === s.facts).length,
    median_context: median(own.map(s => s.context)), largest_context: Math.max(...own.map(s => s.context)),
    median_skill: median(own.map(s => s.skill)), median_seconds: median(steps.map(s => s.seconds)),
    calls: steps.reduce((n, s) => n + s.calls.length, 0), agent_model_cost_usd: +own.reduce((n, s) => n + s.cost_usd, 0).toFixed(3),
  }];
}));
fs.writeFileSync(out, JSON.stringify({ date: new Date().toISOString().slice(0, 10), model, questions_per_session: Number(size), summary, sessions }, null, 1) + '\n');
console.log(JSON.stringify(summary, null, 2));
