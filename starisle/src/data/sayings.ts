import { words as w } from '../store';

// Offline Hitokoto. IDs are stored with the check-in, so append new lines at the end.
export const sayings = [
  [
    w(
      '知之者不如好之者，好之者不如乐之者。',
      'Knowing is good. Loving what you learn is better. Finding joy in it is best.',
    ),
    w('《论语·雍也》', 'Analects · Yong Ye'),
  ],
  [
    w(
      '纸上得来终觉浅，绝知此事要躬行。',
      'What you read is only the beginning. Try it with your own hands.',
    ),
    w('陆游《冬夜读书示子聿》', 'Lu You'),
  ],
  [
    w(
      '不积跬步，无以至千里。',
      'The longest journeys are made of small steps.',
    ),
    w('荀子《劝学》', 'Xunzi'),
  ],
  [
    w(
      '山重水复疑无路，柳暗花明又一村。',
      'Just as the path seems lost, a village appears beyond the willows.',
    ),
    w('陆游《游山西村》', 'Lu You'),
  ],
  [
    w(
      '千里之行，始于足下。',
      'A journey of a thousand miles starts under your feet.',
    ),
    w('《道德经》', 'Tao Te Ching'),
  ],
  [
    w(
      '海内存知己，天涯若比邻。',
      'With a friend who understands you, even distant shores feel close.',
    ),
    w('王勃《送杜少府之任蜀州》', 'Wang Bo'),
  ],
  [
    w(
      '不识庐山真面目，只缘身在此山中。',
      'I cannot see the whole mountain while I stand within it.',
    ),
    w('苏轼《题西林壁》', 'Su Shi'),
  ],
  [
    w(
      '会当凌绝顶，一览众山小。',
      'One day I will climb to the summit and see how small the peaks below look.',
    ),
    w('杜甫《望岳》', 'Du Fu'),
  ],
  [
    w(
      '问渠那得清如许？为有源头活水来。',
      'What keeps the pond so clear? The fresh water flowing in.',
    ),
    w('朱熹《观书有感》', 'Zhu Xi'),
  ],
  [
    w(
      '三人行，必有我师焉。',
      'Among the people I walk with, there is always someone I can learn from.',
    ),
    w('《论语·述而》', 'Analects · Shu Er'),
  ],
  [
    w('天生我材必有用。', 'There is a place in the world for my talents.'),
    w('李白《将进酒》', 'Li Bai'),
  ],
  [
    w(
      '欲穷千里目，更上一层楼。',
      'To see a thousand miles farther, climb one more floor.',
    ),
    w('王之涣《登鹳雀楼》', 'Wang Zhihuan'),
  ],
  [
    w(
      '知不足，然后能自反也。',
      'Recognizing a gap in knowledge is where reflection begins.',
    ),
    w('《礼记·学记》', 'Book of Rites'),
  ],
  [
    w(
      '长风破浪会有时，直挂云帆济沧海。',
      'The wind will rise. I will raise my sails and cross the sea.',
    ),
    w('李白《行路难》', 'Li Bai'),
  ],
  [
    w(
      '学而时习之，不亦说乎？',
      'Is there any joy like putting a new lesson into practice?',
    ),
    w('《论语·学而》', 'Analects · Xue Er'),
  ],
  [
    w(
      '苟日新，日日新，又日新。',
      'Renew yourself today, tomorrow and each day after.',
    ),
    w('《大学》', 'The Great Learning'),
  ],
] as const;

export function sayingIndex(day: string) {
  // A calendar index prevents refreshing, DST changes or language switches from rerolling the line.
  return Math.floor(Date.parse(day + 'T00:00:00Z') / 86400000) % sayings.length;
}
