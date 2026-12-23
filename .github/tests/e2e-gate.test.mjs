// Tests for the script in .github/workflows/e2e-gate.yaml, run against a
// stubbed GitHub API. Run with: node --test .github/tests/
import assert from 'node:assert/strict';
import fs from 'node:fs';
import { test } from 'node:test';

const workflow = fs.readFileSync(new URL('../workflows/e2e-gate.yaml', import.meta.url), 'utf8');
const source = workflow.split(/^ +script: \|\n/m)[1].replace(/^ {12}/gm, '');
const script = new (async () => {}).constructor('github', 'context', 'core', 'setTimeout', source);

const issue = (number, branch, labels = ['e2e-failure']) => ({
  number, html_url: `https://x/issues/${number}`, labels: labels.map(name => ({ name })),
  body: branch ? `<!-- workflow-failure:E2E:refs/heads/${branch} -->` : 'by hand',
});
const pr = (number, { base = 'main', labels = [], sha = `sha${number}`, status = null, state = 'OPEN', newSha } = {}) =>
  ({ number, base, labels, sha, status, state, newSha });

async function run({ issues = [], prs = [], failFor, event, onWrite = () => {} }) {
  const written = {};
  const writes = [];
  const removed = [];
  let error = null;
  const find = number => prs.find(p => p.number === number);
  const listIssues = () => issues;
  const listPrs = () => prs.map(p => ({ number: p.number, head: { sha: p.sha } }));
  const payload = event ? {
    changes: event.changes,
    pull_request: { number: event.number, labels: find(event.number).labels.map(name => ({ name })) },
  } : {};
  await script({
    paginate: async fn => fn(),
    rest: {
      issues: {
        listForRepo: listIssues,
        removeLabel: async ({ issue_number, name }) => {
          removed.push(name);
          find(issue_number).labels = find(issue_number).labels.filter(l => l !== name);
        },
      },
      pulls: { list: listPrs },
      repos: {
        createCommitStatus: async a => {
          written[a.sha] = a;
          writes.push(a.state);
          for (const p of prs.filter(x => x.sha === a.sha)) {
            p.status = { state: a.state.toUpperCase(), description: a.description, targetUrl: a.target_url || null };
          }
          onWrite({ prs, issues, writes });
        },
      },
    },
    graphql: async (_, { number }) => {
      if (number === failFor) throw new Error('502');
      const p = find(number);
      return { repository: { pullRequest: {
        state: p.state, baseRefName: p.base, headRefOid: p.newSha || p.sha,
        labels: { nodes: p.labels.map(name => ({ name })) },
        commits: { nodes: [{ commit: { oid: p.sha, status: p.status && { context: p.status } } }] },
      } } };
    },
  }, { repo: { owner: 'o', repo: 'r' }, payload },
  { info() {}, notice() {}, warning() {}, setFailed(m) { error = m; } },
  fn => fn()); // setTimeout, without the wait
  return { written, writes, removed, error, state: n => written[`sha${n}`]?.state };
}

test('green without an e2e-failure issue', async () => {
  const r = await run({ issues: [issue(1, 'main', ['bug'])], prs: [pr(10)] });
  assert.equal(r.state(10), 'success');
});

test('blocks only pull requests to the failing branch', async () => {
  const r = await run({ issues: [issue(1, 'main')], prs: [pr(10), pr(11, { base: 'release-0.2' })] });
  assert.equal(r.state(10), 'failure');
  assert.equal(r.written.sha10.target_url, 'https://x/issues/1');
  assert.equal(r.state(11), 'success');
});

test('an issue without a marker blocks every branch', async () => {
  const r = await run({ issues: [issue(1, null)], prs: [pr(11, { base: 'release-0.2' })] });
  assert.equal(r.state(11), 'failure');
});

test('the bypass label lets the fix through', async () => {
  const r = await run({ issues: [issue(1, 'main')], prs: [pr(10, { labels: ['e2e-gate-bypass'] })] });
  assert.equal(r.state(10), 'success');
});

test('turns a red pull request green once the issue is closed', async () => {
  const status = { state: 'FAILURE', description: 'x', targetUrl: 'https://x/issues/1' };
  const r = await run({ prs: [pr(10, { status })] });
  assert.equal(r.state(10), 'success');
});

test('writes nothing when the status is already right', async () => {
  const status = { state: 'SUCCESS', description: 'E2E tests are not failing on main', targetUrl: null };
  const r = await run({ prs: [pr(10, { status })] });
  assert.deepEqual(r.written, {});
});

test('a commit shared by two pull requests is blocked if either is', async () => {
  const r = await run({ issues: [issue(1, 'main')], prs: [pr(10, { base: 'release-0.2', sha: 'sha1' }), pr(11, { sha: 'sha1' })] });
  assert.equal(r.state(1), 'failure');
});

test('skips closed and re-pushed pull requests', async () => {
  const r = await run({ prs: [pr(10, { state: 'MERGED' }), pr(11, { newSha: 'other' })] });
  assert.deepEqual(r.written, {});
});

test('an API error on one pull request does not stop the others', async () => {
  const r = await run({ prs: [pr(10), pr(11)], failFor: 10 });
  assert.equal(r.state(11), 'success');
  assert.match(r.error, /#10/);
});

test('a pull request event updates only that pull request', async () => {
  const r = await run({ prs: [pr(10), pr(11)], event: { number: 11 } });
  assert.deepEqual(Object.keys(r.written), ['sha11']);
});

test('removing the bypass label blocks the pull request again', async () => {
  const status = { state: 'SUCCESS', description: 'Bypassed by the e2e-gate-bypass label', targetUrl: null };
  const r = await run({ issues: [issue(1, 'main')], prs: [pr(10, { status })], event: { number: 10 } });
  assert.equal(r.state(10), 'failure');
});

test('corrects its own write when the label is removed meanwhile', async () => {
  const r = await run({
    issues: [issue(1, 'main')], prs: [pr(10, { labels: ['e2e-gate-bypass'] })],
    onWrite: ({ prs, writes }) => { if (writes.length === 1) prs[0].labels = []; },
  });
  assert.deepEqual(r.writes, ['success', 'failure']);
});

test('corrects its own write when the issue is closed meanwhile', async () => {
  const r = await run({
    issues: [issue(1, 'main')], prs: [pr(10)], onWrite: ({ issues }) => { issues.length = 0; },
  });
  assert.deepEqual(r.writes, ['failure', 'success']);
});

test('changing the base removes the bypass label', async () => {
  const r = await run({
    issues: [issue(1, 'release-0.2')], prs: [pr(10, { base: 'release-0.2', labels: ['e2e-gate-bypass'] })],
    event: { number: 10, changes: { base: {} } },
  });
  assert.deepEqual(r.removed, ['e2e-gate-bypass']);
  assert.equal(r.state(10), 'failure');
});

test('other events keep the bypass label', async () => {
  const r = await run({
    issues: [issue(1, 'main')], prs: [pr(10, { labels: ['e2e-gate-bypass'] })], event: { number: 10 },
  });
  assert.deepEqual(r.removed, []);
  assert.equal(r.state(10), 'success');
});
