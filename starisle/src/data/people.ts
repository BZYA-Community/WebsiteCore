import { computed, shallowReactive } from 'vue';
import snapshot from './threads.json';
import { type Person, catalog, primaryBadge } from './catalog';
import {
  type Role,
  state,
  profileName,
  profileAvatar,
  registered,
} from '../store';
import { t } from '../locales';
export function localPerson(role: Role | null): Person {
  if (role)
    return {
      id: role === 'admin' ? 1 : role === 'student' ? 2 : -1,
      name: profileName(role),
      badge:
        role === 'admin'
          ? 'admin'
          : role === 'student'
            ? directory.value.get(2)?.badge || ''
            : '',
      avatar: profileAvatar(role),
    };
  return { id: 0, name: t('common.guest'), badge: '', avatar: '' };
}
export const viewer = computed(() => localPerson(state.role));
export const localRoles = computed<Role[]>(() =>
  state.role
    ? registered.value
      ? ['student', 'admin', 'member']
      : ['student', 'admin']
    : [],
);
const authors = shallowReactive(new Map<number, Person>());
export function rememberPerson(person: Person) {
  if (person.id > 0) authors.set(person.id, person);
}
export const directory = computed(() => {
  const people = new Map<number, Person>();
  const db = catalog.value;
  for (const p of [
    ...Object.values(snapshot as Record<string, { person: Person }[]>)
      .flat()
      .map((c) => c.person),
    ...authors.values(),
    ...db.projects.flatMap((x) => [x.creator, ...x.members]),
    ...db.columns.map((c) => c.author),
    ...db.courses.map((c) => c.teacher),
    ...db.posts.map((m) => m.author),
  ])
    people.set(p.id, {
      ...p,
      badge: primaryBadge(people.get(p.id)?.badge, p.badge),
    });
  return people;
});

export function profilePerson(source: Person) {
  const r = localRoles.value.find((role) => localPerson(role).id === source.id);
  const badge = primaryBadge(
    source.badge,
    directory.value.get(source.id)?.badge,
    r === 'admin' && 'admin',
  );
  if (!r) return badge === source.badge ? source : { ...source, badge };
  const profile = state[r].profile;
  if (!profile.display && !profile.photo && source.badge === badge)
    return source;
  return {
    ...source,
    badge,
    name: profile.display || source.name,
    avatar: profile.photo ? profileAvatar(r) : source.avatar,
  };
}
export function localByline<T extends { person: Person }>(source: T) {
  const person = profilePerson(source.person);
  return person === source.person
    ? source
    : {
        ...source,
        person,
        author: [person.name, person.name] as const,
        face: person.avatar,
      };
}
