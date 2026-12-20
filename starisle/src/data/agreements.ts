import { words as w } from '../store';

export const version = '2026.12';
export const references = [
  [
    '中华人民共和国个人信息保护法',
    'Personal Information Protection Law',
    'https://www.cac.gov.cn/2021-08/20/c_1631050028355286.htm',
  ],
  [
    '未成年人网络保护条例',
    'Regulations on the Protection of Minors in Cyberspace',
    'https://www.cac.gov.cn/2023-10/24/c_1699806932316206.htm',
  ],
  [
    '网络数据安全管理条例',
    'Network Data Security Regulations',
    'https://www.cac.gov.cn/2024-09/30/c_1729384452307680.htm',
  ],
  [
    '促进和规范数据跨境流动规定',
    'Provisions on cross-border data flows',
    'https://www.cac.gov.cn/2024-03/22/c_1712776611775634.htm',
  ],
];

export const policies = [
  {
    id: 'terms',
    name: w('用户协议', 'Terms of use'),
    sections: [
      {
        heading: w('社区行为规范', 'Community conduct'),
        body: w(
          '星屿提供课程学习、项目展示、专栏、活动和社区交流服务。请使用自己有权使用的账号和素材，保护个人信息，尊重他人的署名和隐私。禁止骚扰、冒用身份、抄袭及传播违法内容。',
          'Use your own account, credit other people’s work and share only material you have permission to use. Respect privacy. Harassment, impersonation, plagiarism and unlawful content are prohibited.',
        ),
      },
      {
        heading: w('发布与互动', 'Sharing and feedback'),
        body: w(
          '动态、评论、回复、专栏、项目和论文需经审核后公开。对处理有疑问时，可查看审核反馈并联系管理员。如遇违规内容，请使用举报功能。积分用于站内激励，不可提现，证书仅用于记录课程完成情况。',
          'Posts, comments, replies, articles, projects and papers are reviewed before publication. Check your review feedback or contact an administrator. Report inappropriate content through the report action. Points have no cash value. Certificates record course completion.',
        ),
      },
    ],
  },
  {
    id: 'privacy',
    name: w('隐私说明', 'Privacy notice'),
    sections: [
      {
        heading: w('资料与公开范围', 'Data and visibility'),
        body: w(
          '账号、投稿、私聊、活动报名、学习进度、互动和积分由社区服务保存。草稿和部分偏好保存在当前浏览器。公开的昵称、头像、作品及互动可能被其他人查看。请勿在共用设备上留存敏感内容。',
          'The service stores account information, submissions, messages, registrations, course progress, interactions and points. Drafts and some preferences stay in this browser. Other people may see public profiles and contributions. Avoid storing sensitive content on shared devices.',
        ),
      },
      {
        heading: w('登录与共用设备', 'Sign-in on shared devices'),
        body: w(
          '星屿使用 Cookie 和本地标记在同一浏览器的标签页之间同步登录和退出。勾选「保持登录」后，浏览器可在登录有效期内保留会话。使用共用设备时请取消勾选，用完后主动退出。退出不会删除这台设备上的草稿和笔记。',
          'Starisle uses a cookie and a local marker to sync sign-in and sign-out across tabs. “Keep me signed in” allows the browser to retain the session until it expires. On a shared device, leave this option unchecked and sign out when done. Signing out preserves drafts and notes on the device.',
        ),
      },
      {
        heading: w('内容审核与跨境使用', 'Review and cross-border use'),
        body: w(
          '提交审核的文字、标签、链接及相关素材可能由第三方 AI 审核服务处理，疑难内容和举报可转交人工审核。请勿提交敏感信息、未经许可的个人资料或受限制的跨境数据。外部网站适用其自己的隐私规则。',
          'A third-party AI service may process submitted text, tags, links and related media. Uncertain cases and reports may be reviewed by staff. Do not submit sensitive data, personal information without consent or material subject to transfer restrictions. External sites have their own privacy policies.',
        ),
      },
    ],
  },
  {
    id: 'youth',
    name: w('未成年人保护规则', 'Youth protection'),
    sections: [
      {
        heading: w('未成年人保护', 'Youth protection'),
        body: w(
          '未成年人请与监护人一起阅读社区规则。未满 14 周岁请由监护人陪同，并按要求取得监护人同意。遇到欺凌、索要照片或诱导私下见面等行为，请停止交流，及时举报，并告诉监护人或老师。',
          'Read the community rules with your guardian if you are under 18. Children under 14 need a guardian’s participation and consent. If someone bullies you, asks for photos or suggests a private meeting, stop the conversation, report it and tell a trusted adult.',
        ),
      },
      {
        heading: w('私聊和合作', 'Private messages and teams'),
        body: w(
          '普通成员只能和教师、管理员一对一沟通。加入同一项目不会开启成员之间的私聊。请勿发送学校班级、住址、电话、密码等私人信息。',
          'Members can contact teachers or administrators one to one. Project membership does not enable peer messaging. Do not share school details, addresses, phone numbers or passwords.',
        ),
      },
    ],
  },
];
