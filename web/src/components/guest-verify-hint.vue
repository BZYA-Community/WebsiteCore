<template>
    <div class="compose-wrap">
        <n-alert type="info">{{ t(needsPhone ? 'setting.contact.oauthPhoneRequired' : 'identity.guestHint') }}</n-alert>
        <n-alert v-if="!verificationAvailable" type="warning" style="margin-top: 8px">
            {{ t(needsPhone ? 'setting.contact.smsUnavailable' : 'identity.guestVerifyUnavailable') }}
        </n-alert>
        <div class="login-wrap">
            <n-button
                v-if="verificationAvailable"
                strong
                secondary
                round
                type="primary"
                @click="router.push({ name: 'setting', query: { onboarding: needsPhone ? 'phone' : 'contact' } })"
            >
                {{ t('identity.guestVerifyAction') }}
            </n-button>
        </div>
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
