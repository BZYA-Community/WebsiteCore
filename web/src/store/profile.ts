import { defineStore } from "pinia";
import { ref } from "vue";
import { getSiteProfile } from '@/api/site';
const uploadHardLimits = { attachment_max_bytes: 15 * 1024 ** 2, course_attachment_max_bytes: 50 * 1024 ** 2, course_resource_max_bytes: 2 * 1024 ** 3, video_input_max_bytes: 30 * 1024 ** 2 };

export const useStoreProfile = defineStore("profile", () => {

    const profile = ref({
        writeCaptcha: undefined as NetReq.WriteCaptcha | undefined,
        coursesEnabled: false,
        passkeyAvailable: false,
        totpAvailable: false,
        githubOAuthAvailable: false,
        codebergOAuthAvailable: false,
        ircLoginConfigured: false,
        ircLoginAvailable: false,
        projectsEnabled: false,
        accountVerifyMode: 'email' as 'email' | 'phone',
        contactVerificationAvailable: false,
        phoneVerificationAvailable: undefined as boolean | undefined,
        passwordRecoveryAvailable: false,
        uploadLimits: { ...uploadHardLimits },
        enableTrendsBar: true,
        allowTweetAttachment: true,
        allowTweetVideo: true,
        allowUserRegister: true,
        allowPhoneBind: true,
        defaultTweetMaxLength: 2000,
        tweetWebEllipsisSize: 400,
        tweetMobileEllipsisSize: 300,
        defaultTweetVisibility: 'public',
        defaultMsgLoopInterval: 5000,
        copyrightTop: '2026 PaoPao',
        copyrightLeft: '',
        copyrightLeftLink: '',
        copyrightRight: 'Github',
        copyrightRightLink: 'https://github.com/rocboss/paopao-ce',
        trustedExternalDomains: ['github.com'] as string[],
    });

    function loadDefaultSiteProfile() {
        profile.value.enableTrendsBar =
            import.meta.env.VITE_ENABLE_TRENDS_BAR.toLowerCase() === 'true';

        profile.value.allowTweetAttachment =
            import.meta.env.VITE_ALLOW_TWEET_ATTACHMENT.toLowerCase() === 'true';

        profile.value.allowTweetVideo =
            import.meta.env.VITE_ALLOW_TWEET_VIDEO.toLowerCase() === 'true';

        profile.value.allowUserRegister =
            import.meta.env.VITE_ALLOW_USER_REGISTER.toLowerCase() === 'true';

        profile.value.allowPhoneBind =
            import.meta.env.VITE_ALLOW_PHONE_BIND.toLowerCase() === 'true';

        profile.value.defaultTweetMaxLength = Number(
            import.meta.env.VITE_DEFAULT_TWEET_MAX_LENGTH,
        );

        profile.value.tweetWebEllipsisSize = Number(
            import.meta.env.VITE_TWEET_WEB_ELLIPSIS_SIZE,
        );

        profile.value.tweetMobileEllipsisSize = Number(
            import.meta.env.VITE_TWEET_MOBILE_ELLIPSIS_SIZE,
        );

        profile.value.defaultTweetVisibility =
            import.meta.env.VITE_DEFAULT_TWEET_VISIBILITY.toLowerCase();

        profile.value.defaultMsgLoopInterval = Number(
            import.meta.env.VITE_DEFAULT_MSG_LOOP_INTERVAL,
        );

        profile.value.copyrightTop = import.meta.env.VITE_COPYRIGHT_TOP;

        profile.value.copyrightLeft = import.meta.env.VITE_COPYRIGHT_LEFT;

        profile.value.copyrightLeftLink = import.meta.env.VITE_COPYRIGHT_LEFT_LINK;

        profile.value.copyrightRight = import.meta.env.VITE_COPYRIGHT_RIGHT;
        profile.value.copyrightRightLink = import.meta.env.VITE_COPYRIGHT_RIGHT_LINK;
    }

    function updateCapabilities(data: Partial<NetReq.SiteProfile>) {
        if ('write_captcha' in data) profile.value.writeCaptcha = data.write_captcha ?? undefined;
        profile.value.passkeyAvailable = data.passkey_available ?? profile.value.passkeyAvailable;
        profile.value.totpAvailable = data.totp_available ?? profile.value.totpAvailable;
        profile.value.githubOAuthAvailable = data.github_oauth_available ?? profile.value.githubOAuthAvailable;
        profile.value.codebergOAuthAvailable = data.codeberg_oauth_available ?? false;
        profile.value.ircLoginConfigured = data.irc_login_configured ?? false;
        profile.value.ircLoginAvailable = data.irc_login_available ?? false;
        profile.value.coursesEnabled = data.courses_enabled ?? profile.value.coursesEnabled;
        profile.value.projectsEnabled = data.projects_enabled ?? profile.value.projectsEnabled;
        profile.value.accountVerifyMode = data.account_verify_mode ?? profile.value.accountVerifyMode;
        profile.value.contactVerificationAvailable = data.contact_verification_available ?? profile.value.contactVerificationAvailable;
        profile.value.phoneVerificationAvailable = data.phone_verification_available
            ?? (profile.value.accountVerifyMode === 'phone'
                ? profile.value.contactVerificationAvailable && (data.allow_phone_bind ?? profile.value.allowPhoneBind)
                : undefined);
        profile.value.passwordRecoveryAvailable = data.password_recovery_available === true;
        if (Array.isArray(data.trusted_external_domains)) {
            profile.value.trustedExternalDomains = data.trusted_external_domains.filter(
                (domain): domain is string => typeof domain === 'string',
            );
        }
        if (data.upload_limits) {
            for (const key of Object.keys(uploadHardLimits) as (keyof typeof uploadHardLimits)[]) {
                const value = data.upload_limits[key];
                if (Number.isSafeInteger(value) && value > 0) profile.value.uploadLimits[key] = Math.min(value, uploadHardLimits[key]);
            }
        }
    }

    function updateSiteProfile(data: Partial<NetReq.SiteProfile>) {
        updateCapabilities(data);
        profile.value.enableTrendsBar = data.enable_trends_bar ?? profile.value.enableTrendsBar;

        profile.value.allowTweetAttachment =
            data.allow_tweet_attachment ?? profile.value.allowTweetAttachment;

        profile.value.allowTweetVideo = data.allow_tweet_video ?? profile.value.allowTweetVideo;

        profile.value.allowUserRegister =
            data.allow_user_register ?? profile.value.allowUserRegister;

        profile.value.allowPhoneBind = data.allow_phone_bind ?? profile.value.allowPhoneBind;

        profile.value.defaultTweetMaxLength =
            data.default_tweet_max_length ?? profile.value.defaultTweetMaxLength;

        profile.value.tweetWebEllipsisSize =
            data.tweet_web_ellipsis_size ?? profile.value.tweetWebEllipsisSize;

        profile.value.tweetMobileEllipsisSize =
            data.tweet_mobile_ellipsis_size ?? profile.value.tweetMobileEllipsisSize;

        profile.value.defaultTweetVisibility =
            data.default_tweet_visibility ?? profile.value.defaultTweetVisibility;

        profile.value.defaultMsgLoopInterval =
            data.default_msg_loop_interval ?? profile.value.defaultMsgLoopInterval;

        profile.value.copyrightTop = data.copyright_top ?? profile.value.copyrightTop;
        profile.value.copyrightLeft = data.copyright_left ?? profile.value.copyrightLeft;

        profile.value.copyrightLeftLink = data.copyright_left_link ?? profile.value.copyrightLeftLink;

        profile.value.copyrightRight = data.copyright_right ?? profile.value.copyrightRight;
        profile.value.copyrightRightLink =
            data.copyright_right_link ?? profile.value.copyrightRightLink;
    }

    let profileLoaded = false;
    let pending: Promise<void> | undefined;
    async function loadSiteProfile(refresh = false) {
        if (profileLoaded && !refresh) return;
        if (pending) return pending;
        if (!profileLoaded) loadDefaultSiteProfile();
        pending = getSiteProfile().then((data) => {
            if (import.meta.env.VITE_USE_WEB_PROFILE?.toLowerCase() === 'true') {
                updateSiteProfile(data);
            } else {
                updateCapabilities(data);
            }
            profileLoaded = true;
        }).finally(() => { pending = undefined; });
        return pending;
    }

    return {
        profile,
        loadDefaultSiteProfile, updateSiteProfile, loadSiteProfile,
    }

});
