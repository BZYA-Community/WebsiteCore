<script setup lang="ts">
import { onMounted, onBeforeUnmount, ref } from 'vue'
import { t, state, words as w, download, prefersReducedMotion } from '../state'
import HeroHeading from '../components/HeroHeading.vue'
import RollText from '../components/RollText.vue'
import Sky from '../components/Sky.vue'
import Showcase from '../components/Showcase.vue'
const paused = ref(false)
const main = ref<HTMLElement>()
const academy = 'https://www.bza.edu.cn/about/'
const junior = 'https://www.bza.edu.cn/detail/lcyemfqp268i15vg4n8526g4qaif33hw'
const winter = 'https://www.bza.edu.cn/detail/x4w2tqlqzghw25r85eazwgcw750a29eo'
const contact = 'https://www.bza.edu.cn/contact-us'
const description = w(
  '星屿是面向全球少年的 AI 社区。在这里，学生可以跟着课程学习，在讨论区提问，和同伴一起做项目。每个项目都能留下代码、论文与开发日志，供下一位同学参考。',
  'Starisle is a global AI community for young people. Students take courses, discuss questions and work on projects together. Shared code, papers and project journals give the next student a place to start.',
)
const institutions = [
  {
    title: w('北京中关村学院', 'Beijing Zhongguancun Academy'),
    summary: w(
      '由教育部和北京市共建，聚焦人工智能与交叉学科。学院以科研项目组织培养，让学生在研究中与高校和产业团队合作。',
      'Established by China’s Ministry of Education and the Beijing municipal government, the academy brings universities and industry together around research projects in AI and related fields.',
    ),
    href: academy,
    link: w('学院简介', 'Academy overview'),
  },
  {
    title: w('北京少年人工智能学院（海淀）', 'Beijing Youth AI Academy (Haidian)'),
    summary: w(
      '由北京中关村学院与海淀区教委合作成立。通过体验营、实战工作坊和研究项目，中学生有机会在实践中探索自己关心的问题。',
      'A collaboration between Beijing Zhongguancun Academy and Haidian’s education commission. Students explore questions of their own through camps, workshops and research projects.',
    ),
    href: junior,
    link: w('了解少年 AI 体验营', 'Explore the youth camp'),
  },
]
const news = [
  {
    date: '2026-02-13',
    title: w(
      'AI 少年营里，学生用三周时间挑战九个科研项目',
      'Nine research projects in three weeks at the winter AI camp',
    ),
    href: winter,
  },
  {
    date: '2025-08-12',
    title: w(
      '北京 23 所学校的 152 名学生参加少年 AI 体验营',
      '152 students from 23 Beijing schools join the first youth AI camp',
    ),
    href: junior,
  },
]
const connections = [
  {
    id: 'enterprise',
    icon: 'buildings',
    title: w('企业合作', 'Companies'),
    summary: w(
      '开放一个真实的技术问题，提供模型调用额度，或请工程师与学生一起评审原型。',
      'Share a technical challenge, contribute API credits or invite engineers to review student prototypes.',
    ),
    cta: w('洽谈企业合作', 'Discuss a company partnership'),
  },
  {
    id: 'schools',
    icon: 'graduation-cap',
    title: w('学校合作', 'Schools'),
    summary: w(
      '为社团选一门入门课，和教师共建实践项目，或组织一次跨校的作品展示。',
      'Choose a course for a school club, develop a project with teachers or organize a showcase across schools.',
    ),
    cta: w('洽谈学校合作', 'Discuss a school partnership'),
  },
]
const resources = [
  { path: '/courses', name: w('课程', 'Courses') },
  { path: '/projects', name: w('项目', 'Projects') },
  { path: '/programs', name: w('活动', 'Programs') },
  { path: '/columns', name: w('专栏', 'Stories') },
]
function pressKit() {
  const sections = [
    'Starisle · 星屿',
    t(description),
    ...institutions.map((x) => [t(x.title), t(x.summary), x.href].join('\n')),
    t('学院公开报道', 'Public announcements'),
    ...news.map((x) => [x.date + '  ' + t(x.title), x.href].join('\n')),
    t('北京中关村学院联系页面', 'Beijing Zhongguancun Academy contact page') + '\n' + contact,
  ]
  download('Starisle-' + state.lang + '.txt', sections.join('\n\n'))
}
const reveal = new IntersectionObserver(
  (entries) => {
    for (const e of entries)
      if (e.isIntersecting) {
        e.target.classList.add('shown')
        reveal.unobserve(e.target)
      }
  },
  { rootMargin: '0px 0px 70px', threshold: 0.04 },
)
onMounted(() => {
  if (!prefersReducedMotion())
    main.value?.querySelectorAll('.public-section,.contact-line').forEach((el) => {
      el.classList.add('reveal')
      reveal.observe(el)
    })
})
onBeforeUnmount(() => reveal.disconnect())
</script>
<template>
  <div ref="main" class="landing" :class="{ paused: paused || !state.motion }">
    <div class="night-sky">
      <header class="hero">
        <Sky :paused="paused || !state.motion" />
        <div class="sky-text">
          <div class="mission">
            {{ t('面向全球少年的 AI 社区', 'A global AI community for young people') }}
          </div>
          <HeroHeading :paused="paused || !state.motion" />
          <p>
            {{
              t(
                '从第一节 AI 课到第一次公开展示，在星屿找到课程、工具和队友。',
                'Find courses, tools and teammates to go from a first lesson to a public demo.',
              )
            }}
          </p>
        </div>
        <button
          v-if="state.motion"
          class="pause-sky icon-btn"
          :aria-label="paused ? t('播放动效', 'Play motion') : t('暂停动效', 'Pause motion')"
          :aria-pressed="paused"
          @click="paused = !paused"
        >
          <Icon :name="paused ? 'play-fill' : 'pause-fill'" />
        </button>
      </header>
      <Showcase :paused="paused || !state.motion" />
    </div>
    <div class="inside">
      <section class="public-section intro" id="about">
        <div>
          <span class="kicker">{{ t('关于星屿', 'About Starisle') }}</span>
          <h2>{{ t('一个想法，可以被很多人接着做。', 'One idea can become a shared project.') }}</h2>
        </div>
        <div>
          <p>{{ t(description) }}</p>
          <nav class="resource-strip" :aria-label="t('社区资源', 'Community resources')">
            <router-link v-for="(x, i) of resources" :key="x.path" :style="{ '--index': i }" :to="x.path"
              ><RollText :text="t(x.name)" /><Icon name="arrow-up-right"
            /></router-link>
          </nav>
        </div>
      </section>
      <section id="academies" class="public-section academies">
        <h2>{{ t('学院介绍', 'Academies') }}</h2>
        <article v-for="(school, i) of institutions" :key="school.href" :style="{ '--index': i }">
          <div class="school-heading">
            <h3>{{ t(school.title) }}</h3>
            <img v-if="i === 0" src="../brand/bza.png" class="school-logo bza" alt="" loading="lazy" />
            <img
              v-else
              src="../brand/youth-ai-haidian.png"
              class="school-logo haidian"
              alt=""
              loading="lazy"
            />
          </div>
          <div>
            <p>{{ t(school.summary) }}</p>
            <a :href="school.href" class="text-link" target="_blank" rel="noopener noreferrer"
              >{{ t(school.link) }} <Icon name="arrow-up-right"
            /></a>
          </div>
        </article>
      </section>

    </div>
    <section class="public-section partners">
      <div class="inside">
        <span class="kicker">{{ t('合作', 'Partnerships') }}</span>
        <h2>{{ t('给少年一个解决真实问题的机会。', 'Bring real questions into the classroom.') }}</h2>
        <div class="partner-types">
          <article v-for="(x, i) of connections" :key="x.id" :style="{ '--index': i }" :id="x.id">
            <Icon :name="x.icon" />
            <h3>{{ t(x.title) }}</h3>
            <p>{{ t(x.summary) }}</p>
            <router-link to="/#contact" class="text-link"
              >{{ t(x.cta) }} <Icon name="arrow-right"
            /></router-link>
          </article>
        </div>
      </div>
    </section>
    <section class="public-section inside press" id="media">
      <div>
        <h2>{{ t('媒体中心', 'Press') }}</h2>
        <p>
          {{
            t(
              '下载社区介绍、学院资料及报道原文链接。',
              'Download an overview of Starisle and the academies with links to source material.',
            )
          }}
        </p>
        <button class="btn border" @click="pressKit">
          <Icon name="download-simple" />{{ t('下载媒体资料', 'Download press brief') }}
        </button>
      </div>
      <div>
        <a
          v-for="(x, i) of news"
          :key="x.href"
          :style="{ '--index': i }"
          :href="x.href"
          target="_blank"
          rel="noopener noreferrer"
        >
          <small>{{ t('北京中关村学院', 'Beijing Zhongguancun Academy') }}　·　{{ x.date }}</small>
          <strong>{{ t(x.title) }}<Icon name="arrow-up-right" /></strong>
        </a>
      </div>
    </section>
    <footer class="public-footer" id="contact">
      <div class="inside">
        <section class="contact-line">
          <div>
            <h2>{{ t('联系我们', 'Contact') }}</h2>
            <p>
              {{
                t(
                  '合作意向和媒体采访需求，可通过北京中关村学院官网留言。',
                  'For partnerships and press enquiries, leave a message through the academy’s website.',
                )
              }}
            </p>
          </div>
          <a class="btn" :href="contact" target="_blank" rel="noopener noreferrer"
            >{{ t('前往学院联系页面', 'Contact the academy') }} <Icon name="arrow-up-right"
          /></a>
        </section>
        <div class="footer-line">
          <Brand />
          <router-link to="/#about">{{ t('关于星屿', 'About') }}</router-link>
          <router-link to="/#academies">{{ t('学院介绍', 'Academies') }}</router-link>
          <router-link to="/#media">{{ t('媒体中心', 'Press') }}</router-link>
          <router-link to="/agreement">{{ t('用户协议', 'Terms') }}</router-link>
          <router-link to="/agreement?tab=privacy">{{ t('隐私说明', 'Privacy') }}</router-link>
          <router-link to="/agreement?tab=youth">{{ t('未成年人保护', 'Youth protection') }}</router-link>
          <router-link to="/">{{ t('回到顶部', 'Back to top') }} <Icon name="arrow-up" /></router-link>
        </div>
      </div>
    </footer>
  </div>
