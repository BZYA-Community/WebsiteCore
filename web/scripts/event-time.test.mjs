import assert from 'node:assert/strict';

process.env.TZ = 'Asia/Shanghai';
const { daysUntil, eventSpan, fromField, toField, weekNumber, weekSpan } = await import('../src/utils/event-time.ts');
const at = (text) => Date.parse(`${text}+08:00`) / 1000;

// Week numbers follow ISO 8601 across the turn of the year.
for (const [day, week] of [['2026-12-07', 50], ['2026-12-28', 53], ['2027-01-03', 53], ['2027-01-04', 1], ['2024-12-30', 1], ['2023-01-01', 52]]) {
  assert.equal(weekNumber(at(`${day}T00:00:00`)), week, day);
}
assert.equal(weekSpan(at('2026-12-28T00:00:00'), 'en'), 'December 28 – January 3');

// Days are counted by the calendar: an event after midnight is tomorrow even when it is an hour away.
const evening = new Date(at('2026-12-16T23:30:00') * 1000);
assert.equal(daysUntil(at('2026-12-17T00:30:00'), evening), 1);
assert.equal(daysUntil(at('2026-12-16T23:59:00'), evening), 0);

const start = at('2030-05-01T19:00:00');
assert.match(eventSpan(start, start + 7200, 'zh-CN'), /2030年5月1日.*19:00 – 21:00$/);
assert.match(eventSpan(start, start + 86_400, 'zh-CN'), /5月2日.*19:00$/);
assert.ok(!eventSpan(start, 0, 'zh-CN').includes('–'));

// What an editor typed comes back unchanged.
assert.equal(toField(start), '2030-05-01T19:00');
assert.equal(fromField(toField(start)), start);
assert.equal(fromField(''), 0);
assert.equal(toField(0), '');
console.log('Event time checks passed: ISO weeks, calendar days, spans and fields.');
