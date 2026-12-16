<template>
  <SSheet :show="show" class="cropper-sheet" :title="t('setting.avatar.cropTitle')" :width="520" :mask-closable="false" :closable="!loading" @update:show="handleClose">
    <div class="cropper-wrap">
      <cropper
        ref="cropperRef"
        :src="src"
        :stencil-component="CircleStencil"
        :stencil-props="{ aspectRatio: 1 }"
        :canvas="{ maxWidth: 512, maxHeight: 512, imageSmoothingQuality: 'high' }"
        image-restriction="fit-area"
      />
    </div>
    <div class="cropper-tools">
      <SButton icon variant="plain" :aria-label="t('compose.crop.zoomOut')" @click="cropperRef?.zoom(0.8)"><i-ph-magnifying-glass-minus /></SButton>
      <SButton icon variant="plain" :aria-label="t('compose.crop.zoomIn')" @click="cropperRef?.zoom(1.25)"><i-ph-magnifying-glass-plus /></SButton>
      <SButton icon variant="plain" :aria-label="t('compose.crop.rotate')" @click="cropperRef?.rotate(90)"><i-ph-arrow-clockwise /></SButton>
    </div>
    <template #footer>
      <SButton size="lg" variant="gray" :disabled="loading" @click="handleClose(false)">{{ t('setting.avatar.cropCancel') }}</SButton>
      <SButton size="lg" variant="prominent" :loading="loading" @click="handleConfirm">{{ t('setting.avatar.cropConfirm') }}</SButton>
    </template>
  </SSheet>
</template>

<script setup lang="ts">
import { onBeforeUnmount, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { CircleStencil, Cropper } from 'vue-advanced-cropper';
import 'vue-advanced-cropper/dist/style.css';

const { t } = useI18n();

const props = defineProps<{
    show: boolean;
    src: string;
    loading?: boolean;
}>();

const emit = defineEmits<{
    (e: 'update:show', value: boolean): void;
    (e: 'confirm', blob: Blob): void;
}>();

const cropperRef = ref<InstanceType<typeof Cropper>>();

// The sheet scales in, so the first measurement is slightly small.
let settle = 0;
watch(() => props.show, (show) => {
    window.clearTimeout(settle);
    if (show) settle = window.setTimeout(() => cropperRef.value?.refresh(), 520);
}, { immediate: true });
onBeforeUnmount(() => window.clearTimeout(settle));

const handleClose = (value: boolean) => {
    emit('update:show', value);
};

const handleConfirm = () => {
    const result = cropperRef.value?.getResult();
    const canvas = result?.canvas;
    if (!canvas) {
        return;
    }
    // 输出统一为正方形 PNG(canvas 选项已限制最长边 512)
    canvas.toBlob(
        (blob) => {
            if (blob) {
                emit('confirm', blob);
            }
        },
        'image/png',
    );
};
</script>

<style>
/* What will be cut away sinks under the green. */
.cropper-sheet .s-sheet-body { padding: 0 !important; } .cropper-wrap { height: min(460px, 54dvh); overflow: hidden; background: var(--accent); touch-action: none; }
.cropper-wrap .vue-advanced-cropper { height: 100%; } .cropper-wrap :is(.vue-advanced-cropper__background, .vue-advanced-cropper__foreground) { background: var(--accent); } .cropper-wrap .vue-advanced-cropper__foreground { opacity: 0.78; }
.cropper-wrap .vue-circle-stencil__preview { border: 3px solid var(--label); } .cropper-wrap .vue-simple-handler { width: 14px; height: 14px; border-radius: 50%; background: var(--label); }
.cropper-tools { display: flex; justify-content: center; gap: 28px; padding: 10px 0; } .cropper-tools .s-btn { --h: 48px; }
</style>
