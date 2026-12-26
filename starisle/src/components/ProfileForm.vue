<script setup lang="ts">
import { suggestions } from '../service/operations';
import { prefill } from '../service/github';
import RichText from './RichText.vue';
import { connected, githubDraftKey, sameOriginMedia } from '../service/env';
import { me, can, problem as issue } from '../service/client';
import { type Info, saveAbout, aboutForm } from '../service/profile';
import { computed, nextTick, ref, onBeforeUnmount, onMounted } from 'vue';
import { useRoute, onBeforeRouteLeave, onBeforeRouteUpdate } from 'vue-router';
import {
  account,
  state,
  notify,
  name,
  storageError,
  type Profile,
} from '../store';
import { t } from '../locales';
import { profileProblem, handleFor, tags } from '../data/profile';
import { abandon, saveFiles } from '../data/attachments';
import { warnOnUnload } from '../data/unsaved';
import UploadField from './UploadField.vue';
const props = defineProps<{ live?: Info }>();
const emit = defineEmits<{ saved: [value: Info] }>();
const role = state.role!;
const remoteCover = computed(() =>
  sameOriginMedia(props.live?.pending?.cover || props.live?.about.cover),
);
const confirmation = ref('');
function snapshot(live = props.live) {
  if (live) {
    const { bio, ...p } = aboutForm(live);
    return {
      ...p,
      cover: undefined as Profile['cover'],
      photo: undefined as Profile['photo'],
      bio,
      interests: p.interests?.join('，') || '',
      skills: p.skills?.join('，') || '',
    };
  }
  const p = account.value.profile;
  return {
    ...p,
    display: p.display || '',
    handle: handleFor(role),
    bio: account.value.bio,
    interests: p.interests?.join('，') || '',
    skills: p.skills?.join('，') || '',
  };
}
const initial = ref(snapshot());
const form = ref({ ...initial.value });
const preview = ref(false);
const readmeField = ref<HTMLTextAreaElement>();
const route = useRoute();
onMounted(() => {
  if (route.query.edit === 'readme') {
    readmeField.value?.focus({ preventScroll: true });
    readmeField.value?.scrollIntoView({ block: 'center' });
  }
});
const suggestion = ref(props.live ? prefill() : undefined);
const destination = ref('');
if (suggestion.value) {
  const { profile, signup, next } = suggestion.value;
  // The server still requires approval, including for the proposed nickname.
  // A returning user can only fill gaps, never replace their own edits.
  const current = form.value;
  if (
    signup &&
    !props.live?.pending &&
    current.display === current.handle &&
    profile.display
  )
    current.display = profile.display;
  if (!current.bio && profile.bio) current.bio = profile.bio;
  if (!current.github && profile.github) current.github = profile.github;
  if (!current.website && profile.website) current.website = profile.website;
  if (
    /^\/(?:home|settings|courses|learn|messages|projects|profile|columns|programs|write)(?:[/?]|$)/.test(
      next,
    )
  )
    destination.value = next;
}
function dismissSuggestion() {
  if (!suggestion.value) return;
  suggestion.value = undefined;
  sessionStorage.removeItem(githubDraftKey);
}
const face = computed(() =>
  form.value.photo
    ? 'upload:' + form.value.photo.id
    : connected
      ? me.value.avatar
      : role === 'student'
        ? 'avatar_xinghe.png'
        : '',
);
const dirty = computed(
  () => JSON.stringify(initial.value) !== JSON.stringify(form.value),
);
const problem = ref('');
const busy = ref(false);
const pending = ref(0);
warnOnUnload(() => dirty.value || busy.value || pending.value > 0);
function loading(flag: boolean) {
  pending.value += flag ? 1 : -1;
}
function unsaved() {
  return (
    !busy.value &&
    ((!dirty.value && !pending.value) ||
      window.confirm(t('settingsPage.discardUnsavedProfileChanges')))
  );
}
onBeforeRouteLeave(unsaved);
onBeforeRouteUpdate((to, from) => to.query.tab === from.query.tab || unsaved());
function clearStaged() {
  abandon(form.value.photo?.id);
  abandon(form.value.cover?.id);
}
onBeforeUnmount(clearStaged);
function reset() {
  dismissSuggestion();
  clearStaged();
  form.value = { ...initial.value };
  problem.value = '';
}
async function save() {
  if (role !== state.role || busy.value || pending.value || !dirty.value)
    return;
  const { bio, interests, skills, ...rest } = form.value;
  const p: Profile = {
    ...rest,
    handle: rest.handle.trim().toLowerCase(),
    display: rest.display.trim(),
    interests: tags(interests),
    skills: tags(skills),
  };
  if (!p.display && role === 'member') {
    problem.value = t('settingsPage.chooseADisplayName');
    return;
  }
  if (
    connected &&
    p.display !== me.value.name &&
    (Array.from(p.display || '').length < 2 ||
      Array.from(p.display || '').length > 12)
  ) {
    problem.value = t('settingsPage.use212CharactersDisplayName');
    return;
  }
  problem.value = profileProblem(p, role);
  if (problem.value) return;
  busy.value = true;
  try {
    if (props.live) {
      const { result, pending } = await saveAbout(props.live, p, bio.trim());
      clearStaged();
      dismissSuggestion();
      emit('saved', result);
      initial.value = snapshot(result);
      form.value = { ...initial.value };
      confirmation.value = pending
        ? t('settingsPage.submittedReviewPublicProfileStaysUnchangedUntil')
        : t('settingsPage.profileUpdated');
      notify(confirmation.value);
      return;
    }
    await saveFiles([p.photo, p.cover]);
    if (state.role !== role) return;
    account.value.profile = p;
    account.value.bio = bio.trim();
    await nextTick();
    if (storageError.value) throw Error('Storage unavailable');
    initial.value = snapshot();
    form.value = { ...initial.value };
    notify(t('settingsPage.profileSaved'));
  } catch (e) {
    problem.value = connected
      ? issue(e)
      : t('settingsPage.couldNotSaveCheckLocalStoragePermissions');
  } finally {
    busy.value = false;
  }
}
</script>
<template>
  <form class="profile-edit" @submit.prevent="save" @input="problem = confirmation = ''">
    <div class="github-suggestion" v-if="suggestion">
      <div>
        <strong><Icon name="github-logo" />{{ t('settingsPage.githubSuggestion') }}</strong>
        <p>{{ t('settingsPage.githubSuggestionHint') }}</p>
      </div>
      <button type="button" :disabled="busy || !!pending" class="text-link" @click="reset">
        {{ t('settingsPage.githubSkip') }}
      </button>
    </div>
    <p v-if="live?.pending && !confirmation" class="edit-info">
      {{
        t('settingsPage.editingPendingProfileChangesGoLiveAfter')
      }}
    </p>
    <p v-if="confirmation" role="status" class="edit-info">{{ confirmation }}</p>
    <div class="identity-edit">
      <div class="basic">
        <div class="field-pair">
          <label class="field"
            >{{ t('settingsPage.displayName')
            }}<input
              name="display"
              :maxlength="connected ? 12 : 26"
              autocomplete="off"
              v-model.trim="form.display"
              :placeholder="connected ? me.name : name"
          /></label>
          <label class="field"
            >{{ t('common.username')
            }}<span class="handle"
              ><span>@</span
              ><input
                name="handle"
                :readonly="connected"
                maxlength="24"
                v-model.trim="form.handle"
                autocapitalize="off"
                autocomplete="off"
                spellcheck="false" /></span
          ></label>
        </div>
        <label class="field"
          >{{ t('settingsPage.status')
          }}<input
            name="status"
            maxlength="48"
            v-model.trim="form.status"
            :placeholder="t('settingsPage.debuggingMyFirstRobot')"
        /></label>
        <label class="field"
          >{{ t('settingsPage.bio')
          }}<textarea
            name="bio"
            v-model="form.bio"
            maxlength="240"
            rows="4"
            :placeholder="t('settingsPage.whatWouldYouLikeOthersKnowAbout')"
          /><small>{{ form.bio.length }} / 240</small></label
        >
      </div>
      <div class="visual-edit">
        <div class="visual-sample">
          <Art v-if="form.cover" set="community" :index="'upload:' + form.cover.id" class="cover" />
          <Art v-else-if="remoteCover" set="community" :index="remoteCover" class="cover" /><PersonLink
            :id="connected ? me.id : undefined"
            :name="connected ? me.name : name"
            ><Art set="people" :index="face" :label="form.display || name"
          /></PersonLink>
        </div>
        <UploadField
          v-if="!connected || can('content.upload')"
          kind="image"
          v-model="form.photo"
          :label="t('settingsPage.changeAvatar')"
          @pending="loading"
        />
        <UploadField
          v-if="!connected || can('content.upload')"
          kind="image"
          v-model="form.cover"
          :label="t('common.changeCover')"
          @pending="loading"
        />
      </div>
    </div>
    <p class="privacy-hint">
      <Icon name="shield-check" />{{
        t('settingsPage.informationAppearsOnProfileUseAliasAnd')
      }}
    </p>
    <section v-if="live" class="readme-edit">
      <header class="spread">
        <h2>{{ t('settingsPage.profileReadme') }}</h2>
        <button type="button" class="text-link" @click="preview = !preview" :aria-pressed="preview">
          <Icon :name="preview ? 'pencil-simple' : 'eye'" />
          {{ preview ? t('common.edit') : t('settingsPage.previewReadme') }}
        </button>
      </header>
      <p class="muted">{{ t('settingsPage.readmeHelp') }}</p>
      <div v-if="preview" class="readme-preview">
        <RichText v-if="form.readme?.trim()" :body="form.readme" />
        <p v-else class="muted">{{ t('settingsPage.readmeEmpty') }}</p>
      </div>
      <label v-else class="field">
        <textarea ref="readmeField" name="readme" rows="7" maxlength="6000"
          :aria-label="t('settingsPage.profileReadme')"
          :placeholder="t('settingsPage.readmePlaceholder')" v-model="form.readme" />
        <small>{{ form.readme?.length || 0 }} / 6000</small>
      </label>
    </section>
    <section>
      <datalist id="interest-suggestions">
        <option v-for="v of suggestions('interest')" :value="v" :key="v" />
      </datalist>
      <datalist id="skill-suggestions">
        <option v-for="v of suggestions('skill')" :value="v" :key="v" />
      </datalist>
      <h2>{{ t('settingsPage.learningCollaboration') }}</h2>
      <div class="field-pair">
        <label class="field"
          >{{ t('common.interests')
          }}<input
            name="interests"
            list="interest-suggestions"
            maxlength="210"
            v-model="form.interests"
            :placeholder="t('settingsPage.visionRl')"
        /></label>
        <label class="field"
          >{{ t('common.skillsTools')
          }}<input
            name="skills"
            list="skill-suggestions"
            maxlength="210"
            v-model="form.skills"
            placeholder="Python, PyTorch"
        /></label>
      </div>
      <p class="muted">
        {{ t('settingsPage.useCommasSeparateUp8TagsPer') }}
      </p>
      <label class="field"
        >{{ t('settingsPage.currentlyLearning')
        }}<input
          name="learning"
          v-model.trim="form.learning"
          maxlength="110"
          :placeholder="t('settingsPage.learningToEvaluateAModel')"
      /></label>
      <div class="field-pair">
        <label class="field"
          >{{ t('settingsPage.openToCollaborationOn')
          }}<input
            name="collaboration"
            v-model.trim="form.collaboration"
            maxlength="90"
            :placeholder="t('settingsPage.openSourceHackathons')"
        /></label>
        <label class="field"
          >{{ t('common.languages')
          }}<input
            name="languages"
            v-model.trim="form.language"
            maxlength="60"
            :placeholder="t('settingsPage.englishChinese')"
        /></label>
      </div>
    </section>
    <section>
      <h2>{{ t('settingsPage.links') }}</h2>
      <p class="muted">
        {{
          t('settingsPage.privateByDefaultTurnOnLinksProfile')
        }}
      </p>
      <label class="field"
        >{{ t('settingsPage.githubUsername')
        }}<input
          name="github"
          v-model.trim="form.github"
          maxlength="39"
          placeholder="octocat"
          autocapitalize="off"
          spellcheck="false"
      /></label>
      <div class="field-pair">
        <label class="field"
          >{{ t('settingsPage.website')
          }}<input
            type="url"
            name="website"
            maxlength="300"
            v-model.trim="form.website"
            placeholder="https://"
            autocomplete="off"
        /></label>
        <label class="field"
          >{{ t('settingsPage.anotherProfile')
          }}<input
            type="url"
            name="other"
            maxlength="300"
            v-model.trim="form.other"
            placeholder="https://"
            autocomplete="off"
        /></label>
      </div>
    </section>
    <footer :class="{ modified: dirty }" class="save-profile">
      <p v-if="problem" role="alert">{{ problem }}</p>
      <div class="actions">
        <button class="btn primary" :disabled="!dirty || !!pending || busy">
          <i v-if="busy" class="spinner" />{{ t('settingsPage.saveProfile') }}
        </button>
        <button v-if="dirty" type="button" class="btn soft" :disabled="busy || !!pending" @click="reset">
          {{ t('common.cancel') }}
        </button>
        <router-link v-else-if="destination" class="text-link" :to="destination">
          {{ t('settingsPage.continueAfterGithub') }} <Icon name="arrow-right" />
        </router-link>
        <router-link v-else class="text-link" to="/profile"
          >{{ t('settingsPage.myProfile') }}<Icon name="arrow-up-right"
        /></router-link>
      </div>
    </footer>
  </form>
