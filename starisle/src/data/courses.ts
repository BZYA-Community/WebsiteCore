import { connected } from '../service/env';
import { watchedAll } from './playback';
import { computed, shallowReactive, watch } from 'vue';
import { account, state, words as w, type Pair, type Lab } from '../store';

import { defaultQuiz, defaultTemplate } from './quizzes';
import type { Asset, Edition, Quiz } from './config';
import { catalog, type CourseRecord } from './catalog';
import initialGuides from './lesson-notes.json';
export const groups = [
  w('全部课程', 'All courses'),
  w('入门基础', 'Foundations'),
  w('大模型与智能体', 'LLMs & agents'),
  w('项目实战', 'Project skills'),
];
// Supplementary classroom demos live separately from the original outline.
const beginner = w('入门', 'Beginner');
const intermediate = w('进阶', 'Intermediate');
const tutorials = connected
  ? []
  : [
      {
        id: 1,
        level: beginner,
        topic: w('神经网络', 'Neural networks'),
        question: w('一个神经元如何做决定？', 'How does a neuron decide?'),
        example: w(
          '想象你正在设计一盏自动夜灯。光线暗、有人经过，它才应该亮起。怎样把这个判断写成一条规则，让机器也能执行？',
          'Imagine a night light that should turn on only when it is dark and somebody walks past. How would you write that rule for a machine?',
        ),
        video: w(
          '沿着网络追踪一次预测',
          'Trace a prediction through a network',
        ),
        steps: [
          w(
            '输入信号。把「天黑了」和「有人经过」分别记作 1 或 0。两条输入就能描述四种不同的情况。',
            'Encode darkness and motion as two signals, each either 1 or 0. Together they describe four possible situations.',
          ),
          w(
            '计算加权和。让黑暗信号的权重为 0.6，行人信号的权重为 0.5。两个信号都出现时，总分是 1.1。',
            'Use a weight of 0.6 for darkness and 0.5 for motion. If both are present, the weighted sum is 1.1.',
          ),
          w(
            '做出判断。把阈值设为 1.0，只有总分达到它时才亮灯。把许多这样的单元连在一起，就构成了一个简单的神经网络。',
            'Use a threshold of 1.0. The light turns on only if the sum reaches it. Link many units like this to make a simple neural network.',
          ),
        ],
        task: w(
          '把阈值改为 0.55，重新计算四种输入的结果。哪一种情况会导致误亮？',
          'Lower the threshold to 0.55 and calculate all four outputs again. When does the light switch on by mistake?',
        ),
      },
      {
        id: 2,
        level: beginner,
        topic: w('机械控制', 'Motion control'),
        question: w(
          '怎样让机械臂停得恰到好处？',
          'How does a robot arm know when to stop?',
        ),
        example: w(
          '桌面上有一块积木。我们想让夹爪从起点移动到积木上方，既不要冲过头，也不要停得太早。',
          'A block sits on the table. We want the gripper to move above it without overshooting or stopping short.',
        ),
        video: w('从目标位置到反馈控制', 'From a target to feedback control'),
        steps: [
          w(
            '设定目标。把电机需要转到的角度设为 60°，先读出编码器返回的当前角度。',
            'Choose a target of 60°. Read the current angle from the encoder.',
          ),
          w(
            '比较误差。目标角度减去实际角度就是误差。方向由正负号决定，速度可以随误差缩小。',
            'Subtract the measured angle from the target. The sign gives the direction and the magnitude guides the speed.',
          ),
          w(
            '循环反馈。每次移动后重新测量。把误差控制在允许的范围内，就可以停止驱动。',
            'Measure again after each movement. Stop driving once the error falls within the tolerance.',
          ),
        ],
        task: w(
          '从 0° 开始，每次移动剩余角度的一半。记录前五步的角度和误差。',
          'Start at 0° and move half the remaining distance each time. Record the first five positions and errors.',
        ),
      },
      {
        id: 3,
        level: intermediate,
        topic: w('大语言模型', 'Language models'),
        question: w(
          '让模型依据哪些资料回答？',
          'What should ground an answer?',
        ),
        example: w(
          '为社团做一个课程问答助手。课程表每周都变，它需要根据当周的材料来回答，还要能说出答案的出处。',
          'Build a course assistant for a club whose schedule changes weekly. Its answers should refer to the current timetable and identify the source.',
        ),
        video: w(
          '检索增强生成的三个步骤',
          'Three steps in retrieval-augmented generation',
        ),
        steps: [
          w(
            '整理材料。把课程表分成有日期和标题的片段，保留各段所在的原始位置。',
            'Split the schedule into dated, titled passages and retain each original location.',
          ),
          w(
            '检索片段。用问题找到相关材料，优先选择课程名和周次都相符的记录。',
            'Find passages matching the question. Prefer records matching both course name and week.',
          ),
          w(
            '生成回答。把材料与问题一起提供给模型，要求引用来源。没有依据时应明确说明。',
            'Provide the passages alongside the question. Ask for a source and an explicit acknowledgment when evidence is missing.',
          ),
        ],
        task: w(
          '写两条看起来很像但日期不同的记录，再写一个必须指定周次才能回答的问题。',
          'Write two similar records with different dates and a question that requires choosing a week.',
        ),
      },
      {
        id: 4,
        level: intermediate,
        topic: w('具身智能', 'Embodied AI'),
        question: w('机器人能听懂「那个」吗？', 'Which object is “that one”?'),
        example: w(
          '桌上有两个杯子。人会用手指告诉机器人自己想要哪个杯子。怎样让语言和视觉信息指向同一个对象？',
          'There are two cups on a table. A person points to the one they want. How do words and vision agree on the same object?',
        ),
        video: w('把一句话拆解成动作', 'Turning a spoken request into actions'),
        steps: [
          w(
            '感知。先记录每个候选物体的位置和外观特征。',
            'Perceive the scene. Record each candidate object and its location and appearance.',
          ),
          w(
            '对齐。把指代词和指向信息一起考虑，从候选物体中找出符合描述的对象。',
            'Combine the referring expression with the pointing direction to identify the object.',
          ),
          w(
            '确认。当两个候选物体都符合条件时，先提出澄清问题。',
            'If two candidates fit the description, ask a clarifying question before acting.',
          ),
        ],
        task: w(
          '列出两种会造成歧义的指令，为每种情况各写一个澄清问题。',
          'List two ambiguous commands and write a clarification for each.',
        ),
      },
      {
        id: 5,
        level: beginner,
        topic: w('项目设计', 'Project design'),
        question: w('第一版应该做多大？', 'How small can version one be?'),
        example: w(
          '如果只有一个周末来实现校园鸟鸣识别器，先做地图、账号系统还是识别功能？从一个具体的使用场景出发。',
          'You have one weekend for a birdsong identifier. Should you build a map, accounts or recognition first? Start from one concrete situation.',
        ),
        video: w('验证一个最小可行的想法', 'Testing a first prototype'),
        steps: [
          w(
            '明确问题。用户想知道刚刚在校园里听见的是哪一种鸟。',
            'Define the question. A student wants to identify a bird heard on campus.',
          ),
          w(
            '缩小范围。选取三种常见鸟的短音频，先验证识别步骤。',
            'Narrow the scope. Test identification with short clips from three familiar species.',
          ),
          w(
            '收集反馈。请同学用另一段录音试用，记录模型和界面分别出了什么问题。',
            'Have a friend try a fresh recording. Note failures in the model and in the interface separately.',
          ),
        ],
        task: w(
          '给自己的想法写下一个用户、一种输入和一个可检查的输出。',
          'Specify one user, one input and one verifiable output for your idea.',
        ),
      },
      {
        id: 6,
        level: beginner,
        topic: w('路演与表达', 'Presentation'),
        question: w(
          '观众走出会场会记得什么？',
          'What will your audience remember?',
        ),
        example: w(
          '试着只用一句话说清项目改变了谁的生活。把这句话留在心里，再决定哪些内容值得上台展示。',
          'Describe whose life your project changes in one sentence. Keep it in mind as you choose what to show on stage.',
        ),
        video: w('设计路演的节奏', 'Pacing a short demo'),
        steps: [
          w(
            '一分钟讲问题。用一次真实观察开场，让听众知道你为谁做了什么。',
            'Spend one minute on the problem. Start with a real observation and describe who benefits.',
          ),
          w(
            '三分钟做演示。把一次从输入到结果的过程演给大家看，保留出错的案例。',
            'Demonstrate for three minutes. Walk through the input and output and include a failure case.',
          ),
          w(
            '一分钟讲证据。交代测试规模、已知限制和下一步最想验证的问题。',
            'Use the final minute for evidence. Cover the test size, known limitations and the next question.',
          ),
        ],
        task: w(
          '录下 60 秒开场，回听时检查是否说出了用户、场景和具体困难。',
          'Record a one-minute opening. Check whether you named the user, situation and problem.',
        ),
      },
    ];

