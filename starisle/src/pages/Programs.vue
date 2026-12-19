<script setup lang="ts">
import ProgramStory from '../service/ProgramStory.vue';
import { sameOriginMedia } from '../service/env';
import { named } from '../service/operations';
import ListFrame from '../components/ListFrame.vue';
import { can, signed, me } from '../service/client';
import { connected } from '../service/env';
import { usePrograms } from '../service/programs';
import Dialog from '../components/Dialog.vue';
import { computed, ref, watch, reactive } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import {
  programs,
  status,
  calendarDate,
  dateOnly,
  programTime,
  localZone,
  type Program,
  involved,
  attended,
  useProgramClock,
} from '../data/programs';
import { state, account, notify, toggle, includes, localize } from '../store';
import { t } from '../locales';
import RichText from '../components/RichText.vue';
import ProgramAward from '../components/ProgramAward.vue';
import EventDate from '../components/EventDate.vue';
import Search from '../components/Search.vue';
const route = useRoute(),
  router = useRouter();
const remote = connected
  ? reactive(usePrograms(route.params.id ? Number(route.params.id) : 0))
  : null;
if (remote?.allowed && route.query.new) void router.replace('/programs/new');
const items = computed(() => remote?.items ?? programs);
const reward = (p: Program) => p.remote?.points ?? state.eventPoints[p.id];
const detail = computed(() =>
  items.value.find((p) => p.id === route.params.id),
);
const now = useProgramClock();
const reason = computed(() => {
  const p = detail.value?.remote;
  if (!p || p.joined) return '';
  const stamp = Math.floor(now.value / 1000);
  if (p.opens_on > stamp) return t('program.registrationNotOpen');
  if (p.closes_on && p.closes_on <= stamp)
    return t('program.registrationClosed');
  if (p.capacity > 0 && p.participants >= p.capacity) return t('program.full');
  return '';
});
const participation = (p: Program) =>
  attended(p) ? t('common.attended') : t('program.scheduled');
const baseGroups = computed(() => [
  { id: 'all', label: t('program.allTypes') },
  { id: 'talk', label: t('program.talks') },
  { id: 'meetup', label: t('program.studyGroups') },
  { id: 'camp', label: t('program.camps') },
  { id: 'hackathon', label: t('program.hackathons') },
]);
const groups = computed(() =>
  remote
    ? [
        baseGroups.value[0],
        ...Array.from(new Set(remote.items.map((p) => p.remote!.category))).map(
          (name) => ({
            id: 'category-' + name,
            label: localize(named('program', name)),
          }),
        ),
      ]
    : baseGroups.value,
);
const typeOf = (p: Program) =>
  p.kind === 'robot' ? 'camp' : p.kind === 'report' ? 'hackathon' : p.kind;
const symbols: Record<string, string> = {
  talk: 'chalkboard-teacher',
  meetup: 'book-open-text',
  camp: 'robot',
  hackathon: 'code-block',
};
const months = computed(() =>
  [
    ...new Set(
      items.value.flatMap((p) => [
        calendarDate(p.starts).slice(0, 7),
        calendarDate(p.ends).slice(0, 7),
      ]),
    ),
  ]
    .sort()
    .reverse(),
);
const read = (key: string) =>
  typeof route.query[key] === 'string' ? (route.query[key] as string) : '';
const q = ref(read('q')),
  onlyMine = ref(read('mine') === '1'),
  category = ref(read('type') || 'all'),
  period = ref(read('time') || 'any');
const start = ref(read('from')),
  end = ref(read('until'));
