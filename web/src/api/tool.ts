import { apiSend } from './client'

export function runJSON(raw: string, mode: string) {
  return apiSend<{ result: string; valid?: boolean }>('/api/tools/json', 'POST', { raw, mode })
}

export function runTimestamp(raw: string, mode: string) {
  return apiSend<{ result: string }>('/api/tools/timestamp', 'POST', { raw, mode })
}

export function runBase64(raw: string, mode: string) {
  return apiSend<{ result: string }>('/api/tools/base64', 'POST', { raw, mode })
}

export function runUUID() {
  return apiSend<{ result: string }>('/api/tools/uuid', 'POST', {})
}

export function runTextStat(raw: string) {
  return apiSend<{ result: string; chars: number; words: number; lines: number; bytes: number }>(
    '/api/tools/textstat',
    'POST',
    { raw },
  )
}

export function runTextCase(raw: string, mode: string) {
  return apiSend<{ result: string }>('/api/tools/textcase', 'POST', { raw, mode })
}

export function runURLCodec(raw: string, mode: string) {
  return apiSend<{ result: string }>('/api/tools/urlcodec', 'POST', { raw, mode })
}

export function runMarkdown(raw: string) {
  return apiSend<{ result: string; html: string }>('/api/tools/markdown', 'POST', { raw })
}

export function runPomodoro(action = 'start') {
  return apiSend<{ result: string; workSec: number; breakSec: number }>('/api/tools/pomodoro', 'POST', {
    action,
  })
}

export function runLottery(raw: string) {
  return apiSend<{ result: string; index: number; total: number }>('/api/tools/lottery', 'POST', { raw })
}

export function runUnitConv(value: number, from: string, to: string, kind: string) {
  return apiSend<{ result: string; value: number }>('/api/tools/unitconv', 'POST', { value, from, to, kind })
}

export function runColor(raw: string, mode = 'all') {
  return apiSend<{ result: string; hex: string; rgb: string; hsl: string }>('/api/tools/color', 'POST', {
    raw,
    mode,
  })
}

export function runQRCode(raw: string) {
  return apiSend<{ result: string; pngBase64: string }>('/api/tools/qrcode', 'POST', { raw })
}

export function runHash(raw: string, algo: string) {
  return apiSend<{ result: string; algo: string }>('/api/tools/hash', 'POST', { raw, algo })
}

export function runPassword(opts: {
  length: number
  upper: boolean
  lower: boolean
  digits: boolean
  symbols: boolean
  excludeAmb: boolean
}) {
  return apiSend<{ result: string }>('/api/tools/password', 'POST', opts)
}

export function runRegex(pattern: string, raw: string, flags = '') {
  return apiSend<{ result: string; count: number; matches: string[][] }>('/api/tools/regex', 'POST', {
    pattern,
    raw,
    flags,
  })
}

export function runDice(count = 1, sides = 6) {
  return apiSend<{ result: string; rolls: number[]; sum: number }>('/api/tools/dice', 'POST', { count, sides })
}

export function runCoin() {
  return apiSend<{ result: string; value: number }>('/api/tools/coin', 'POST', {})
}

export function runPickName(raw: string) {
  return apiSend<{ result: string; index: number; total: number }>('/api/tools/pickname', 'POST', { raw })
}

export function runRPS(choice: string) {
  return apiSend<{ result: string; you: string; cpu: string; outcome: string }>('/api/tools/rps', 'POST', { choice })
}

export function runNumberGuess(body: {
  action: string
  low?: number
  high?: number
  target?: number
  guess?: number
}) {
  return apiSend<{ result: string; target?: number; hint?: string; correct?: boolean; low?: number; high?: number }>(
    '/api/tools/numberguess',
    'POST',
    body,
  )
}

export function runMemory(pairs = 6) {
  return apiSend<{ result: string; cards: string[]; pairs: number }>('/api/tools/memory', 'POST', { pairs })
}

export function runFortune(name = '', date = '') {
  return apiSend<{ result: string; score: number; line: string }>('/api/tools/fortune', 'POST', { name, date })
}

export function runIdiomChain(action: string, previous = '', word = '') {
  return apiSend<{ result: string; word?: string; nextChar?: string; hint?: string; ok?: boolean }>(
    '/api/tools/idiomchain',
    'POST',
    { action, previous, word },
  )
}

export function runBMI(heightCm: number, weightKg: number) {
  return apiSend<{ result: string; bmi: number; level: string }>('/api/tools/bmi', 'POST', { heightCm, weightKg })
}

export function runMortgage(principal: number, annualRate: number, years: number, mode: string) {
  return apiSend<{ result: string; monthly: number; totalInterest: number; totalPay: number }>(
    '/api/tools/mortgage',
    'POST',
    { principal, annualRate, years, mode },
  )
}

export function runCountdown(date: string) {
  return apiSend<{ result: string; days: number }>('/api/tools/countdown', 'POST', { date })
}

export function runAgeZodiac(birthday: string) {
  return apiSend<{ result: string; age: number; zodiac: string; star: string }>('/api/tools/agezodiac', 'POST', {
    birthday,
  })
}

export function runWorldClock(zones = '') {
  return apiSend<{ result: string; items: { zone: string; time: string }[] }>('/api/tools/worldclock', 'POST', {
    zones,
  })
}

export function runTipSplit(bill: number, tipPct: number, people: number) {
  return apiSend<{ result: string; tip: number; total: number; each: number }>('/api/tools/tipsplit', 'POST', {
    bill,
    tipPct,
    people,
  })
}

export function runWater(intervalMin = 45) {
  return apiSend<{ result: string; intervalMin: number; intervalSec: number }>('/api/tools/water', 'POST', {
    intervalMin,
  })
}

export function runKinship(chain: string) {
  return apiSend<{ result: string; title: string; ok: boolean }>('/api/tools/kinship', 'POST', { chain })
}

export function testDB() {
  return apiSend<{ ok: boolean }>('/api/settings/test-db', 'POST', {})
}

export const TOOL_LABEL: Record<string, string> = {
  json: 'JSON',
  timestamp: '时间戳',
  base64: 'Base64',
  uuid: 'UUID',
  textstat: '字数统计',
  textcase: '大小写',
  urlcodec: 'URL 编解码',
  markdown: 'Markdown',
  pomodoro: '番茄钟',
  lottery: '随机抽签',
  unitconv: '单位换算',
  color: '颜色色值',
  qrcode: '二维码',
  hash: '哈希',
  password: '密码生成',
  regex: '正则测试',
  dice: '骰子',
  coin: '抛硬币',
  pickname: '随机点名',
  rps: '石头剪刀布',
  numberguess: '数字猜大小',
  memory: '翻牌配对',
  fortune: '今日运势',
  idiomchain: '成语接龙',
  bmi: 'BMI',
  mortgage: '房贷试算',
  countdown: '倒计日',
  agezodiac: '年龄生肖星座',
  worldclock: '世界时钟',
  tipsplit: '小费分账',
  water: '饮水提醒',
  kinship: '亲戚称呼',
}