const names: Record<string, string> = connected
  ? {}
  : { 林知远: 'Zhiyuan Lin', 周屿: 'Yu Zhou', 陈默: 'Mo Chen' };
type Guide = {
  title: string;
  en: string;
  intro: string;
  lessons: {
    title: string;
    en: string;
    intro: string;
    practice: string[] | null;
  }[];
};
const guides: Guide[] = initialGuides;

function courseFrom(row: CourseRecord) {
  const translation = guides.find((g) => g.title === row.title);
  const sample = translation
    ? tutorials.find((t) => t.id === row.id)
    : undefined;
  const title = w(row.title, translation?.en || row.title);
  const lead = w(row.intro, translation?.intro || row.intro);
  const lessons = row.lessons.map((l, i) => {
    const copy = translation?.lessons.find((x) => x.title === l.title);
    const practice = copy?.practice;
    const demo = !!sample && !!copy && !practice;
    return {
      title: w(l.title, copy?.en || l.title),
      text: w(l.intro, copy?.intro || l.intro),
      demo,
      task: demo
        ? sample.task
        : practice
          ? w(practice[0], practice[1])
          : undefined,
      id: demo ? 'read' : 'lesson-' + (i + 1),
    };
  });
  return {
    id: row.id,
    title,
    lead,
    lessons,
    group: row.group_id,
    teacherId: row.teacher.id,
    face: row.teacher.avatar,
    cover: row.cover,
    teacher: w(row.teacher.name, names[row.teacher.name] || row.teacher.name),
    teacherBadge: row.teacher.badge,
    instructorBio: row.teacher_intro,
    level: sample?.level || w(row.group_name, row.group_name),
    topic: sample?.topic || w(row.group_name, row.group_name),
    sample: !!sample,
    question: sample?.question || title,
    example: sample?.example || lead,
    task:
      sample?.task ||
      w('你想用这门课解决什么问题？', 'What would you like to solve?'),
    steps: sample?.steps || [lead],
    video: sample?.video || title,
  };
}