const invalid = computed(
  () =>
    period.value === 'custom' &&
    start.value &&
    end.value &&
    start.value > end.value,
);
const query = computed(() => ({
  mine: onlyMine.value ? '1' : undefined,
  q: q.value || undefined,
  type: category.value === 'all' ? undefined : category.value,
  time: period.value === 'any' ? undefined : period.value,
  from: period.value === 'custom' && start.value ? start.value : undefined,
  until: period.value === 'custom' && end.value ? end.value : undefined,
}));
watch(query, (next) => {
  if (route.path === '/programs') router.replace({ query: next });
});
// Honor links and browser navigation even if the list stays mounted.
watch(
  () => route.query,
  () => {
    if (route.path !== '/programs') return;
    q.value = read('q');
    onlyMine.value = read('mine') === '1';
    category.value = read('type') || 'all';
    period.value = read('time') || 'any';
    start.value = read('from');
    end.value = read('until');
  },
);
const filtered = computed(() => {
  if (invalid.value) return [];
  const point = calendarDate(new Date(now.value).toISOString());
  const month =
    period.value === 'this-month' ? point.slice(0, 7) : period.value;
  const match = (p: Program) => {
    if (onlyMine.value && !involved(p)) return false;
    const from = calendarDate(p.starts),
      until = calendarDate(p.ends);
    if (
      category.value !== 'all' &&
      (p.remote ? 'category-' + p.remote.category : typeOf(p)) !==
        category.value
    )
      return false;
    if (
      !includes(
        [
          localize(p.title),
          localize(p.location),
          localize(p.summary),
          localize(p.format),
          p.remote?.organizer || '',
          p.remote?.audience || '',
          from,
        ].join(' '),
        q.value,
      )
    )
      return false;
    if (period.value === 'custom')
      return (
        (!start.value || until >= start.value) &&
        (!end.value || from <= end.value)
      );
    if (period.value === 'ahead') return status(p, now.value) !== 'past';
    if (period.value === 'before') return status(p, now.value) === 'past';
    if (period.value === 'any') return true;
    return from.slice(0, 7) <= month && until.slice(0, 7) >= month;
  };
  return items.value.filter(match).sort((a, b) => {
    const earlier = status(a, now.value) === 'past';
    const later = status(b, now.value) === 'past';
    if (earlier !== later) return earlier ? 1 : -1;
    return earlier
      ? b.starts.localeCompare(a.starts)
      : a.starts.localeCompare(b.starts);
  });
});
function reset() {
  q.value = '';
  onlyMine.value = false;
  category.value = 'all';
  period.value = 'any';
  start.value = '';
  end.value = '';
}
function join(id: string) {
  toggle(account.value.joined, id);
  notify(
    account.value.joined.includes(id)
      ? t('program.savedToYourLocalSchedule')
      : t('program.removedFromSchedule'),
  );
}
</script>
<template>
  <section class="content programs">
    <div v-if="remote?.error" role="alert" class="empty">
      {{ remote.error }}<button class="text-link" @click="remote.load">{{ t('common.retry') }}</button>
    </div>
    <div v-else-if="remote?.loading && route.params.id" class="core-skeleton" aria-busy="true">
      <i /><i />
    </div>
    <div v-else-if="route.params.id && !detail" class="empty">
      {{ t('program.programNotFound')
      }}<router-link class="text-link" to="/programs">{{ t('program.allPrograms') }}</router-link>
    </div>
    <template v-else-if="detail">
      <router-link :to="{ path: '/programs', query: route.query }" class="text-link"
        ><Icon name="arrow-left" />{{ t('program.allPrograms') }}</router-link
      >
      <div class="work-layout">
        <article>
          <div class="row">
            <span class="muted">{{ localize(detail.format) }}</span>
            <span v-if="involved(detail)" class="joined-mark" :class="{ confirmed: attended(detail) }"
              ><Icon :name="attended(detail) ? 'check-circle-fill' : 'calendar-check'" />{{
                participation(detail)
              }}</span
            >
          </div>
          <h1>{{ localize(detail.title) }}</h1>
          <p class="program-time row"><Icon name="calendar-dots" />{{ programTime(detail) }}</p>
          <p class="program-time row" v-if="!detail.record && !dateOnly(detail) && localZone && localZone !== 'Asia/Shanghai'">
            <Icon name="globe" /><span
              >{{ t('program.yourTime') }} · {{ programTime(detail, true) }}</span
            >
          </p>
          <p class="program-time row">
            <Icon :name="detail.record ? 'user' : 'map-pin'" /><PersonLink :id="detail.person?.id || 0">{{
              localize(detail.location)
            }}</PersonLink>
          </p>
          <ProgramStory v-if="remote&&detail.remote" :program="detail.remote"/><template v-else>
            <p class="prose">{{ localize(detail.summary) }}</p>
            <h2>
              {{
                status(detail, now) === 'past'
                  ? t('program.highlights')
                  : t('program.programSchedule')
              }}
            </h2>
            <RichText :body="localize(detail.body)"
          /></template>
          <div class="actions">
            <template v-if="remote && detail.remote"
              ><router-link
                v-if="!signed && detail.remote.ends_on > remote.today()"
                :to="{ path: '/login', query: { next: route.fullPath } }"
                class="btn primary"
                >{{ t('program.signIn') }}</router-link
              >
              <span v-else-if="detail.remote.attended" class="core-kind approved">{{
                t('common.attended')
              }}</span>
              <button
                v-else-if="can('community.interact') && detail.remote.ends_on > remote.today()"
                class="btn primary join-program"
                :disabled="remote.busy||!!reason"
                @click="remote.apply(detail.remote.joined ? 'leave' : 'join')"
              >
                {{reason || (detail.remote.joined ? t('program.leave') : t('program.join'))}}
              </button>
              <button v-if="remote.allowed" class="btn border edit-program" @click="router.push('/programs/'+detail.id+'/edit')">
                {{ t('program.edit') }}
              </button>
              <button v-if="remote.allowed" class="btn border roster" @click="remote.participants()">
                {{ t('program.roster') }}
              </button>
            </template>
            <template v-else
              ><button
                class="btn primary"
                v-if="status(detail, now) !== 'past'"
                :aria-pressed="account.joined.includes(detail.id)"
                @click="join(detail.id)"
              >
                <Icon :name="account.joined.includes(detail.id) ? 'check' : 'calendar-dots'" />
                {{
                  account.joined.includes(detail.id)
                    ? t('program.onMySchedule')
                    : t('program.addToSchedule')
                }}
              </button>
              <router-link class="btn border" :to="detail.path"
                >{{ localize(detail.more) }}<Icon name="arrow-right" /></router-link
            ></template>
          </div>
        </article>
        <aside>
          <EventDate :entry="detail" />
          <p class="preview-note">
            {{
              detail.record
                ? t('program.communityRecapDatedByPublication')
                : t('program.starisleCalendar')
            }}
          </p>
          <p v-if="detail.remote && reward(detail)" class="session-points row">
            <Icon name="coins" />{{
              t('program.confirmedAttendancePoints', { points: reward(detail) })
            }}
          </p>
          <ProgramAward v-if="!remote" :key="detail.id" :program="detail" :now="now" />
        </aside>
      </div>
    </template>
    <template v-else>
      <header class="page-head">
        <h1>{{ t('common.programs') }}</h1>
        <div class="actions">
          <Search v-model="q" :hint="t('program.findAProgramOrLocation')" />
          <button class="btn primary create-program" v-if="remote?.allowed" @click="router.push('/programs/new')">
            <Icon name="plus" />{{ t('program.newProgram') }}
          </button>
        </div>
      </header>
      <div class="program-filters">
        <div class="pills">
          <button
            class="pill"
            v-for="g in groups"
            :key="g.id"
            :class="{ active: g.id === category }"
            :aria-pressed="category === g.id"
            @click="category = g.id"
          >
            {{ g.label }}
          </button>
        </div>
        <label class="program-period"
          ><Icon name="calendar-blank" />
          <select v-model="period" :aria-label="t('program.filterByTime')">
            <option value="any">{{ t('program.allDates') }}</option>
            <option value="ahead">{{ t('program.currentAndFuture') }}</option>
            <option value="before">{{ t('program.past') }}</option>
            <option value="this-month">{{ t('program.thisMonth') }}</option>
            <option v-for="m of months" :key="m" :value="m">{{ m }}</option>
            <option value="custom">{{ t('program.dateRange') }}</option></select
          ><Icon name="caret-down" />
        </label>
      </div>
      <div v-if="period === 'custom'" class="date-range">
        <label
          >{{ t('program.from') }}<input type="date" v-model="start" :max="end || undefined"
        /></label>
        <label
          >{{ t('program.until') }}<input type="date" v-model="end" :min="start || undefined"
        /></label>
        <span v-if="invalid" role="alert">{{
          t('program.endDateMustFollowStartDate')
        }}</span>
      </div>
      <div class="spread counts">
        <div class="row">
          <button class="participation-filter" :aria-pressed="onlyMine" @click="onlyMine = !onlyMine">
            <Icon :name="onlyMine ? 'check-circle-fill' : 'circle'" />{{
              t('program.myPrograms')
            }}</button
          ><span>{{ t('program.countPrograms', { count: filtered.length }) }} · UTC+8</span>
        </div>
        <button
          v-if="category !== 'all' || q || onlyMine || period !== 'any'"
          class="text-link"
          @click="reset"
        >
          {{ t('common.clearFilters') }}
        </button>
      </div>
      <ListFrame :loading="remote?.loading" kind="programs" :count="filtered.length">
        <section class="program-set">
          <div class="program-grid">
            <article v-for="p of filtered" :key="p.id" class="program">
              <span class="program-symbol"><img v-if="sameOriginMedia(p.remote?.cover)" alt="" :src="sameOriginMedia(p.remote?.cover)" loading="lazy"/><Icon v-else :name="symbols[typeOf(p)] || 'calendar-dots'" /></span>
              <div class="session-name">
                <h3>
                  <router-link class="program-primary" :to="{ path: '/programs/' + p.id, query }">{{
                    localize(p.title)
                  }}</router-link
                  ><span v-if="involved(p)" class="joined-mark" :class="{ confirmed: attended(p) }"
                    ><Icon :name="attended(p) ? 'check-circle-fill' : 'calendar-check'" />{{
                      participation(p)
                    }}</span
                  >
                </h3>
                <time :datetime="p.starts">{{ programTime(p).replace(' (UTC+8)', '') }}</time>
              </div>
              <div class="session-meta">
                <span
                  ><Icon :name="p.record ? 'user' : 'map-pin'" /><PersonLink :id="p.person?.id || 0">{{
                    localize(p.location)
                  }}</PersonLink></span
                >
              </div>
              <span class="session-points" v-if="reward(p)"><Icon name="coins" />+{{ reward(p) }}</span>
              <Icon name="arrow-up-right" />
            </article>
          </div>
          <div v-if="!filtered.length" class="empty">
            <Icon name="calendar-blank" />
            <h2>{{ t('program.noMatchingPrograms') }}</h2>
            <button class="btn soft" @click="reset">{{ t('program.showAllPrograms') }}</button>
          </div>
        </section>
      </ListFrame>
    </template>
    <template v-if="remote"
      ><Dialog
        v-if="remote.rosterOpen"
        :title="t('program.attendance')"
        @close="remote.rosterOpen = false"
      >
        <p v-if="!remote.roster.length">{{ t('program.noParticipants') }}</p>
        <div class="submission-row" v-for="p in remote.roster" :key="p.user_id">
          <PersonLink :id="p.user_id">{{ p.nickname }}</PersonLink>
          <span v-if="p.attended_on" class="core-kind approved">{{ t('program.confirmed') }}</span>
          <button
            v-else
            class="btn primary confirm-attendance"
            :disabled="
              remote.busy ||
              !remote.current ||
              remote.current.starts_on > remote.today() ||
              p.user_id === me.id
            "
            @click="remote.apply('confirm', p.user_id)"
          >
            {{ t('program.confirm') }}
          </button>
        </div>
      </Dialog>
