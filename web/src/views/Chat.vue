<template>
    <div class="chat-view">
        <div>
            <main-nav :title="t('message.chat.title')" />
        </div>
        <div class="chat-page">
            <!--
                vue-advanced-chat 为 Web Component:
                1. 对象/数组型 props 必须 JSON.stringify, 否则组件内部 JSON.parse("[object Object]") 报错
                2. 事件为 CustomEvent, 负载在 $event.detail[0]
            -->
            <vue-advanced-chat
                height="100%"
                :current-user-id="myId"
                :rooms="JSON.stringify(rooms)"
                rooms-order="desc"
                :rooms-loaded="roomsLoaded"
                :loading-rooms="loadingRooms"
                :room-id="activeRoomId"
                :messages="JSON.stringify(messages)"
                :messages-loaded="messagesLoaded"
                :show-add-room="false"
                :show-files="false"
                :show-audio="false"
                :show-video="false"
                :show-reaction-emojis="false"
                :show-new-messages-divider="false"
                :show-footer="canSend"
                :message-actions="JSON.stringify([])"
                :menu-actions="JSON.stringify([])"
                :room-actions="JSON.stringify([])"
                :text-formatting="JSON.stringify({ disabled: true })"
                :link-options="JSON.stringify({ disabled: false, target: '_blank' })"
                :text-messages="JSON.stringify(textMessages)"
                :styles="JSON.stringify(chatStyles)"
                :theme="storeMain.theme === 'dark' ? 'dark' : 'light'"
                :responsive-breakpoint="821"
                @fetch-messages="onFetchMessages($event.detail[0])"
                @send-message="onSendMessage($event.detail[0])"
            >
                <!-- Native Web Component slots require the slot attribute. -->
                <!-- eslint-disable vue/no-deprecated-slot-attribute -->
                <template v-for="message in messages" :key="message._id">
                    <system-notification
                        v-if="message.notification"
                        :slot="`message_${message._id}`"
                        :notice="message.notification"
                        :date="message.date"
                        :time="message.timestamp"
                        :dark="storeMain.theme === 'dark'"
                    />
                </template>
                <!-- eslint-enable vue/no-deprecated-slot-attribute -->
            </vue-advanced-chat>
            <n-alert
                v-if="activeRoomId && activeRoomId !== '0' && !canSend && canSendTip"
                class="chat-tip"
                type="warning"
                :bordered="false"
            >
                {{ canSendTip }}
            </n-alert>
        </div>
    </div>
</template>

<script setup lang="ts">
import { computed, onMounted, watch } from 'vue';
import { useRoute } from 'vue-router';
import { useI18n } from 'vue-i18n';
import { useStoreMain } from '@/store/main';
import { useChatRooms } from '@/composables/useChatRooms';
import SystemNotification from '@/components/system-notification.vue';

const { t } = useI18n();

const storeMain = useStoreMain();
const route = useRoute();

const {
    myId,
    rooms,
    messages,
    roomsLoaded,
    messagesLoaded,
    loadingRooms,
    activeRoomId,
    canSend,
    canSendTip,
    loadContacts,
    onFetchMessages,
    onSendMessage,
    openPeerRoom,
    startPolling,
} = useChatRooms();

// 组件文案中文化(computed 以响应 locale 切换)
const textMessages = computed(() => ({
    ROOMS_EMPTY: t('message.chat.roomsEmpty'),
    ROOM_EMPTY: t('message.chat.roomEmpty'),
    NEW_MESSAGES: t('message.chat.newMessages'),
    MESSAGES_EMPTY: t('message.chat.messagesEmpty'),
    CONVERSATION_STARTED: activeRoomId.value === '0'
        ? t('message.chat.notificationHistory')
        : t('message.chat.conversationStarted'),
    TYPE_MESSAGE: t('message.chat.typeMessage'),
    SEARCH: t('message.chat.searchRoom'),
    IS_ONLINE: t('message.chat.isOnline'),
    IS_TYPING: t('message.chat.isTyping'),
}));

// 配色对齐站点(亮/暗两套由 theme prop 切换, 这里覆盖容器背景与气泡主色)
const chatStyles = computed(() => {
    const dark = storeMain.theme === 'dark';
    return {
        general: {
            backgroundInput: dark ? '#2c2c32' : '#ffffff',
        },
        footer: {
            background: dark ? '#18181c' : '#f8f8f8',
        },
    };
});

// ?to=<user_id> 进入: 直接打开与某人的会话(无私信入口传 nickname/avatar 种子信息)
const openFromRoute = () => {
    const to = Number(route.query.to);
    if (to > 0) {
        openPeerRoom(to, {
            username: (route.query.u as string) || '',
            nickname: (route.query.n as string) || '',
            avatar: (route.query.a as string) || '',
        });
    }
};

watch(() => route.query.to, openFromRoute);

onMounted(async () => {
    loadingRooms.value = true;
    await loadContacts();
    loadingRooms.value = false;
    openFromRoute();
    startPolling();
});
</script>

<style lang="less" scoped>
.chat-view {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    grid-template-rows: auto minmax(0, 1fr);
    height: 100vh;
    height: 100dvh;
}

.chat-page {
    min-height: 0;
    display: grid;
    grid-template-rows: minmax(0, 1fr) auto;

    .chat-tip {
        justify-content: center;
    }
}
</style>
