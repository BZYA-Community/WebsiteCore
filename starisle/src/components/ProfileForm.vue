<script setup lang="ts">
import { suggestions } from '../service/operations'
import { connected, sameOriginMedia } from '../service/env'
import { me, can, problem as issue } from '../service/client'
import { type Info, saveAbout, aboutForm } from '../service/profile'
import { computed, nextTick, ref, onBeforeUnmount } from 'vue'
import { onBeforeRouteLeave, onBeforeRouteUpdate } from 'vue-router'
import { account, state, notify, t, name, storageError, type Profile } from '../state'
import { profileProblem, handleFor, tags } from '../data/profile'
import { abandon, saveFiles } from '../data/attachments'
import { warnOnUnload } from '../data/unsaved'
import UploadField from './UploadField.vue'
const props = defineProps<{ live?: Info }>()
const emit = defineEmits<{ saved: [value: Info] }>()
const role = state.role!
const remoteCover = computed(() => sameOriginMedia(props.live?.pending?.cover || props.live?.about.cover))
const confirmation = ref('')
function snapshot(live = props.live) {
  if (live) {
    const { bio, ...p } = aboutForm(live)
    return {
      ...p,
      cover: undefined as Profile['cover'],
      photo: undefined as Profile['photo'],
      bio,
      interests: p.interests?.join('，') || '',
      skills: p.skills?.join('，') || '',
    }
  }
  const p = account.value.profile
  return {
    ...p,
    display: p.display || '',
    handle: handleFor(role),
    bio: account.value.bio,
    interests: p.interests?.join('，') || '',
    skills: p.skills?.join('，') || '',
  }
}
const initial = ref(snapshot())
const form = ref({ ...initial.value })
const face = computed(() =>
  form.value.photo
    ? 'upload:' + form.value.photo.id
    : connected
      ? me.value.avatar
      : role === 'student'
        ? 'avatar_xinghe.png'
        : '',
)
const dirty = computed(() => JSON.stringify(initial.value) !== JSON.stringify(form.value))
const problem = ref('')
const busy = ref(false)
const pending = ref(0)
warnOnUnload(() => dirty.value || busy.value || pending.value > 0)
function loading(flag: boolean) {
  pending.value += flag ? 1 : -1
}
function unsaved() {
  return (
    !busy.value &&
    ((!dirty.value && !pending.value) ||
      window.confirm(t('修改尚未保存。放弃修改并离开？', 'Discard unsaved profile changes?')))
  )
}
onBeforeRouteLeave(unsaved)
onBeforeRouteUpdate((to, from) => to.query.tab === from.query.tab || unsaved())
function clearStaged() {
  abandon(form.value.photo?.id)
  abandon(form.value.cover?.id)
}
onBeforeUnmount(clearStaged)
function reset() {
  clearStaged()
  form.value = { ...initial.value }
  problem.value = ''
}
async function save() {
  if (role !== state.role || busy.value || pending.value || !dirty.value) return
  const { bio, interests, skills, ...rest } = form.value
  const p: Profile = {
    ...rest,
    handle: rest.handle.trim().toLowerCase(),
    display: rest.display.trim(),
    interests: tags(interests),
    skills: tags(skills),
  }
  if (!p.display && role === 'member') {
    problem.value = t('请填写一个昵称。', 'Choose a display name.')
    return
  }
  if (
    connected &&
    p.display !== me.value.name &&
    (Array.from(p.display || '').length < 2 || Array.from(p.display || '').length > 12)
  ) {
    problem.value = t('昵称长度为 2 至 12 个字。', 'Use 2–12 characters for the display name.')
    return
  }
  problem.value = profileProblem(p, role)
  if (problem.value) return
  busy.value = true
  try {
    if (props.live) {
      const { result, pending } = await saveAbout(props.live, p, bio.trim())
      clearStaged()
      emit('saved', result)
      initial.value = snapshot(result)
      form.value = { ...initial.value }
      confirmation.value = pending
        ? t(
            '已提交审核。通过之前，主页继续展示原资料。',
            'Submitted for review. Your public profile stays unchanged until approval.',
          )
        : t('个人资料已更新。', 'Profile updated.')
      notify(confirmation.value)
      return
    }
    await saveFiles([p.photo, p.cover])
    if (state.role !== role) return
    account.value.profile = p
    account.value.bio = bio.trim()
    await nextTick()
    if (storageError.value) throw Error('Storage unavailable')
    initial.value = snapshot()
    form.value = { ...initial.value }
    notify(t('个人资料已保存', 'Profile saved'))
  } catch (e) {
    problem.value = connected
      ? issue(e)
      : t(
          '无法保存，请检查浏览器的本地存储权限与剩余空间。',
          'Could not save. Check local storage permissions and space.',
        )
  } finally {
    busy.value = false
  }
}
</script>
<template>
  <form class="profile-edit" @submit.prevent="save" @input="problem = confirmation = ''">
    <p v-if="live?.pending && !confirmation" class="edit-info">
      {{
        t(
          '这里显示待审资料，审核通过后将在主页更新。',
          'Editing your pending profile. Changes go live after review.',
        )
      }}
    </p>
    <p v-if="confirmation" role="status" class="edit-info">{{ confirmation }}</p>
    <div class="identity-edit">
      <div class="basic">
        <div class="field-pair">
          <label class="field"
            >{{ t('昵称', 'Display name')
            }}<input
              name="display"
              :maxlength="connected ? 12 : 26"
              autocomplete="off"
              v-model.trim="form.display"
              :placeholder="connected ? me.name : name"
          /></label>
          <label class="field"
            >{{ t('用户名', 'Username')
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
          >{{ t('当前状态', 'Status')
          }}<input
            name="status"
            maxlength="48"
            v-model.trim="form.status"
            :placeholder="t('在调试我的第一台机器人', 'Debugging my first robot')"
        /></label>
        <label class="field"
          >{{ t('个人简介', 'Bio')
          }}<textarea
            name="bio"
            v-model="form.bio"
            maxlength="240"
            rows="4"
            :placeholder="t('想让社区里的伙伴了解你什么？', 'What would you like others to know about you?')"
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
          :label="t('更换头像', 'Change avatar')"
          @pending="loading"
        />
        <UploadField
          v-if="!connected || can('content.upload')"
          kind="image"
          v-model="form.cover"
          :label="t('更换封面', 'Change cover')"
          @pending="loading"
        />
      </div>
    </div>
    <p class="privacy-hint">
      <Icon name="shield-check" />{{
        t(
          '这些资料会出现在个人主页。建议使用化名，请勿填写学校班级、住址或联系方式。',
          'This information appears on your profile. Use an alias and leave out school, address and contact details.',
        )
      }}
    </p>
    <section>
      <datalist id="interest-suggestions">
        <option v-for="v of suggestions('interest')" :value="v" :key="v" />
      </datalist>
      <datalist id="skill-suggestions">
        <option v-for="v of suggestions('skill')" :value="v" :key="v" />
      </datalist>
      <h2>{{ t('学习与协作', 'Learning & collaboration') }}</h2>
      <div class="field-pair">
        <label class="field"
          >{{ t('兴趣方向', 'Interests')
          }}<input
            name="interests"
            list="interest-suggestions"
            maxlength="210"
            v-model="form.interests"
            :placeholder="t('计算机视觉、强化学习', 'Vision, RL')"
        /></label>
        <label class="field"
          >{{ t('技能与工具', 'Skills & tools')
          }}<input
            name="skills"
            list="skill-suggestions"
            maxlength="210"
            v-model="form.skills"
            placeholder="Python, PyTorch"
        /></label>
      </div>
      <p class="muted">
        {{ t('用逗号或顿号分隔，每组最多 8 个标签。', 'Use commas to separate up to 8 tags per group.') }}
      </p>
      <label class="field"
        >{{ t('正在学习', 'Currently learning')
        }}<input
          name="learning"
          v-model.trim="form.learning"
          maxlength="110"
          :placeholder="t('这个月想练习模型评估', 'Learning to evaluate a model')"
      /></label>
      <div class="field-pair">
        <label class="field"
          >{{ t('希望合作的方向', 'Open to collaboration on')
          }}<input
            name="collaboration"
            v-model.trim="form.collaboration"
            maxlength="90"
            :placeholder="t('开源项目、组队参赛', 'Open source, hackathons')"
        /></label>
        <label class="field"
          >{{ t('交流语言', 'Languages')
          }}<input
            name="languages"
            v-model.trim="form.language"
            maxlength="60"
            :placeholder="t('中文、英语', 'English, Chinese')"
        /></label>
      </div>
    </section>
    <section>
      <h2>{{ t('外部链接', 'Links') }}</h2>
      <p class="muted">
        {{
          t(
            '默认仅自己可见。可在「主页展示」中开启，分享前请检查链接是否包含个人信息。',
            'Private by default. Turn on links in Profile visibility after checking for personal information.',
          )
        }}
      </p>
      <label class="field"
        >{{ t('GitHub 用户名', 'GitHub username')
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
          >{{ t('个人网站', 'Website')
          }}<input
            type="url"
            name="website"
            maxlength="300"
            v-model.trim="form.website"
            placeholder="https://"
            autocomplete="off"
        /></label>
        <label class="field"
          >{{ t('其他主页', 'Another profile')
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
          <i v-if="busy" class="spinner" />{{ t('保存资料', 'Save profile') }}
        </button>
        <button v-if="dirty" type="button" class="btn soft" :disabled="busy || !!pending" @click="reset">
          {{ t('取消', 'Cancel') }}
        </button>
        <router-link v-else class="text-link" to="/profile"
          >{{ t('查看主页', 'My profile') }}<Icon name="arrow-up-right"
        /></router-link>
      </div>
    </footer>
  </form>
</template>
<style scoped>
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
