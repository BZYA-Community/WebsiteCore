<script setup lang="ts">
import { ref } from 'vue';
import { t } from '../locales';
const props = defineProps<{ images: string[]; title: string }>();
const current = ref(0);
const lightbox = ref<HTMLDialogElement>();
function step(n: number) {
  current.value =
    (current.value + n + props.images.length) % props.images.length;
}
</script>
<template>
  <div class="gallery">
    <button
      class="gallery-main"
      :aria-label="t('common.viewFullImage')"
      @click="lightbox?.showModal()"
    >
      <Art set="community" :index="images[current]" :alt="title + ' ' + (current + 1)" />
    </button>
    <div class="gallery-row" v-if="images.length > 1">
      <button
        v-for="(img, i) in images"
        :key="img"
        :aria-label="t('common.imageIndex', { index: i + 1 })"
        :aria-pressed="i === current"
        @click="current = i"
      >
        <Art set="community" :index="img" />
      </button>
    </div>
    <dialog
      ref="lightbox"
      :aria-label="title"
      @click.self="lightbox?.close()"
      @keydown.right="step(1)"
      @keydown.left="step(-1)"
    >
      <div class="spread">
        <strong>{{ title }}</strong
        ><button autofocus class="icon-btn" :aria-label="t('common.close')" @click="lightbox?.close()">
          <Icon name="x" />
        </button>
      </div>
      <Art set="community" :index="images[current]" :alt="title + ' ' + (current + 1)" />
      <div class="actions" v-if="images.length > 1">
        <button class="icon-btn" @click="step(-1)" :aria-label="t('common.previous')">
          <Icon name="arrow-left" />
        </button>
        {{ current + 1 }} / {{ images.length }}
        <button class="icon-btn" @click="step(1)" :aria-label="t('common.next')">
          <Icon name="arrow-right" />
        </button>
      </div>
    </dialog>
  </div>
</template>
<style>
.gallery .gallery-main {
  display: block;
  width: 100%;
  cursor: zoom-in;
}
.gallery .gallery-main .art {
  aspect-ratio: 1.52;
  border: 1px solid var(--edge);
  border-radius: 14px;
}
.gallery-row {
  display: flex;
  gap: 10px;
  margin-top: 10px;
  flex-wrap: wrap;
}
.gallery-row button {
  width: 23%;
  border-radius: 8px;
  border: 2px solid transparent;
  padding: 2px;
}
.gallery-row button[aria-pressed='true'] {
  border-color: var(--link);
}
.gallery-row .art.community {
  border-radius: 5px;
}
.gallery dialog {
  max-width: 94vw;
  width: 1340px;
  max-height: 96dvh;
  padding: 13px 24px;
}
.gallery dialog .actions {
  justify-content: center;
}
.gallery dialog .art.community {
  height: calc(96dvh - 154px);
  width: 100%;
  border-radius: 6px;
  aspect-ratio: auto;
  background: white;
}
.gallery dialog .art.uploaded img {
  object-fit: contain;
}
.gallery dialog .spread {
  flex-wrap: nowrap;
  gap: 16px;
  margin-bottom: 7px;
}
.gallery dialog strong {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
</style>