export type Course = ReturnType<typeof courseFrom> & { artwork?: Asset };
export const courses = shallowReactive<Course[]>([]);
watch(
  () =>
    [
      catalog.value.courses,
      Object.values(state.editions).map((d) => d.course),
    ] as const,
  ([rows, editions]) => {
    const active = new Map<number, Course>(
      rows.map((row) => [row.id, courseFrom(row)]),
    );
    for (const course of editions)
      active.set(course.id, {
        ...course,
        teacherId: course.teacherId ?? active.get(course.id)?.teacherId ?? 1,
      });
    courses.splice(
      0,
      courses.length,
      ...[...active.values()].sort((a, b) => a.id - b.id),
    );
  },
  { immediate: true, flush: 'sync' },
);
export type Unit = {
  id: string;
  title: Pair;
  duration: Pair;
  kind: 'read' | 'video' | 'file' | 'lab' | 'quiz';
  asset?: Asset;
  body?: Pair;
  minutes?: number;
  task?: Pair;
  revision?: string;
  module?: string;
  sourceKind?: '' | Unit['kind'];
  uploads?: Asset[];
  checkpoint?: Quiz;
  materials?: {
    attachment_id: number;
    name: string;
    kind: string;
    mime_type: string;
  }[];
  custom?: boolean;
  lab?: Lab;
  lesson?: Course['lessons'][number];
};
export const kinds = {
  quiz: { label: w('测验', 'Quiz'), icon: 'list-checks' },
  read: { label: w('阅读', 'Reading'), icon: 'book-open-text' },
  video: { label: w('视频', 'Video'), icon: 'play-fill' },
  file: { label: w('文件资料', 'Resources'), icon: 'file-text' },
  lab: { label: w('实操', 'Lab'), icon: 'flask' },
};
export function originalUnits(course: Course) {
  const base: Unit[] = [
    {
      id: 'intro',
      title: w('课程导读', 'Course overview'),
      kind: 'read',
      duration: w('1 分钟', '1 min'),
    },
  ];
  if (course.sample)
    base.push({
      id: 'video',
      title: course.video,
      kind: 'video',
      duration: w('演示短片 · 24 秒', 'Demo · 24 sec'),
    });
  course.lessons.forEach((lesson, i) =>
    base.push({
      id: lesson.id,
      title: lesson.title,
      kind: 'read',
      lesson,
      duration: w('第 ' + (i + 1) + ' 节', 'Lesson ' + (i + 1)),
    }),
  );
  base.push({
    id: 'file',
    title: w('课程大纲与练习手册', 'Outline and worksheet'),
    kind: 'file',
    duration: w('2 份资料', '2 files'),
  });
  base.push({
    id: 'review',
    title: w('思考题与课后小结', 'Review and reflection'),
    kind: 'read',
    duration: w('2 分钟', '2 min'),
  });
  for (const lab of state.labs[course.id] || []) {
    base.push({
      id: lab.id,
      title: w(lab.title, lab.title),
      kind: 'lab',
      duration: w(lab.minutes + ' 分钟', lab.minutes + ' min'),
      lab,
    });
  }
  return base;
}