</template
    >
  </section>
</template>
<style>
.programs .counts,
.programs .counts .row {
  flex-wrap: wrap;
  gap: 8px 18px;
}
.participation-filter,
.joined-mark {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-weight: 550;
  white-space: nowrap;
}
.participation-filter {
  color: var(--ink);
  padding: 6px 0;
  font-size: 14px;
}
.participation-filter .icon {
  font-size: 17px;
}
.participation-filter[aria-pressed='true'],
.participation-filter:hover {
  color: var(--link);
}
.session-name .joined-mark {
  margin-inline-start: 10px;
}
.joined-mark {
  vertical-align: middle;
  line-height: 1.5;
  font-size: 12px;
  border-radius: 6px;
  background: #eaf1fa;
  padding: 3px 8px;
  color: #325a86;
}
.joined-mark.confirmed {
  color: #196453;
  background: #e2f3ec;
}
.joined-mark .icon {
  font-size: 14px;
}
.program-filters,
.program-period,
.date-range,
.date-range label,
.session-meta span,
.session-points {
  display: flex;
  align-items: center;
  gap: 7px;
}
.programs .page-head {display:flex;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:16px}
.programs .page-head .actions{display:flex;align-items:center;justify-content:flex-end;gap:12px;flex-wrap:nowrap;min-width:0;max-width:100%;width:auto;flex:1}
.programs .page-head .search-field {width:clamp(190px,24vw,288px);min-width:0;max-width:100%;flex:0 1 268px}
.programs .page-head .create-program{white-space:nowrap;flex:none}
.program-symbol img{width:100%;height:100%;object-fit:cover;border-radius:inherit}
@media(max-width:600px){.programs .page-head .actions{flex:1 0 100%;gap:9px}.programs .page-head .search-field{flex:1;min-width:0}.programs .page-head .create-program{padding:0 13px}}
.program-filters {
  justify-content: space-between;
  flex-wrap: wrap;
  margin: 35px 0 16px;
  gap: 18px;
}
.program-period {
  position: relative;
  font-size: 14px;
  max-width: 100%;
}
.program-period select {
  font-size: 14px;
  min-height: 38px;
  border-radius: 24px;
  appearance: none;
  field-sizing: content;
  padding: 6px 34px 6px 38px;
  border-color: #dae0e6;
}
.program-period .icon {
  pointer-events: none;
  position: absolute;
  left: 14px;
  top: 50%;
  transform: translateY(-50%);
  font-size: 14px;
}
.program-period .icon:last-child {
  left: auto;
  right: 14px;
  font-size: 11px;
}
.programs .counts {
  font-size: 13px;
  min-height: 30px;
  margin-bottom: 10px;
  color: var(--muted);
}
.date-range {
  gap: 14px;
  justify-content: flex-end;
  flex-wrap: wrap;
  font-size: 13px;
  margin-bottom: 16px;
}
.date-range input {
  font-size: 14px;
  padding: 8px;
}
.date-range span {
  color: var(--warm);
}
.program-primary:after {
  content: '';
  position: absolute;
  inset: 0;
}
.program {
  position: relative;
  display: grid;
  grid-template-columns: 54px minmax(0, 1fr) minmax(124px, 22%) 66px 22px;
  gap: clamp(12px, 1.8vw, 30px);
  align-items: center;
  padding: 26px 6px;
  border-top: 1px solid var(--edge);
}
.program:last-child {
  border-bottom: 1px solid var(--edge);
}
.program:hover h3,
.program:hover > .icon {
  color: var(--link);
}
.program > .icon {
  color: var(--muted);
  justify-self: end;
  grid-column: -2;
  transition: transform 0.3s var(--ease-out);
}
.program:hover > .icon {
  transform: translate(2px, -2px);
}
.program-symbol {
  display: grid;
  place-items: center;
  width: 54px;
  height: 54px;
  font-size: 22px;
  color: #405b78;
  background: #f1f5f8;
  border-radius: 15px;
}
.session-name h3 {
  font-size: clamp(17px, 1.43vw, 21px);
  font-weight: 620;
  line-height: 1.55;
}
.session-name time,
.session-meta {
  display: block;
  margin-top: 6px;
  font-size: 14px;
  color: var(--muted);
  line-height: 1.6;
}
.session-meta {
  font-size: 13px;
  margin: 0;
  display: grid;
  gap: 4px;
}
.session-meta .icon {
  font-size: 13px;
}
.session-points {
  font-size: 14px;
  color: #7e5324;
  gap: 5px;
}
.program-time {
  color: var(--muted);
  margin: 10px 0;
  line-height: 1.6;
}
.program-time .icon {
  flex: none;
}
.programs .work-layout h1 {
  margin: 16px 0 24px;
}
.programs .prose {
  margin: 26px 0;
}
.programs .work-layout .actions {
  margin-top: 32px;
}
.preview-note {
  font-size: 12px;
  color: var(--muted);
  margin-top: 12px;
}
@media (max-width: 740px) {
  .program-filters {
    margin: 23px 0 10px;
    gap: 12px;
  }
  .program-filters .pill {
    padding-inline: 11px;
  }
  .date-range {
    justify-content: flex-start;
    gap: 12px;
  }
  .date-range label {
    display: grid;
    width: calc(50% - 6px);
  }
  .program {
    grid-template-columns: 1fr auto;
    gap: 10px;
    padding: 22px 0;
  }
  .session-name {
    grid-column: 1/-1;
  }
  .program-symbol,
  .program > .icon {
    display: none;
  }
  .session-meta {
    grid-column: 1;
    display: flex;
    gap: 10px;
    flex-wrap: wrap;
  }
  .session-name time {
    font-size: 13px;
  }
  .session-points {
    font-size: 13px;
  }
}
</style>
