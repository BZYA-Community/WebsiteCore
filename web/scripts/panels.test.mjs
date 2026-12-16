import assert from 'node:assert/strict';
import { buildPanel, newPanelDraft, panelOf, panelWords, parsePanel } from '../src/utils/panel.ts';
import { toSystemNotification } from '../src/utils/systemNotification.ts';

// A stored panel is data from the server: whatever cannot be drawn is no panel.
assert.deepEqual(parsePanel('{"kind":"poll","options":["a","b"]}'), { kind: 'poll', options: ['a', 'b'] });
for (const broken of ['', 'null', '[]', '{"kind":"quiz"}', '{"kind":"poll"}', '{"kind":"poll","options":["a"]}', '{"kind":"team","roles":[]}']) {
  assert.equal(parsePanel(broken), undefined, broken);
}
const post = (contents) => ({ contents });
assert.equal(panelOf(post([{ type: 2, content: '{"kind":"question"}' }])), undefined, 'text that looks like a panel is text');
assert.equal(panelOf(post([{ type: '10', content: '{"kind":"question"}' }]))?.kind, 'question');
assert.equal(panelOf(post(null)), undefined);
assert.deepEqual(panelWords({ kind: 'team', roles: [{ name: 'Design', seats: 2 }] }), ['Design × 2'], 'reviewers see every word');

const poll = newPanelDraft('poll');
assert.equal(buildPanel(poll), 'panel.error.options');
poll.options[0].text = ' a '; poll.options[1].text = 'a';
assert.equal(buildPanel(poll), 'panel.error.repeated');
poll.options[1].text = 'b'; poll.multiple = true; poll.days = 0;
assert.deepEqual(buildPanel(poll), { kind: 'poll', options: ['a', 'b'], multiple: true });
poll.days = 1;
const left = buildPanel(poll).closes_on - Date.now() / 1000;
assert.ok(left > 86_000 && left <= 86_400);

const team = newPanelDraft('team');
assert.equal(buildPanel(team), 'panel.error.roles');
team.roles[0].text = 'Design'; team.roles[0].seats = null; team.days = 0;
assert.deepEqual(buildPanel(team), { kind: 'team', roles: [{ name: 'Design', seats: 1 }] });
const update = newPanelDraft('update', { id: 7, title: 'Garden' });
assert.deepEqual(buildPanel(update), { kind: 'update', project_id: 7 });
update.version = ' v1 ';
assert.deepEqual(buildPanel(update), { kind: 'update', project_id: 7, version: 'v1' });

// A notice only links to the pages notices are known to lead to.
const notice = (extra) => toSystemNotification({ id: 1, type: 99, sender_id: 0, content: '', timestamp: 0, seen: true, ...extra });
assert.equal(notice({ link: '/project?id=3' }).linkPath, '#/project?id=3');
for (const link of ['https://example.com', 'javascript:alert(1)', '/project?id=3&next=//x', '/setting', '//example.com/project?id=3']) {
  assert.equal(notice({ link }).linkPath, undefined, link);
}
assert.equal(notice({ post_id: 4, comment_id: 9 }).postPath, '#/post?id=4&comment_id=9');
console.log('Panel checks passed: parsing, composing and notice links.');