export function quizFor(c: Course) {
  return state.editions[c.id]?.quiz || defaultQuiz(c.sample ? c.id : 0);
}
export function certificateFor(c: Course) {
  return state.editions[c.id]?.template || defaultTemplate(c.sample ? c.id : 0);
}
export function units(c: Course): Unit[] {
  const outline = state.editions[c.id]?.outline || originalUnits(c);
  const quiz = quizFor(c);
  if (!quiz.enabled) return outline;
  const n = quiz.questions.length;
  return [
    ...outline,
    {
      id: 'quiz',
      title: w('结课测验', 'Final quiz'),
      kind: 'quiz',
      duration: w(n + ' 道题', n + (n === 1 ? ' question' : ' questions')),
    },
  ];
}
export function initialCourse(id: number): Edition {
  const empty = w('', '');
  const course: Course = {
    id,
    title: empty,
    lead: empty,
    lessons: [],
    group: 1,
    teacherId: 1,
    face: '',
    cover: '',
    teacher: empty,
    teacherBadge: '',
    instructorBio: '',
    level: beginner,
    topic: w('人工智能', 'AI'),
    sample: false,
    question: empty,
    example: empty,
    task: empty,
    steps: [],
    video: empty,
  };
  return {
    course,
    points: 60,
    outline: [
      {
        id: 'intro',
        title: w('课程导读', 'Course overview'),
        duration: w('1 分钟', '1 min'),
        kind: 'read',
        minutes: 1,
      },
    ],
    quiz: defaultQuiz(0),
    template: defaultTemplate(0),
  };
}
export const clone = <T>(data: T): T => JSON.parse(JSON.stringify(data));
export function editionFor(c: Course): Edition {
  return clone(
    state.editions[c.id] || {
      course: c,
      outline: originalUnits(c),
      points: 60,
      quiz: quizFor(c),
      template: certificateFor(c),
    },
  );
}
export const activityKey = (c: Course, u: Unit) => c.id + '/' + u.id;
export const evidenceKey = (c: Course, u: Unit) =>
  activityKey(c, u) + (u.revision ? '@' + u.revision : '');
export function taskFor(c: Course, u: Unit) {
  if (u.custom) return u.task || (u.kind === 'lab' ? u.body : undefined);
  if (u.lab) return w(u.lab.text, u.lab.text);
  if (u.id === 'review') return c.task;
  return u.lesson?.task;
}
export function scoreFor(c: Course) {
  const latest = account.value.scores[c.id];
  return latest?.version === quizFor(c).version ? latest : undefined;
}
export function fileCount(u: Unit) {
  return u.asset ? 1 : 2;
}
export function canFinish(c: Course, u: Unit) {
  const key = evidenceKey(c, u);
  if (u.kind === 'quiz') return !!scoreFor(c)?.passed;
  if (u.kind === 'video') return watchedAll(key);
  if (u.kind === 'file')
    return Array.from({ length: fileCount(u) }, (_, i) =>
      account.value.downloads.includes(key + '/' + i),
    ).every(Boolean);
  if (u.kind === 'lab' || taskFor(c, u))
    return !!account.value.tasks[key]?.text.trim();
  return true;
}
export function unitDone(c: Course, u: Unit) {
  return u.kind === 'quiz'
    ? canFinish(c, u)
    : account.value.done.includes(evidenceKey(c, u)) && canFinish(c, u);
}
export const started = computed(() =>
  courses.filter((c) => account.value.last[c.id]),
);
export function classroom(c: Course) {
  const last = account.value.last[c.id];
  const parts = units(c);
  return (
    '/learn/' +
    c.id +
    '/' +
    (parts.some((u) => u.id === last) ? last : parts[0].id)
  );
}
export function progress(c: Course) {
  const list = units(c);
  const count = list.filter((u) => unitDone(c, u)).length;
  const total = list.length;
  // Rounding 199 / 200 up to 100 would hide the last required lesson.
  const percent = !total
    ? 0
    : count === total
      ? 100
      : Math.min(99, Math.round((count / total) * 100));
  return { count, total, percent };
}
