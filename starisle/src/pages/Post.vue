<script setup lang="ts">
import ReportActions from '../service/ReportActions.vue';
import { useRoute } from 'vue-router';
import { t } from '../locales';
import { usePublication } from '../service/publications';
import { feedback, blocked } from '../service/feedback';
import { day } from '../service/client';
import RichText from '../components/RichText.vue';
import ListFrame from '../components/ListFrame.vue';
import EntryActions from '../components/EntryActions.vue';
import Author from '../service/Author.vue';
import Conversation from '../service/Conversation.vue';

const { item, record, detail, error, load, loading } = usePublication(
  Number(useRoute().params.id),
  'post',
);
</script>
<template>
  <section class="content core-detail">
    <router-link to="/home" class="text-link"><Icon name="arrow-left" />{{ t('common.home') }}</router-link>
    <article v-if="item && detail && record">
      <h1>{{ item.title || item.person.name + t('home.sPost') }}</h1>
      <div class="spread"><Author :author="record.author" :stamp="day(record.created_on)" /><ReportActions kind="post" :target="record.id" :author="record.author_id" back="/home"/></div>
      <div class="core-tags">
        <router-link
          v-for="tag of item.tags"
          :key="tag"
          :to="{ path: '/home', query: { tab: 'topics', topic: tag } }"
          >#{{ tag }}</router-link
        >
      </div>
      <RichText :body="detail.body" />
      <figure v-for="(img, i) in detail.images" :key="img">
        <img :src="img" :alt="t('home.figureIndex', { index: i + 1 })" loading="lazy" />
      </figure>
      <router-link v-if="detail.linked?.url" class="text-link" :to="detail.linked.url"
        ><Icon name="paperclip" />{{ detail.linked.title }}<Icon name="arrow-up-right"
      /></router-link>
      <div class="spread post-actions">
        <EntryActions :item="item" />
        <button
          type="button"
          class="action card-dislike"
          :disabled="blocked(record)"
          :aria-pressed="record.preference === -1"
          @click="feedback(record, record.preference === -1 ? 'neutral' : 'dislike')"
        >
          <Icon :name="record.preference === -1 ? 'thumbs-down-fill' : 'thumbs-down'" />{{
            record.preference === -1 ? t('home.restore') : t('home.notInterested')
          }}
        </button>
      </div>
      <Conversation :item="record" />
    </article>
    <div v-else-if="error" class="core-empty" role="alert">
      {{ error }} <button class="text-link" @click="load()">{{ t('common.refresh') }}</button>
    </div>
    <ListFrame kind="home" v-else :loading="loading" :count="1" />
  </section>
</template>
<style scoped>
.post-actions {
  margin-block: 24px;
  flex-wrap: wrap;
  gap: 12px;
}
.post-actions .action {
  color: var(--muted);
  font-size: 13px;
}
.core-tags a {
  color: var(--accent-ink);
  font-size: 14px;
}
</style>