</template>
<style scoped>
.github-suggestion {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 22px;
  gap: 16px;
  flex-wrap: wrap;
  padding: 17px 20px;
  border: 1px solid var(--edge);
  border-radius: 12px;
  background: var(--wash);
}
.github-suggestion strong { display: inline-flex; align-items: center; gap: 8px; }
.github-suggestion p, .readme-edit > p { font-size: 13px; color: var(--muted); line-height: 1.8; margin: 5px 0; }
.readme-edit header h2 { margin: 0; }
.readme-edit textarea { min-height: 164px; line-height: 1.75; font-family: ui-monospace, monospace; resize: vertical; }
.readme-preview { min-height: 164px; padding: 16px 20px; border: 1px solid var(--edge); border-radius: 10px; margin-top: 12px; overflow-wrap: anywhere; }

.identity-edit {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(188px, 26%);
  gap: clamp(24px, 4vw, 64px);
}
.field-pair {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 20px;
}
.field-pair .field {
  margin-bottom: 4px;
}
.field small,
.muted,
.privacy-hint {
  color: var(--muted);
  font-size: 13px;
  font-weight: 450;
  line-height: 1.7;
}
.field small {
  text-align: right;
}
.privacy-hint {
  display: flex;
  gap: 8px;
  align-items: flex-start;
}
.privacy-hint .icon {
  margin-top: 2px;
  flex: none;
  font-size: 17px;
}
.handle {
  position: relative;
}
.handle span {
  position: absolute;
  top: 50%;
  left: 14px;
  transform: translateY(-50%);
  font-weight: 450;
  color: var(--muted);
}
.handle input {
  padding-left: 34px;
}
section {
  border-top: 1px solid var(--edge);
  margin-top: 28px;
  padding-top: 26px;
}
h2 {
  font-size: 18px;
}
h2 + .muted,
.field-pair + .muted {
  margin-top: 8px;
}
.visual-edit {
  align-self: start;
  margin-top: 20px;
}
.visual-sample {
  height: 92px;
  position: relative;
  --face: 76px;
  isolation: isolate;
  background: var(--accent);
  border-radius: 12px;
  margin-bottom: 48px;
}
.visual-sample .cover {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  border-radius: inherit;
  aspect-ratio: auto;
}
.visual-sample .people {
  position: absolute;
  left: 15px;
  bottom: -32px;
  box-shadow: 0 0 0 4px white;
}
.visual-edit .upload-field {
  margin-top: 14px;
}
.save-profile {
  padding: 14px 0;
  background: #fff;
  border-top: 1px solid var(--edge);
  margin-top: 28px;
}
.save-profile.modified {
  position: sticky;
  z-index: 3;
  bottom: 0;
  box-shadow: 0 -10px 12px #fff9;
}
.save-profile [role='alert'] {
  color: #a33e23;
  line-height: 1.7;
  margin-bottom: 10px;
  font-size: 14px;
}
@media (max-width: 870px) {
  .identity-edit {
    grid-template-columns: 1fr;
    gap: 6px;
  }
  .visual-edit {
    grid-row: 1;
    display: grid;
    grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
    column-gap: 10px;
    margin: 0;
  }
  .visual-sample {
    grid-column: 1/-1;
    height: 104px;
    margin-bottom: 26px;
  }
  .visual-sample .people {
    --face: 78px;
    bottom: -28px;
  }
  .visual-edit:deep(.actions) {
    gap: 6px;
  }
  .visual-edit:deep(p) {
    font-size: 11px;
  }
  .visual-edit:deep(.btn) {
    font-size: 13px;
    min-height: 38px;
    padding: 0 13px;
  }
}
@media (max-width: 550px) {
  .field-pair {
    grid-template-columns: 1fr;
    gap: 0;
  }
  .field-pair .field {
    margin-bottom: 0;
  }
  .field-pair + .muted {
    margin-top: 10px;
  }
  .save-profile {
    padding-bottom: max(12px, env(safe-area-inset-bottom));
  }
}
</style>
