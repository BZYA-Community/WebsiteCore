<!-- Shown in place of a composer while the account still has to be verified. -->
<template>
  <div class="verify-hint">
    <div class="verify-hint-text">
      <p>{{ t(needsPhone ? 'setting.contact.oauthPhoneRequired' : 'identity.guestHint') }}</p>
      <p v-if="!verificationAvailable" class="verify-hint-warn">{{ t(needsPhone ? 'setting.contact.smsUnavailable' : 'identity.guestVerifyUnavailable') }}</p>
    </div>
    <SButton v-if="verificationAvailable" variant="prominent" @click="router.push({ name: 'setting', query: { onboarding: needsPhone ? 'phone' : 'contact' } })">{{ t('identity.guestVerifyAction') }}</SButton>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue';
import { useStoreProfile } from '@/store/profile';
import { useStoreUser } from '@/store/user';
import { useRouter } from 'vue-router';
import { storeToRefs } from 'pinia';
import { useI18n } from 'vue-i18n';

const { t } = useI18n();
const router = useRouter();
const { profile } = storeToRefs(useStoreProfile());
const user = useStoreUser();
const needsPhone = computed(() => user.userInfo.oauth_phone_required && !user.userInfo.phone_verified);
const verificationAvailable = computed(() => needsPhone.value
    ? profile.value.phoneVerificationAvailable
    : profile.value.contactVerificationAvailable);
</script>

<style>
.verify-hint { display: flex; align-items: center; gap: 12px 24px; padding: 16px 0; border-block: 1px solid var(--label); font: 500 1.0625rem / 1.5 var(--font); } .verify-hint-text { flex: 1; min-width: 0; display: grid; gap: 4px; } .verify-hint-warn { color: var(--label-2); font: var(--text-subhead); }
@media (max-width: 520px) { .verify-hint { flex-wrap: wrap; } .verify-hint-text { flex-basis: 100%; } }
</style>
