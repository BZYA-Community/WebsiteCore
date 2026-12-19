import { words as w, type Pair } from '../store';

import type { Question, Quiz, Template } from './config';
function q(
  prompt: Pair,
  options: Pair[],
  answer: number,
  explanation: Pair,
): Question {
  return { prompt, options, answer, explanation };
}
const bank: Record<number, Question[]> = {
  1: [
    q(
      w(
        '天黑和有人经过的权重是 0.6 和 0.5。两项都为 1 时，加权和是多少？',
        'Darkness and motion have weights 0.6 and 0.5. What is their sum when both inputs are 1?',
      ),
      [w('0.3', '0.3'), w('1.1', '1.1'), w('0.55', '0.55')],
      1,
      w(
        '把两个信号分别乘以权重再相加，得到 0.6 + 0.5 = 1.1。',
        'Multiply each input by its weight, then add. 0.6 + 0.5 = 1.1.',
      ),
    ),
    q(
      w(
        '阈值为 1.0 时，哪种情况会亮灯？',
        'With a threshold of 1.0, when will the lamp switch on?',
      ),
      [
        w('天黑，且有人经过', 'Dark with motion'),
        w('只有天黑', 'Dark only'),
        w('只有人经过', 'Motion only'),
      ],
      0,
      w(
        '单个信号都低于 1.0，两个同时出现才能达到阈值。',
        'Neither input alone reaches 1.0. Together they do.',
      ),
    ),
    q(
      w(
        '如果把阈值降到 0.55，新增的亮灯情况是什么？',
        'If the threshold falls to 0.55, which additional case lights the lamp?',
      ),
      [
        w('白天且无人经过', 'Daylight without motion'),
        w('白天且有人经过', 'Daylight with motion'),
        w('天黑且无人经过', 'Dark without motion'),
      ],
      2,
      w(
        '黑暗权重 0.6 高于新阈值，行人权重 0.5 仍低于它。',
        'Darkness scores 0.6, above the new threshold. Motion alone scores only 0.5.',
      ),
    ),
  ],
  2: [
    q(
      w(
        '机械臂的目标角是 90°，传感器读数 60°，误差是多少？',
        'The arm target is 90° and the sensor reads 60°. What is the error?',
      ),
      [w('30°', '30°'), w('60°', '60°'), w('150°', '150°')],
      0,
      w('用目标角减去当前角。', 'Subtract the current angle from the target.'),
    ),
    q(
      w(
        '每步移动剩余距离的一半，下一步前要做什么？',
        'If each move halves the remaining distance, what should happen before the next move?',
      ),
      [
        w('重复上一次的角度', 'Repeat the last angle'),
        w('读取位置并计算新误差', 'Measure position and update the error'),
        w('把传感器关掉', 'Turn off the sensor'),
      ],
      1,
      w(
        '反馈控制每一步都要重新测量。',
        'Feedback control needs a new measurement each step.',
      ),
    ),
  ],
  3: [
    q(
      w(
        '为了让课程助手只回答本周安排，应先做什么？',
        'What helps the assistant answer using this week’s schedule?',
      ),
      [
        w('删除日期', 'Remove dates'),
        w('总是用第一条', 'Use the first result'),
        w('保留周次并检索对应片段', 'Retain dates and retrieve the right week'),
      ],
      2,
      w(
        '日期和标题能帮助检索定位到正确材料。',
        'Dates and titles help retrieve the right passages.',
      ),
    ),
    q(
      w(
        '检索结果没有相关证据时，助手应怎么做？',
        'What if the retrieved passages contain no relevant evidence?',
      ),
      [
        w('说明依据不足', 'Say the evidence is insufficient'),
        w('编一个出处', 'Invent a source'),
        w('引用无关段落', 'Cite an unrelated passage'),
      ],
      0,
      w('可核验的回答需要依据。', 'A verifiable answer needs evidence.'),
    ),
  ],
  4: [
    q(
      w(
        '要理解「拿那个杯子」，哪两种信息适合一起使用？',
        'Which signals help interpret “pick up that cup”?',
      ),
      [
        w('电量和时间', 'Battery and time'),
        w('语言和手指方向', 'Speech and pointing direction'),
        w('价格和重量', 'Cost and weight'),
      ],
      1,
      w('把语言与视觉线索对齐才能缩小范围。', 'Align speech with visual cues.'),
    ),
    q(
      w(
        '两个候选物体都符合要求时，先做什么？',
        'Two objects still match. What comes first?',
      ),
      [
        w('同时抓取', 'Grab both'),
        w('随机选择', 'Pick randomly'),
        w('询问用户确认', 'Ask for clarification'),
      ],
      2,
      w('先消除歧义再执行动作。', 'Resolve ambiguity before acting.'),
    ),
  ],
  5: [
    q(
      w(
        '只有一个周末，鸟鸣识别项目最好先验证什么？',
        'What should a weekend birdsong project test first?',
      ),
      [
        w('能否区分三种常见鸟叫', 'Can it recognize three common calls?'),
        w('完整的社交系统', 'A social network'),
        w('全球鸟类地图', 'A global bird map'),
      ],
      0,
      w(
        '先验证最关键的识别步骤。',
        'Validate the essential recognition task first.',
      ),
    ),
    q(
      w(
        '怎样检验原型能否用于新场景？',
        'How can you check the prototype in a new setting?',
      ),
      [
        w('反复播放训练片段', 'Replay training audio'),
        w('用新录音试用并记录失败', 'Use new recordings and log failures'),
        w('只看界面', 'Review only the layout'),
      ],
      1,
      w('新样例能暴露原型的问题。', 'Fresh examples reveal weaknesses.'),
    ),
  ],
  6: [
    q(
      w(
        '五分钟路演的开场应该让听众了解什么？',
        'What should the opening of a five-minute demo explain?',
      ),
      [
        w('所有依赖版本', 'All dependency versions'),
        w('谁遇到了什么问题', 'Who has what problem'),
        w('每一行代码', 'Every line of code'),
      ],
      1,
      w(
        '具体场景帮助听众理解项目的用途。',
        'A concrete situation explains why the work matters.',
      ),
    ),
    q(
      w('怎样让结论更可信？', 'What makes the conclusion more credible?'),
      [
        w('回避失败', 'Omit failures'),
        w('只讲目标', 'Talk only about goals'),
        w(
          '说明测试范围、结果和限制',
          'Describe tests, results and limitations',
        ),
      ],
      2,
      w(
        '用证据说明已经验证了什么。',
        'Evidence makes the scope of validation clear.',
      ),
    ),
  ],
};
export function defaultQuiz(id: number): Quiz {
  const questions = bank[id] || [];
  return {
    enabled: !!questions.length,
    questions,
    threshold: 60,
    version: 'v1',
    points: 30,
  };
}
export function defaultTemplate(id: number): Template {
  return {
    enabled: [1, 3, 5].includes(id),
    title: w('课程结业证书', 'Certificate of Completion'),
    issuer: w('星屿 · Starisle', 'Starisle'),
    message: w(
      '已完成以下课程的全部学习要求',
      'has completed all requirements for',
    ),
    accent: 'navy',
  };
}
export const newQuestion = (): Question =>
  q(w('', ''), [w('', ''), w('', '')], 0, w('', ''));
