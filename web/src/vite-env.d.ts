/// <reference types="vite/client" />
/// <reference types="naive-ui/volar" />

interface ImportMetaEnv {
  readonly VITE_HOST: string;
  readonly VITE_ISSUES_URL?: string;
  readonly VITE_STATUS_URL?: string;
  readonly VITE_IRC_URL?: string;
  readonly VITE_USE_FRIENDSHIP: string;
  readonly VITE_USE_WEB_PROFILE: string;
  readonly VITE_ENABLE_TRENDS_BAR: string;
  readonly VITE_ENABLE_POST_EASTER_EGGS: string;
  readonly VITE_ALLOW_USER_REGISTER: string;
  readonly VITE_ALLOW_PHONE_BIND: string;
  readonly VITE_ALLOW_ACTIVATION: string;
  readonly VITE_ALLOW_TWEET_ATTACHMENT: string;
  readonly VITE_ALLOW_TWEET_VIDEO: string;
  readonly VITE_ALLOW_TWEET_LABEL: string;
  readonly VITE_ALLOW_TWEET_VISIBILITY: string;
  readonly VITE_DEFAULT_MSG_LOOP_INTERVAL: number;
  readonly VITE_DEFAULT_TWEET_VISIBILITY: string;
  readonly VITE_DEFAULT_TWEET_IMAGE_404: string;
  readonly VITE_DEFAULT_TWEET_MAX_LENGTH: number;
  readonly VITE_TWEET_WEB_ELLIPSIS_SIZE: number;
  readonly VITE_TWEET_MOBILE_ELLIPSIS_SIZE: number;
  readonly VITE_DEFAULT_COMMENT_MAX_LENGTH: number;
  readonly VITE_DEFAULT_REPLY_MAX_LENGTH: number;
  readonly VITE_TWEET_IMAGE_THUMBNAIL: string;
  readonly VITE_RIGHT_FOLLOW_TOPIC_MAX_SIZE: number;
  readonly VITE_RIGHT_HOT_TOPIC_MAX_SIZE: number;
  readonly VITE_COPYRIGHT_TOP: string;
  readonly VITE_COPYRIGHT_LEFT: string;
  readonly VITE_COPYRIGHT_LEFT_LINK: string;
  readonly VITE_COPYRIGHT_RIGHT: string;
  readonly VITE_COPYRIGHT_RIGHT_LINK: string;
}

interface ImportMeta {
  readonly env: ImportMetaEnv;
}

// The common language build exports the same Highlight.js instance type.
declare module 'highlight.js/lib/common' {
  export { default } from 'highlight.js';
}
