declare namespace NetReq {

  type AuthUserInfo = Item.UserInfo;

  interface AuthUpdateUserPassword {}

  interface ReadAllMessageResp {}

  interface UserBindUserPhone {}

  type PostGetPost = Item.PostProps;

  interface PostGetPosts {
    /** 帖子列表 */
    list: Item.PostProps[];
    /** 页码信息 */
    pager: Item.PagerProps;
  }

  interface PostLockPost {
    /** 锁定状态：0为未锁定，1为锁定 */
    lock_status: 0 | 1;
  }

  interface PostStickPost {
    /** 置顶状态：0为未置顶，1为置顶 */
    top_status: 0 | 1;
  }

  interface PostHighlightPost {
    /** 置顶状态：0为未亮点，1为亮点 */
    highlight_status: 0 | 1;
  }

  interface PostVisibilityPost {
    /** 可见性：0为公开，1为私密，2为好友可见 */
    visibility_status: import('@/utils/IEnum').VisibilityEnum;
  }

  interface PostGetPostStar {
    status: boolean;
  }

  interface PostPostStar {
    status: boolean;
  }

  interface PostGetPostCollection {
    status: boolean;
  }

  interface PostPostCollection {
    status: boolean;
  }

  interface PostGetTags {
    topics: Item.TagProps[];
    extral_topics?: Item.TagProps[];
  }

  interface PostGetPostComments {
    /** 评论列表 */
    list: Item.CommentProps[];
    /** 页码信息 */
    pager: Item.PagerProps;
  }

  type PostCreatePost = Item.PostProps;

  interface PostDeletePost {}

  interface PostTweetCommentThumbs {}

  interface PostTweetReplyThumbs {}

  type PostCreateComment = Item.CommentProps;

  interface PostDeleteComment {}

  interface PostHighlightComment {
    highlight_status: import('@/utils/IEnum').YesNoEnum;
  }

  type PostCreateCommentReply = Item.ReplyProps;

  interface PostDeleteCommentReply {}

  interface IndexTrendsResp {
    list: Item.IndexTrendsItem[];
    pager: Item.PagerProps;
  }

  interface PostStickTopic {
    /** 置顶状态：0为未置顶，1为置顶 */
    top_status: 0 | 1;
  }

  interface PostPinTopic {
    /** 钉住状态：0为未钉住，1为钉住*/
    pin_status: 0 | 1;
  }

  interface PostFollowTopic {}

  interface PostUnfollowTopic {}

  interface WriteCaptcha {
    region: 'cn' | 'sgp';
    prefix: string;
    post_scene_id?: string;
    comment_scene_id?: string;
    sms_scene_id?: string;
    login_scene_id?: string;
    register_scene_id?: string;
    login_enabled?: boolean;
    register_enabled?: boolean;
    encrypted?: boolean;
  }

  interface SiteProfile {
    write_captcha?: WriteCaptcha | null;
    passkey_available?: boolean;
    totp_available?: boolean;
    github_oauth_available?: boolean;
    codeberg_oauth_available?: boolean;
    irc_login_configured?: boolean;
    irc_login_available?: boolean;
    courses_enabled: boolean;
    projects_enabled: boolean;
    account_verify_mode: 'email' | 'phone';
    contact_verification_available: boolean;
    phone_verification_available?: boolean;
    password_recovery_available?: boolean;
    upload_limits?: { attachment_max_bytes: number; course_attachment_max_bytes: number; course_resource_max_bytes: number; video_input_max_bytes: number };
    enable_trends_bar?: boolean;
    allow_tweet_attachment?: boolean;
    allow_tweet_video?: boolean;
    allow_user_register?: boolean;
    allow_phone_bind?: boolean;
    default_tweet_max_length?: number;
    default_tweet_ellipsis_size?: number;
    tweet_web_ellipsis_size?: number;
    tweet_mobile_ellipsis_size?: number;
    default_tweet_visibility?: string;
    default_msg_loop_interval?: number;
    copyright_top?: string;
    copyright_left?: string;
    copyright_left_link?: string;
    copyright_right?: string;
    copyright_right_link?: string;
    trusted_external_domains?: string[];
  }
}
