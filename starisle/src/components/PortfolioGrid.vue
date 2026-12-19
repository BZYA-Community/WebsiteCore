<script setup lang="ts">
import { t } from '../locales';
import { countLikes, countReplies, countShares, excerpt } from '../data/feed';
import type { portfolio } from '../data/profile';
defineProps<{ items: ReturnType<typeof portfolio> }>();
</script>
<template>
  <div class="portfolio-grid">
    <router-link
      v-for="{ item, path } in items"
      class="profile-item portfolio-card"
      :key="item.key"
      :to="path"
    >
      <Art
        v-if="item.images.length"
        :set="item.kind === 'story' ? 'editorial' : 'community'"
        :index="item.images[0]"
      />
      <span
        v-else
        class="portfolio-placeholder"
        :class="{ writing: item.kind === 'story' }"
        aria-hidden="true"
      >
        <template v-if="item.body && item.kind === 'story'">
          <Icon name="quotes" />
          <span class="clamp">{{ excerpt(item.body) }}</span>
        </template>
        <Icon v-else :name="item.kind === 'story' ? 'newspaper' : 'code-block'" />
      </span>
      <div class="portfolio-body">
        <div class="portfolio-meta">
          <span>{{ item.label }}</span
          ><i class="dot" /><time>{{ item.date }}</time>
        </div>
        <h3 class="clamp">{{ item.title }}</h3>
        <div class="portfolio-stats">
          <span :title="t('user.likes')"
            ><Icon name="heart" /><span class="sr-only">{{ t('user.likes') }}</span
            >{{ countLikes(item) }}</span
          >
          <span :title="t('common.comments')"
            ><Icon name="chat-circle" /><span class="sr-only">{{ t('common.comments') }}</span
            >{{ countReplies(item) }}</span
          >
          <span :title="t('user.shares')"
            ><Icon name="share-network" /><span class="sr-only">{{ t('user.shares') }}</span
            >{{ countShares(item) }}</span
          >
          <Icon name="arrow-up-right" />
        </div>
      </div>
    </router-link>
  </div>
</template>
<style>
.portfolio-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(min(265px, 100%), 1fr));
  gap: 22px;
  padding: 14px 0;
}
.profile-rows .portfolio-grid {
  margin-top: 10px;
}
.portfolio-grid .portfolio-card {
  display: flex;
  flex-direction: column;
  align-items: stretch;
  border: 1px solid var(--edge);
  border-radius: 14px;
  padding: 0;
  gap: 0;
  overflow: hidden;
  transition: box-shadow 0.25s var(--ease-out);
}
.portfolio-grid .portfolio-card:hover {
  box-shadow: 0 12px 28px -18px #19324d4d;
}
.portfolio-grid .portfolio-card > .art,
.portfolio-placeholder {
  width: 100%;
  aspect-ratio: 2.06;
  border-radius: 0;
  border-bottom: 1px solid var(--edge);
}
.portfolio-grid .art img {
  object-fit: cover;
}
.portfolio-placeholder {
  font-size: 38px;
  display: grid;
  place-items: center;
  background: #e9eff4;
  color: #466383;
}
.portfolio-placeholder.writing {
  background: #f4f1ec;
  color: #816748;
}
.portfolio-placeholder:has(.clamp) {
  place-items: start;
  align-content: center;
  gap: 5px;
  font-size: 20px;
  padding: 0 8%;
}
.portfolio-placeholder .clamp {
  font-size: 14px;
  font-family: 'Songti SC', 'SimSun', serif;
  line-height: 1.6;
  color: #634e38;
  -webkit-line-clamp: 3;
}
.portfolio-body {
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 16px 18px 14px;
}
.portfolio-body h3 {
  font-size: 17px;
  line-height: 1.5;
  letter-spacing: 0;
}
.portfolio-meta,
.portfolio-stats,
.portfolio-stats > span {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 13px;
  color: var(--muted);
  font-variant-numeric: tabular-nums;
}
.portfolio-stats {
  flex-wrap: wrap;
  margin-top: auto;
  padding-top: 5px;
  gap: 18px;
}
.portfolio-stats > span {
  gap: 5px;
}
.portfolio-stats .icon {
  font-size: 16px;
}
.portfolio-stats > .icon {
  margin-left: auto;
}
@media (max-width: 560px) {
  .portfolio-grid {
    padding-top: 0;
    gap: 0;
  }
  .portfolio-grid .portfolio-card {
    border-width: 0 0 1px;
    border-radius: 0;
    flex-direction: row;
    align-items: center;
    gap: 14px;
    padding-block: 16px;
  }
  .portfolio-grid .portfolio-card > .art {
    flex: none;
    width: 31%;
    aspect-ratio: 1.1;
    border-radius: 9px;
    border: 1px solid var(--edge);
  }
  .portfolio-grid .portfolio-placeholder {
    display: none;
  }
  .portfolio-body {
    padding: 0;
    gap: 6px;
  }
  .portfolio-meta,
  .portfolio-stats,
  .portfolio-stats > span {
    font-size: 12px;
  }
  .portfolio-stats {
    gap: 8px 14px;
    padding-top: 0;
  }
  .portfolio-stats > span {
    gap: 4px;
  }
  .portfolio-stats > .icon {
    display: none;
  }
}
</style>