</template>
<style>
.landing {
  --deep: #0a1422;
  --navy: #142738;
  --gutter: clamp(66px, 7.7vw, 120px);
  text-wrap: pretty;
}
.landing.enter {
  animation: appear 0.46s var(--ease-out);
}
.night-sky {
  position: relative;
  background: radial-gradient(ellipse 70% 20% at 50% 82%, #20334b67, transparent), var(--deep);
  color: white;
  padding-bottom: clamp(70px, 13vh, 144px);
}
.hero {
  position: relative;
  isolation: isolate;
  padding: clamp(65px, 8.8svh, 118px) 24px clamp(110px, 15.4svh, 176px);
  text-align: center;
}
.sky-text {
  position: relative;
  margin: 0 auto;
  z-index: 1;
  max-width: 1050px;
}
.sky-text > * {
  animation: sky-rise 1.12s var(--ease-out) both;
}
.mission {
  font-size: 15px;
  color: #d5e3f4;
  font-weight: 510;
  letter-spacing: 0.095em;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 18px;
}
.mission:before,
.mission:after {
  content: '';
  height: 1px;
  width: 49px;
  background: linear-gradient(90deg, transparent, #d5e3f496);
}
.mission:after {
  background: linear-gradient(90deg, #d5e3f496, transparent);
}
.sky-text h1 {
  font-size: clamp(55px, 5.9vw, 89px);
  line-height: 1.17;
  letter-spacing: -0.048em;
  margin: 24px 0;
  font-weight: 715;
  animation-delay: 0.06s;
}
.sky-text h1 em {
  font-style: normal;
  color: #e1eeff;
  background: linear-gradient(102deg, #d6e6ff, #f7faff 63%, #ffdeaf);
  background-clip: text;
  -webkit-text-fill-color: transparent;
}
.sky-text p {
  font-size: clamp(16px, 1.36vw, 21px);
  color: #d5e1f1;
  line-height: 1.75;
  animation-delay: 0.14s;
  text-wrap: balance;
}
@keyframes sky-rise {
  from {
    opacity: 0;
    translate: 0 22px;
    filter: blur(6px);
  }
  to {
    opacity: 1;
    translate: 0 0;
    filter: none;
  }
}
.pause-sky {
  position: absolute;
  z-index: 2;
  bottom: 42px;
  right: 4.5%;
  color: white;
  border: 1px solid #ffffff63;
  background: #0f203450;
  padding: 0;
  min-width: 34px;
  min-height: 34px;
  font-size: 12px;
}
.pause-sky:hover {
  background: #0f2034;
}
.landing.paused .night-sky *,
.landing.paused .night-sky *::after,
.landing.paused .night-sky *::before {
  animation-play-state: paused !important;
}
.landing.paused .sky-text > *,
.landing.paused .sky .orbit i:after,
.landing.paused .feature-view {
  animation: none !important;
}
.landing .inside {
  width: min(87%, 1150px);
  margin-inline: auto;
}
.landing .public-section.reveal {
  opacity: 0;
  transform: translateY(32px);
  transition:
    opacity 0.85s,
    transform 1s var(--ease-out);
}
.landing .public-section.reveal.shown,
.landing .public-section:focus-within,
.landing.paused .public-section.reveal {
  opacity: 1;
  transform: none;
}
.landing .public-section h2,
.contact-line h2 {
  font-size: clamp(31px, 3.3vw, 53px);
  font-weight: 660;
  line-height: 1.26;
  letter-spacing: -0.045em;
  text-wrap: balance;
}
.landing .public-section h3 {
  font-size: clamp(21px, 2vw, 31px);
  font-weight: 635;
  line-height: 1.4;
  letter-spacing: -0.035em;
}
.landing .public-section p,
.contact-line p {
  font-size: clamp(16px, 1.28vw, 19px);
  color: #515d6d;
  line-height: 1.94;
}
.landing .public-section .text-link,
.resource-strip a {
  color: #345a7f;
  font-weight: 570;
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 16px;
}
.landing .public-section .text-link {
  margin-top: 20px;
}
.landing .kicker {
  display: block;
  color: #3e607e;
  letter-spacing: 0.065em;
  font-weight: 540;
  font-size: 15px;
  margin-bottom: 21px;
}
.landing .intro,
.academies article,
.press {
  display: grid;
  grid-template-columns: 1fr 1.15fr;
  gap: clamp(40px, 7vw, 100px);
}
.landing .intro,
.partners,
.press {
  padding-block: var(--gutter);
}
.landing .intro {
  border-bottom: 1px solid #d8dfe5;
}
.landing .intro h2 {
  max-width: 11em;
}
.resource-strip {
  display: flex;
  gap: 14px 26px;
  flex-wrap: wrap;
  margin-top: 24px;
}
.resource-strip .icon {
  font-size: 13px;
  color: #607d99;
}
.resource-strip a:hover {
  color: #131f2b;
}
.academies {
  padding: var(--gutter) 0 calc(var(--gutter) - 40px);
}
.school-logo {
  display: block;
  max-width: 100%;
  object-fit: contain;
  object-position: left center;
  margin-top: 19px;
}
.school-logo.bza {
  width: 194px;
  height: 57px;
}
.school-logo.haidian {
  width: 117px;
  height: 117px;
  margin: 12px 0 -12px -6px;
}
@media (max-width: 700px) {
  .school-logo.bza {
    width: 151px;
    height: 43px;
    margin-top: 14px;
  }
  .school-logo.haidian {
    width: 101px;
    height: 101px;
  }
}
.academies h2 {
  margin-bottom: 22px;
}
.academies article {
  padding: 42px 0;
}
.academies article + article {
  border-top: 1px solid var(--edge);
}
.partners {
  background: #f2f5f7;
}
.partner-types {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: clamp(40px, 7vw, 104px);
  margin-top: 58px;
}
.partner-types article {
  border-top: 1px solid #c6d0da;
  padding-top: 32px;
}
.partner-types article > .icon {
  font-size: 30px;
  margin-bottom: 24px;
  color: #345572;
}
.partner-types article p {
  margin: 13px 0;
  max-width: 26em;
}
.press p,
.contact-line p {
  margin: 17px 0 25px;
}
.press .btn {
  font-weight: 555;
  font-size: 15px;
}
.press a {
  display: block;
  padding: 25px 0;
  border-bottom: 1px solid #dce2e8;
}
.press a:first-child {
  padding-top: 0;
}
.press a small {
  display: block;
  color: #5a6574;
  font-size: 14px;
  margin-bottom: 10px;
}
.press a strong {
  display: flex;
  gap: 28px;
  justify-content: space-between;
  align-items: center;
  font-size: clamp(18px, 1.6vw, 24px);
  font-weight: 615;
  letter-spacing: -0.02em;
}
.press a:hover strong {
  color: #395e83;
}
.press a .icon {
  font-size: 17px;
}
.public-footer {
  background: var(--deep);
  color: white;
}
.contact-line,
.footer-line {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 24px 32px;
}
.contact-line {
  padding-block: clamp(60px, 6.5vw, 104px);
}
.contact-line p {
  color: #b9c9dc;
  margin-bottom: 0;
}
.contact-line .btn {
  background: white;
  color: var(--navy);
  min-height: 48px;
  padding: 0 23px;
  font-size: 15px;
}
.footer-line {
  border-top: 1px solid #74859455;
  padding: 35px 0 46px;
  flex-wrap: wrap;
  justify-content: flex-start;
  color: #ccd7e5;
  font-size: 14px;
}
.footer-line .brand {
  color: white;
  margin-right: auto;
}
.footer-line a:hover {
  color: white;
}
.footer-line .icon {
  margin-left: 3px;
}
html[lang='en'] .sky-text h1 {
  line-height: 1.05;
  font-size: clamp(52px, 5.7vw, 90px);
  letter-spacing: -0.065em;
}
html[lang='en'] .sky-text p {
  max-width: 640px;
  margin: auto;
}
html[lang='en'] .mission {
  letter-spacing: 0.025em;
}
html[lang='en'] .landing .public-section p {
  line-height: 1.72;
}
@media (max-height: 785px) and (min-width: 761px) {
  .hero {
    padding: 48px 24px 112px;
  }
  .sky-text h1 {
    font-size: clamp(50px, 5.1vw, 72px);
    margin: 18px 0;
  }
}
@media (max-width: 930px) {
  .landing .inside {
    width: 90%;
  }
  .landing .intro,
  .academies article,
  .press {
    gap: 30px;
    grid-template-columns: 1fr 1.15fr;
  }
  .contact-line {
    align-items: flex-start;
    flex-direction: column;
  }
}
@media (max-width: 760px) {
  .hero {
    padding: 62px 18px 103px;
  }
  .sky-text h1 {
    font-size: clamp(36px, 8.9vw, 57px);
    line-height: 1.24;
    margin: 18px 0;
  }
  html[lang='en'] .sky-text h1 {
    font-size: clamp(30px, 7.8vw, 52px);
  }
  .sky-text p {
    max-width: 26em;
    margin: auto;
    font-size: 15px;
  }
  .mission {
    gap: 11px;
    font-size: 13px;
  }
  .mission:before,
  .mission:after {
    width: 27px;
  }
  .pause-sky {
    bottom: 24px;
    right: 20px;
  }
  .night-sky {
    padding-bottom: 73px;
  }
  .landing .intro,
  .academies article,
  .press,
  .partner-types {
    grid-template-columns: minmax(0, 1fr);
    gap: 22px;
  }
  .landing .inside {
    width: calc(100% - 44px);
  }
  .landing .intro h2 {
    max-width: none;
  }
  .landing .kicker {
    margin-bottom: 15px;
    font-size: 13px;
  }
  .landing .public-section .text-link,
  .resource-strip a {
    font-size: 14px;
  }
  .landing .public-section .text-link {
    margin-top: 12px;
  }
  .academies {
    padding: 58px 0 22px;
  }
  .academies h2 {
    margin-bottom: 0;
  }
  .academies article {
    gap: 11px;
    padding: 27px 0;
  }
  .partner-types {
    margin-top: 34px;
    gap: 32px;
  }
  .partner-types article {
    padding-top: 25px;
  }
  .partner-types article > .icon {
    font-size: 25px;
    margin-bottom: 13px;
  }
  .partner-types article p {
    margin-bottom: 4px;
  }
  .press {
    gap: 40px;
  }
  .press a small {
    font-size: 12px;
  }
  .landing .public-section p,
  .contact-line p {
    font-size: 15px;
  }
  .footer-line {
    gap: 18px;
    font-size: 13px;
  }
  .footer-line .brand {
    width: 100%;
  }
}
@media (max-width: 419px) {
  .mission {
    letter-spacing: 0.03em;
  }
}
@media (max-width: 360px) {
  .mission:before,
  .mission:after {
    display: none;
  }
}
@media (prefers-reduced-motion: reduce) {
  .pause-sky {
    display: none;
  }
}
.landing.paused .sky .earth,
.landing.paused .sky .chart line:not(.gleam),
.landing.paused .mission:before,
.landing.paused .mission:after,
.landing.paused .first-line span,
.landing.paused .changing-line em {
  animation: none !important;
  transition: none !important;
}
.landing .sky-text h1 .changing-line em {
  background-size: 125% 100%;
  background-image: linear-gradient(107deg, #bcd8ff 0%, #eff6ff 32%, #fff7ea 54%, #ffce92 82%, #fff1d8);
  animation: dawn-text 8s ease-in-out alternate infinite;
}
.landing .mission::after,
.landing .mission::before {
  animation: open-line 1.2s var(--ease-out) 0.32s both;
  transform-origin: right;
}
.public-footer .contact-line > .btn {
  position: relative;
  overflow: hidden;
  isolation: isolate;
}
.public-footer .contact-line > .btn:before {
  content: '';
  position: absolute;
  inset: 0;
  background: linear-gradient(115deg, #ebf4ff, #fee1b8);
  transform: translateX(-105%) skewX(17deg);
  transition: transform 0.54s var(--ease-out);
  z-index: -1;
}
.public-footer .contact-line > .btn:is(:hover, :focus-visible):before {
  transform: none;
}
.landing .mission::after {
  transform-origin: left;
}
@keyframes dawn-text {
  0% {
    background-position: 0 50%;
  }
  100% {
    background-position: 80% 50%;
  }
}
@keyframes open-line {
  from {
    transform: scaleX(0.1);
    opacity: 0;
  }
}
@media (max-width: 395px) {
  html[lang='en'] .landing .sky-text h1 {
    font-size: 7.9vw;
  }
}
@media (prefers-reduced-motion: no-preference) {
  .landing:not(.paused) .reveal.shown :is(.resource-strip a, .partner-types article),
  .landing:not(.paused) .reveal.shown:is(.academies) article,
  .landing:not(.paused) .reveal.shown:is(.press) a,
  .landing:not(.paused) .contact-line.shown > * {
    animation: step-in 0.72s var(--ease-out) both;
    animation-delay: calc(0.1s + var(--index, 0) * 115ms);
  }
  .landing:not(.paused) .reveal.shown :is(h2, .kicker),
  .landing:not(.paused) .contact-line.shown h2 {
    animation: reveal-line 1.05s var(--ease-out) both;
  }
  .landing:not(.paused) .partner-types article,
  .landing:not(.paused) .press a,
  .landing:not(.paused) .academies article {
    position: relative;
  }
  .landing:not(.paused) .partner-types article:after,
  .landing:not(.paused) .press a:after,
  .landing:not(.paused) .academies article + article:after {
    content: '';
    position: absolute;
    height: 1px;
    width: 100%;
    top: -1px;
    left: 0;
    background: #6083aa;
    transform-origin: left;
    transform: scaleX(0);
    transition: transform 0.6s var(--ease-out);
  }
  .landing:not(.paused) .press a:after {
    top: auto;
    bottom: -1px;
  }
  .landing:not(.paused) .partner-types article:is(:hover, :focus-within):after,
  .landing:not(.paused) .academies article:is(:hover, :focus-within):after,
  .landing:not(.paused) .press a:is(:hover, :focus-visible):after {
    transform: scaleX(1);
  }
  .landing:not(.paused) .partner-types article > .icon {
    transition:
      rotate 0.44s var(--spring),
      translate 0.5s var(--ease-out);
  }
  .landing:not(.paused) .partner-types article:is(:hover, :focus-within) > .icon {
    rotate: -8deg;
    translate: 0 -5px;
  }
  .landing:not(.paused) :is(.press, .resource-strip, .public-section) a .icon {
    transition: translate 0.4s var(--spring);
  }
  .landing:not(.paused) :is(.press, .resource-strip, .public-section) a:is(:hover, :focus-visible) .icon {
    translate: 4px -3px;
  }
}
@keyframes step-in {
  from {
    opacity: 0.08;
    translate: 0 22px;
  }
  to {
    opacity: 1;
    translate: 0 0;
  }
}
@keyframes reveal-line {
  from {
    clip-path: inset(0 0 95%);
    transform: translateY(15px);
  }
  to {
    clip-path: inset(-5%);
    transform: translateY(0);
  }
}
</style>
