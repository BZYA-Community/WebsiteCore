<script setup lang="ts">
import { type Certificate } from '../data/config'
import { t } from '../state'
import Dialog from './Dialog.vue'
import CertificateSheet from './CertificateSheet.vue'
defineProps<{ record: Certificate }>()
defineEmits<{ close: [] }>()
function print() {
  window.print()
}
</script>
<template>
  <Dialog :title="t('结业证书', 'Certificate')" @close="$emit('close')">
    <div class="certificate-view">
      <CertificateSheet :record="record" />
      <div class="certificate-buttons spread">
        <p>
          {{
            t(
              '仅用于本地展示，不代表学院正式认证。',
              'For this local demo only. No institutional accreditation.',
            )
          }}
        </p>
        <button class="btn primary" @click="print">
          <Icon name="printer" />{{ t('打印或存为 PDF', 'Print or save as PDF') }}
        </button>
      </div>
    </div>
  </Dialog>
</template>
<style>
dialog:has(.certificate-view) {
  max-width: min(95vw, 895px);
}
.certificate-buttons {
  flex-wrap: wrap;
  gap: 12px;
  margin-top: 20px;
}
.certificate-buttons p {
  font-size: 13px;
  color: var(--muted);
}
@media print {
  @page {
    size: A4 landscape;
    margin: 10mm;
  }
  html:has(.certificate-view),
  body:has(.certificate-view) {
    overflow: visible !important;
    width: 100% !important;
    height: auto !important;
  }
  body:has(.certificate-view) > :not(:has(.certificate-view)):not(dialog) {
    display: none !important;
  }
  body:has(.certificate-view) #app:not(:has(.certificate-view)) {
    display: none !important;
  }
  body:has(.certificate-view) * {
    visibility: hidden !important;
    animation: none !important;
    transition: none !important;
  }
  body:has(.certificate-view) .certificate-view,
  body:has(.certificate-view) .certificate-sheet,
  body:has(.certificate-view) .certificate-sheet * {
    visibility: visible !important;
  }
  body:has(.certificate-view) dialog:has(.certificate-view),
  body:has(.certificate-view) .dialog-body:has(.certificate-view) {
    position: fixed;
    inset: 0;
    transform: none;
    width: 100%;
    max-width: none;
    max-height: none;
    height: auto;
    overflow: visible;
    padding: 0;
    border: 0;
    margin: 0;
    background: white;
  }
  dialog:has(.certificate-view)::backdrop {
    background: white;
  }
  body:has(.certificate-view) .certificate-buttons {
    display: none;
  }
  body:has(.certificate-view) .certificate-sheet {
    position: fixed;
    inset: 0 auto auto 0;
    max-width: 266mm;
  }
}
</style>
