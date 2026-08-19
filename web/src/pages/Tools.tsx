import { useEffect, useState } from 'react'
import { useSearchParams } from 'react-router-dom'
import {
  TOOL_LABEL,
  runAgeZodiac,
  runBMI,
  runBase64,
  runCoin,
  runColor,
  runCountdown,
  runDice,
  runFortune,
  runHash,
  runIdiomChain,
  runJSON,
  runKinship,
  runLottery,
  runMarkdown,
  runMemory,
  runMortgage,
  runNumberGuess,
  runPassword,
  runPickName,
  runPomodoro,
  runQRCode,
  runRPS,
  runRegex,
  runTextCase,
  runTextStat,
  runTipSplit,
  runTimestamp,
  runURLCodec,
  runUUID,
  runUnitConv,
  runWater,
  runWorldClock,
} from '../api/tool'
import ThemeSelect from '../components/ThemeSelect'
import CalendarField from '../components/CalendarField'

type GroupKey = 'dev' | 'text' | 'life' | 'convert' | 'fun' | 'daily'
type ToolKey =
  | 'json'
  | 'timestamp'
  | 'base64'
  | 'uuid'
  | 'textstat'
  | 'textcase'
  | 'urlcodec'
  | 'markdown'
  | 'pomodoro'
  | 'lottery'
  | 'unitconv'
  | 'color'
  | 'qrcode'
  | 'hash'
  | 'password'
  | 'regex'
  | 'dice'
  | 'coin'
  | 'pickname'
  | 'rps'
  | 'numberguess'
  | 'memory'
  | 'fortune'
  | 'idiomchain'
  | 'bmi'
  | 'mortgage'
  | 'countdown'
  | 'agezodiac'
  | 'worldclock'
  | 'tipsplit'
  | 'water'
  | 'kinship'

const GROUPS: { key: GroupKey; label: string; tools: ToolKey[] }[] = [
  {
    key: 'fun',
    label: '娱乐',
    tools: ['dice', 'coin', 'pickname', 'rps', 'numberguess', 'memory', 'fortune', 'idiomchain'],
  },
  {
    key: 'daily',
    label: '生活',
    tools: ['bmi', 'mortgage', 'countdown', 'agezodiac', 'worldclock', 'tipsplit', 'water', 'kinship'],
  },
  { key: 'dev', label: '开发', tools: ['json', 'timestamp', 'base64', 'uuid'] },
  { key: 'text', label: '文本', tools: ['textstat', 'textcase', 'urlcodec', 'markdown'] },
  { key: 'life', label: '效率', tools: ['pomodoro', 'lottery', 'unitconv', 'color'] },
  { key: 'convert', label: '转换', tools: ['qrcode', 'hash', 'password', 'regex'] },
]

function groupOf(tool: ToolKey): GroupKey {
  for (const g of GROUPS) {
    if (g.tools.includes(tool)) return g.key
  }
  return 'fun'
}

const RPS_EMOJI: Record<string, string> = { 石头: '✊', 剪刀: '✌️', 布: '🖐️', rock: '✊', paper: '🖐️', scissors: '✌️' }
const ZODIAC_EMOJI: Record<string, string> = {
  鼠: '🐭', 牛: '🐮', 虎: '🐯', 兔: '🐰', 龙: '🐲', 蛇: '🐍',
  马: '🐴', 羊: '🐏', 猴: '🐵', 鸡: '🐔', 狗: '🐶', 猪: '🐷',
}

export default function ToolsPage() {
  const [params, setParams] = useSearchParams()
  const initialTool = (params.get('tool') as ToolKey) || 'dice'
  const [group, setGroup] = useState<GroupKey>(groupOf(initialTool))
  const [tool, setTool] = useState<ToolKey>(
    GROUPS.find((g) => g.key === groupOf(initialTool))?.tools.includes(initialTool) ? initialTool : 'dice',
  )
  const [error, setError] = useState('')

  // shared inputs
  const [jsonIn, setJsonIn] = useState('{"a":1}')
  const [jsonOut, setJsonOut] = useState('')
  const [tsIn, setTsIn] = useState(String(Math.floor(Date.now() / 1000)))
  const [tsOut, setTsOut] = useState('')
  const [b64In, setB64In] = useState('hello')
  const [b64Out, setB64Out] = useState('')
  const [uuidOut, setUuidOut] = useState('')

  const [textIn, setTextIn] = useState('你好 workbench\n第二行')
  const [textOut, setTextOut] = useState('')
  const [mdIn, setMdIn] = useState('# Hello\n\n**bold** and `code`')
  const [mdHtml, setMdHtml] = useState('')

  const [pomoLeft, setPomoLeft] = useState(0)
  const [pomoPhase, setPomoPhase] = useState<'idle' | 'work' | 'break'>('idle')
  const [pomoRunning, setPomoRunning] = useState(false)

  const [lotteryIn, setLotteryIn] = useState('选项A\n选项B\n选项C')
  const [lotteryOut, setLotteryOut] = useState('')

  const [unitKind, setUnitKind] = useState('length')
  const [unitValue, setUnitValue] = useState('1')
  const [unitFrom, setUnitFrom] = useState('m')
  const [unitTo, setUnitTo] = useState('km')
  const [unitOut, setUnitOut] = useState('')

  const [colorIn, setColorIn] = useState('#3b82f6')
  const [colorOut, setColorOut] = useState('')

  const [qrIn, setQrIn] = useState('https://example.com')
  const [qrOut, setQrOut] = useState('')

  const [hashIn, setHashIn] = useState('hello')
  const [hashAlgo, setHashAlgo] = useState('sha256')
  const [hashOut, setHashOut] = useState('')

  const [pwLen, setPwLen] = useState(16)
  const [pwUpper, setPwUpper] = useState(true)
  const [pwLower, setPwLower] = useState(true)
  const [pwDigits, setPwDigits] = useState(true)
  const [pwSymbols, setPwSymbols] = useState(false)
  const [pwAmb, setPwAmb] = useState(true)
  const [pwOut, setPwOut] = useState('')

  const [rePattern, setRePattern] = useState('\\w+')
  const [reRaw, setReRaw] = useState('hello world 123')
  const [reFlags, setReFlags] = useState('i')
  const [reOut, setReOut] = useState('')

  const [diceCount, setDiceCount] = useState(2)
  const [diceSides, setDiceSides] = useState(6)
  const [diceRolls, setDiceRolls] = useState<number[]>([])
  const [diceSum, setDiceSum] = useState(0)
  const [diceSpin, setDiceSpin] = useState(false)
  const [coinSide, setCoinSide] = useState('')
  const [coinFlip, setCoinFlip] = useState(false)
  const [pickIn, setPickIn] = useState('张三\n李四\n王五\n赵六\n钱七')
  const [pickOut, setPickOut] = useState('')
  const [pickSpin, setPickSpin] = useState(false)
  const [pickFlash, setPickFlash] = useState('')
  const [pickNames, setPickNames] = useState<string[]>(['张三', '李四', '王五', '赵六', '钱七'])
  const [rpsYou, setRpsYou] = useState('')
  const [rpsCpu, setRpsCpu] = useState('')
  const [rpsOutcome, setRpsOutcome] = useState('')
  const [rpsPulse, setRpsPulse] = useState(false)
  const [guessTarget, setGuessTarget] = useState<number | null>(null)
  const [guessLow, setGuessLow] = useState(1)
  const [guessHigh, setGuessHigh] = useState(100)
  const [guessVal, setGuessVal] = useState('50')
  const [guessOut, setGuessOut] = useState('')
  const [guessHint, setGuessHint] = useState('')
  const [memCards, setMemCards] = useState<string[]>([])
  const [memFlipped, setMemFlipped] = useState<number[]>([])
  const [memMatched, setMemMatched] = useState<number[]>([])
  const [memLock, setMemLock] = useState(false)
  const [fortuneName, setFortuneName] = useState('')
  const [fortuneScore, setFortuneScore] = useState(0)
  const [fortuneLine, setFortuneLine] = useState('')
  const [fortuneShow, setFortuneShow] = useState(false)
  const [idiomPrev, setIdiomPrev] = useState('')
  const [idiomWord, setIdiomWord] = useState('')
  const [idiomOut, setIdiomOut] = useState('')
  const [idiomHintChar, setIdiomHintChar] = useState('')
  const [idiomChain, setIdiomChain] = useState<string[]>([])

  const [bmiH, setBmiH] = useState('170')
  const [bmiW, setBmiW] = useState('65')
  const [bmiVal, setBmiVal] = useState(0)
  const [bmiLevel, setBmiLevel] = useState('')
  const [mortPrincipal, setMortPrincipal] = useState('1000000')
  const [mortRate, setMortRate] = useState('3.5')
  const [mortYears, setMortYears] = useState('30')
  const [mortMode, setMortMode] = useState('equal_installment')
  const [mortMonthly, setMortMonthly] = useState(0)
  const [mortInterest, setMortInterest] = useState(0)
  const [mortTotal, setMortTotal] = useState(0)
  const [countDate, setCountDate] = useState('2027-01-01')
  const [countDays, setCountDays] = useState<number | null>(null)
  const [countText, setCountText] = useState('')
  const [birthday, setBirthday] = useState('1990-06-15')
  const [ageNum, setAgeNum] = useState(0)
  const [ageZodiac, setAgeZodiac] = useState('')
  const [ageStar, setAgeStar] = useState('')
  const [zones, setZones] = useState('Asia/Shanghai,America/New_York,Europe/London')
  const [clockItems, setClockItems] = useState<{ zone: string; time: string }[]>([])
  const [tipBill, setTipBill] = useState('200')
  const [tipPct, setTipPct] = useState('10')
  const [tipPeople, setTipPeople] = useState('4')
  const [tipTip, setTipTip] = useState(0)
  const [tipTotal, setTipTotal] = useState(0)
  const [tipEach, setTipEach] = useState(0)
  const [waterMin, setWaterMin] = useState(45)
  const [waterLeft, setWaterLeft] = useState(0)
  const [waterTotal, setWaterTotal] = useState(0)
  const [waterRunning, setWaterRunning] = useState(false)
  const [waterOut, setWaterOut] = useState('')
  const [kinChain, setKinChain] = useState('爸爸的姐姐')
  const [kinTitle, setKinTitle] = useState('')
  const [kinText, setKinText] = useState('')
  const [kinOk, setKinOk] = useState(false)

  useEffect(() => {
    if (!pomoRunning || pomoLeft <= 0) return
    const id = window.setInterval(() => {
      setPomoLeft((s) => {
        if (s <= 1) {
          setPomoRunning(false)
          setPomoPhase((p) => (p === 'work' ? 'break' : 'idle'))
          return 0
        }
        return s - 1
      })
    }, 1000)
    return () => window.clearInterval(id)
  }, [pomoRunning, pomoLeft])

  useEffect(() => {
    if (!waterRunning || waterLeft <= 0) return
    const id = window.setInterval(() => {
      setWaterLeft((s) => {
        if (s <= 1) {
          setWaterRunning(false)
          setWaterOut('该喝水了 💧')
          return 0
        }
        return s - 1
      })
    }, 1000)
    return () => window.clearInterval(id)
  }, [waterRunning, waterLeft])

  function flipMemory(i: number) {
    if (memLock || memMatched.includes(i) || memFlipped.includes(i)) return
    const next = [...memFlipped, i]
    setMemFlipped(next)
    if (next.length === 2) {
      const [a, b] = next
      if (memCards[a] === memCards[b]) {
        setMemMatched((m) => [...m, a, b])
        setMemFlipped([])
      } else {
        setMemLock(true)
        window.setTimeout(() => {
          setMemFlipped([])
          setMemLock(false)
        }, 650)
      }
    }
  }
  function selectTool(next: ToolKey) {
    setTool(next)
    setGroup(groupOf(next))
    setError('')
    setParams({ tool: next })
  }

  function selectGroup(g: GroupKey) {
    setGroup(g)
    const first = GROUPS.find((x) => x.key === g)?.tools[0] || 'dice'
    selectTool(first)
  }

  async function wrap(fn: () => Promise<void>) {
    setError('')
    try {
      await fn()
    } catch (e) {
      setError((e as Error).message || '失败')
    }
  }

  const currentGroup = GROUPS.find((g) => g.key === group)!
  const waterProgress = waterTotal > 0 ? Math.max(0, Math.min(100, ((waterTotal - waterLeft) / waterTotal) * 100)) : 0
  const guessPct =
    guessTarget != null && guessHigh > guessLow
      ? Math.max(0, Math.min(100, ((Number(guessVal) - guessLow) / (guessHigh - guessLow)) * 100))
      : 50
  const bmiPct = bmiVal > 0 ? Math.max(0, Math.min(100, ((bmiVal - 15) / 25) * 100)) : 0
  const fortuneDeg = fortuneScore * 3.6

  return (
    <div className="stack">
      <header className="page-head">
        <h1>工具集</h1>
        <p className="muted">娱乐 / 生活 / 开发 / 文本 / 效率 / 转换</p>
      </header>

      <div className="tools-nav">
        <div className="tabs tabs-primary" role="tablist" aria-label="工具分组">
          {GROUPS.map((g) => (
            <button
              key={g.key}
              type="button"
              role="tab"
              aria-selected={group === g.key}
              className={group === g.key ? 'tab active' : 'tab'}
              onClick={() => selectGroup(g.key)}
            >
              {g.label}
            </button>
          ))}
        </div>

        <div className="tabs tabs-sub" role="tablist" aria-label="组内工具">
          {currentGroup.tools.map((t) => (
            <button
              key={t}
              type="button"
              role="tab"
              aria-selected={tool === t}
              className={tool === t ? 'tab active' : 'tab'}
              onClick={() => selectTool(t)}
            >
              {TOOL_LABEL[t] || t}
            </button>
          ))}
        </div>
      </div>

      {error ? <p className="error">{error}</p> : null}

      {tool === 'json' ? (
        <section className="tool-panel">
          <textarea rows={8} value={jsonIn} onChange={(e) => setJsonIn(e.target.value)} />
          <div className="actions">
            <button type="button" onClick={() => void wrap(async () => setJsonOut((await runJSON(jsonIn, 'format')).result))}>
              格式化
            </button>
            <button type="button" onClick={() => void wrap(async () => setJsonOut((await runJSON(jsonIn, 'minify')).result))}>
              压缩
            </button>
            <button
              type="button"
              onClick={() =>
                void wrap(async () => {
                  await runJSON(jsonIn, 'validate')
                  setJsonOut('valid')
                })
              }
            >
              校验
            </button>
          </div>
          {jsonOut ? <pre>{jsonOut}</pre> : null}
        </section>
      ) : null}

      {tool === 'timestamp' ? (
        <section className="tool-panel">
          <input value={tsIn} onChange={(e) => setTsIn(e.target.value)} placeholder="Unix 秒 / 2006-01-02 15:04:05" />
          <div className="actions">
            <button type="button" onClick={() => void wrap(async () => setTsOut((await runTimestamp(tsIn, 'from_unix')).result))}>
              Unix → 日期
            </button>
            <button type="button" onClick={() => void wrap(async () => setTsOut((await runTimestamp(tsIn, 'to_unix')).result))}>
              日期 → Unix
            </button>
          </div>
          {tsOut ? <pre>{tsOut}</pre> : null}
        </section>
      ) : null}

      {tool === 'base64' ? (
        <section className="tool-panel">
          <textarea rows={6} value={b64In} onChange={(e) => setB64In(e.target.value)} />
          <div className="actions">
            <button type="button" onClick={() => void wrap(async () => setB64Out((await runBase64(b64In, 'encode')).result))}>
              编码
            </button>
            <button type="button" onClick={() => void wrap(async () => setB64Out((await runBase64(b64In, 'decode')).result))}>
              解码
            </button>
          </div>
          {b64Out ? <pre>{b64Out}</pre> : null}
        </section>
      ) : null}

      {tool === 'uuid' ? (
        <section className="tool-panel">
          <div className="actions">
            <button type="button" onClick={() => void wrap(async () => setUuidOut((await runUUID()).result))}>
              生成 UUID
            </button>
          </div>
          {uuidOut ? <pre>{uuidOut}</pre> : null}
        </section>
      ) : null}

      {tool === 'textstat' ? (
        <section className="tool-panel">
          <textarea rows={6} value={textIn} onChange={(e) => setTextIn(e.target.value)} />
          <div className="actions">
            <button type="button" onClick={() => void wrap(async () => setTextOut((await runTextStat(textIn)).result))}>
              统计
            </button>
          </div>
          {textOut ? <pre>{textOut}</pre> : null}
        </section>
      ) : null}

      {tool === 'textcase' ? (
        <section className="tool-panel">
          <textarea rows={6} value={textIn} onChange={(e) => setTextIn(e.target.value)} />
          <div className="actions">
            <button type="button" onClick={() => void wrap(async () => setTextOut((await runTextCase(textIn, 'upper')).result))}>
              大写
            </button>
            <button type="button" onClick={() => void wrap(async () => setTextOut((await runTextCase(textIn, 'lower')).result))}>
              小写
            </button>
            <button type="button" onClick={() => void wrap(async () => setTextOut((await runTextCase(textIn, 'trim')).result))}>
              去首尾空白
            </button>
            <button
              type="button"
              onClick={() => void wrap(async () => setTextOut((await runTextCase(textIn, 'collapse')).result))}
            >
              合并空白
            </button>
          </div>
          {textOut ? <pre>{textOut}</pre> : null}
        </section>
      ) : null}

      {tool === 'urlcodec' ? (
        <section className="tool-panel">
          <textarea rows={4} value={textIn} onChange={(e) => setTextIn(e.target.value)} />
          <div className="actions">
            <button type="button" onClick={() => void wrap(async () => setTextOut((await runURLCodec(textIn, 'encode')).result))}>
              编码
            </button>
            <button type="button" onClick={() => void wrap(async () => setTextOut((await runURLCodec(textIn, 'decode')).result))}>
              解码
            </button>
          </div>
          {textOut ? <pre>{textOut}</pre> : null}
        </section>
      ) : null}

      {tool === 'markdown' ? (
        <section className="tool-panel">
          <textarea rows={8} value={mdIn} onChange={(e) => setMdIn(e.target.value)} />
          <div className="actions">
            <button
              type="button"
              onClick={() =>
                void wrap(async () => {
                  const d = await runMarkdown(mdIn)
                  setMdHtml(d.html || d.result)
                  setTextOut(d.result)
                })
              }
            >
              预览
            </button>
          </div>
          {mdHtml ? <div className="md-preview" dangerouslySetInnerHTML={{ __html: mdHtml }} /> : null}
          {textOut ? <pre>{textOut}</pre> : null}
        </section>
      ) : null}

      {tool === 'pomodoro' ? (
        <section className="tool-panel">
          <p className="muted">
            {pomoPhase === 'idle' ? '未开始' : pomoPhase === 'work' ? '专注中' : '休息中'} ·{' '}
            {String(Math.floor(pomoLeft / 60)).padStart(2, '0')}:{String(pomoLeft % 60).padStart(2, '0')}
          </p>
          <div className="actions">
            <button
              type="button"
              onClick={() =>
                void wrap(async () => {
                  const d = await runPomodoro('start')
                  setPomoPhase('work')
                  setPomoLeft(d.workSec)
                  setPomoRunning(true)
                })
              }
            >
              开始专注
            </button>
            <button
              type="button"
              onClick={() =>
                void wrap(async () => {
                  const d = await runPomodoro('start')
                  setPomoPhase('break')
                  setPomoLeft(d.breakSec)
                  setPomoRunning(true)
                })
              }
            >
              开始休息
            </button>
            <button type="button" onClick={() => setPomoRunning((v) => !v)} disabled={pomoLeft <= 0}>
              {pomoRunning ? '暂停' : '继续'}
            </button>
            <button
              type="button"
              onClick={() =>
                void wrap(async () => {
                  await runPomodoro('reset')
                  setPomoRunning(false)
                  setPomoPhase('idle')
                  setPomoLeft(0)
                })
              }
            >
              重置
            </button>
          </div>
        </section>
      ) : null}

      {tool === 'lottery' ? (
        <section className="tool-panel">
          <textarea rows={6} value={lotteryIn} onChange={(e) => setLotteryIn(e.target.value)} placeholder="每行一个选项" />
          <div className="actions">
            <button type="button" onClick={() => void wrap(async () => setLotteryOut((await runLottery(lotteryIn)).result))}>
              抽签
            </button>
          </div>
          {lotteryOut ? <pre>{lotteryOut}</pre> : null}
        </section>
      ) : null}

      {tool === 'unitconv' ? (
        <section className="tool-panel">
          <div className="filters">
            <ThemeSelect
              value={unitKind}
              options={[
                { value: 'length', label: '长度' },
                { value: 'weight', label: '重量' },
                { value: 'temp', label: '温度' },
              ]}
              onChange={(k) => {
                setUnitKind(k)
                if (k === 'length') {
                  setUnitFrom('m')
                  setUnitTo('km')
                } else if (k === 'weight') {
                  setUnitFrom('kg')
                  setUnitTo('lb')
                } else {
                  setUnitFrom('c')
                  setUnitTo('f')
                }
              }}
            />
            <input value={unitValue} onChange={(e) => setUnitValue(e.target.value)} />
            <input value={unitFrom} onChange={(e) => setUnitFrom(e.target.value)} placeholder="from" />
            <span className="muted">→</span>
            <input value={unitTo} onChange={(e) => setUnitTo(e.target.value)} placeholder="to" />
          </div>
          <p className="muted">
            长度: m/km/cm/mm/in/ft/mi · 重量: kg/g/mg/lb/oz · 温度: c/f/k
          </p>
          <div className="actions">
            <button
              type="button"
              onClick={() =>
                void wrap(async () => {
                  const v = Number(unitValue)
                  if (Number.isNaN(v)) throw new Error('数值无效')
                  setUnitOut((await runUnitConv(v, unitFrom, unitTo, unitKind)).result)
                })
              }
            >
              换算
            </button>
          </div>
          {unitOut ? <pre>{unitOut}</pre> : null}
        </section>
      ) : null}

      {tool === 'color' ? (
        <section className="tool-panel">
          <div className="filters">
            <input value={colorIn} onChange={(e) => setColorIn(e.target.value)} placeholder="#rrggbb / rgb() / hsl()" />
            <input
              type="color"
              value={colorIn.startsWith('#') && colorIn.length === 7 ? colorIn : '#3b82f6'}
              onChange={(e) => setColorIn(e.target.value)}
              aria-label="拾色"
            />
          </div>
          <div className="actions">
            <button type="button" onClick={() => void wrap(async () => setColorOut((await runColor(colorIn, 'all')).result))}>
              转换
            </button>
          </div>
          {colorOut ? (
            <>
              <div className="color-swatch" style={{ background: colorIn.startsWith('#') ? colorIn : undefined }} />
              <pre>{colorOut}</pre>
            </>
          ) : null}
        </section>
      ) : null}

      {tool === 'qrcode' ? (
        <section className="tool-panel">
          <textarea rows={3} value={qrIn} onChange={(e) => setQrIn(e.target.value)} />
          <div className="actions">
            <button type="button" onClick={() => void wrap(async () => setQrOut((await runQRCode(qrIn)).result))}>
              生成
            </button>
          </div>
          {qrOut ? <img className="qr-img" src={qrOut} alt="QR" /> : null}
        </section>
      ) : null}

      {tool === 'hash' ? (
        <section className="tool-panel">
          <textarea rows={4} value={hashIn} onChange={(e) => setHashIn(e.target.value)} />
          <div className="filters">
            <ThemeSelect
              value={hashAlgo}
              options={[
                { value: 'md5', label: 'MD5' },
                { value: 'sha1', label: 'SHA1' },
                { value: 'sha256', label: 'SHA256' },
              ]}
              onChange={setHashAlgo}
            />
          </div>
          <div className="actions">
            <button type="button" onClick={() => void wrap(async () => setHashOut((await runHash(hashIn, hashAlgo)).result))}>
              计算
            </button>
          </div>
          {hashOut ? <pre>{hashOut}</pre> : null}
        </section>
      ) : null}

      {tool === 'password' ? (
        <section className="tool-panel">
          <div className="filters">
            <label>
              长度{' '}
              <input
                type="number"
                min={4}
                max={128}
                value={pwLen}
                onChange={(e) => setPwLen(Number(e.target.value) || 16)}
                style={{ width: 80 }}
              />
            </label>
            <label>
              <input type="checkbox" checked={pwUpper} onChange={(e) => setPwUpper(e.target.checked)} /> 大写
            </label>
            <label>
              <input type="checkbox" checked={pwLower} onChange={(e) => setPwLower(e.target.checked)} /> 小写
            </label>
            <label>
              <input type="checkbox" checked={pwDigits} onChange={(e) => setPwDigits(e.target.checked)} /> 数字
            </label>
            <label>
              <input type="checkbox" checked={pwSymbols} onChange={(e) => setPwSymbols(e.target.checked)} /> 符号
            </label>
            <label>
              <input type="checkbox" checked={pwAmb} onChange={(e) => setPwAmb(e.target.checked)} /> 排除易混
            </label>
          </div>
          <div className="actions">
            <button
              type="button"
              onClick={() =>
                void wrap(async () =>
                  setPwOut(
                    (
                      await runPassword({
                        length: pwLen,
                        upper: pwUpper,
                        lower: pwLower,
                        digits: pwDigits,
                        symbols: pwSymbols,
                        excludeAmb: pwAmb,
                      })
                    ).result,
                  ),
                )
              }
            >
              生成
            </button>
          </div>
          {pwOut ? <pre>{pwOut}</pre> : null}
        </section>
      ) : null}

      {tool === 'regex' ? (
        <section className="tool-panel">
          <input value={rePattern} onChange={(e) => setRePattern(e.target.value)} placeholder="正则" />
          <input value={reFlags} onChange={(e) => setReFlags(e.target.value)} placeholder="flags，如 i" />
          <textarea rows={5} value={reRaw} onChange={(e) => setReRaw(e.target.value)} />
          <div className="actions">
            <button
              type="button"
              onClick={() =>
                void wrap(async () => {
                  const d = await runRegex(rePattern, reRaw, reFlags)
                  setReOut(`count=${d.count}\n${d.result}`)
                })
              }
            >
              匹配
            </button>
          </div>
          {reOut ? <pre>{reOut}</pre> : null}
        </section>
      ) : null}

      {tool === 'dice' ? (
        <section className="tool-panel tool-stage">
          <div className="filters">
            <label>
              颗数{' '}
              <input type="number" min={1} max={10} value={diceCount} onChange={(e) => setDiceCount(Number(e.target.value) || 1)} />
            </label>
            <label>
              面数{' '}
              <input type="number" min={2} max={100} value={diceSides} onChange={(e) => setDiceSides(Number(e.target.value) || 6)} />
            </label>
    </div>
          <div className={`viz-dice-row ${diceSpin ? 'spinning' : ''}`}>
            {(diceRolls.length ? diceRolls : Array.from({ length: diceCount }, () => '?')).map((v, i) => (
              <div key={i} className="viz-die" style={{ animationDelay: `${i * 0.06}s` }}>
                {diceSpin ? '🎲' : v}
              </div>
            ))}
          </div>
          {!diceSpin && diceRolls.length ? <p className="viz-caption">合计 <strong>{diceSum}</strong></p> : null}
          <div className="actions">
            <button
              type="button"
              disabled={diceSpin}
              onClick={() =>
                void wrap(async () => {
                  setDiceSpin(true)
                  const d = await runDice(diceCount, diceSides)
                  window.setTimeout(() => {
                    setDiceRolls(d.rolls || [])
                    setDiceSum(d.sum || 0)
                    setDiceSpin(false)
                  }, 700)
                })
              }
            >
              掷骰子
            </button>
          </div>
        </section>
      ) : null}

      {tool === 'coin' ? (
        <section className="tool-panel tool-stage">
          <div
            className={`viz-coin ${coinFlip ? 'flipping' : ''} ${coinSide === '正面' ? 'heads' : coinSide === '反面' ? 'tails' : ''}`}
            aria-hidden="true"
          >
            <div className="viz-coin-face front">
              <span className="viz-coin-ring" />
              <span className="viz-coin-mark">¥</span>
              <span className="viz-coin-sub">1</span>
            </div>
            <div className="viz-coin-face back">
              <span className="viz-coin-ring" />
              <span className="viz-coin-flower" />
              <span className="viz-coin-sub muted-on-coin">反</span>
            </div>
          </div>
          {coinSide && !coinFlip ? <p className="viz-caption pop-in">{coinSide}</p> : <p className="muted">点击抛掷</p>}
          <div className="actions">
            <button
              type="button"
              disabled={coinFlip}
              onClick={() =>
                void wrap(async () => {
                  setCoinFlip(true)
                  const d = await runCoin()
                  window.setTimeout(() => {
                    setCoinSide(d.result)
                    setCoinFlip(false)
                  }, 900)
                })
              }
            >
              抛硬币
            </button>
          </div>
        </section>
      ) : null}

      {tool === 'pickname' ? (
        <section className="tool-panel tool-stage">
          <textarea
            rows={4}
            value={pickIn}
            onChange={(e) => {
              setPickIn(e.target.value)
              setPickNames(
                e.target.value
                  .split('\n')
                  .map((s) => s.trim())
                  .filter(Boolean),
              )
            }}
            placeholder="每行一个名字"
          />
          <div className={`viz-pick ${pickSpin ? 'spinning' : ''} ${pickOut && !pickSpin ? 'has-winner' : ''}`}>
            <div className="viz-pick-wheel">
              {(pickNames.length ? pickNames : ['？']).map((name) => {
                const active = pickSpin ? pickFlash === name : pickOut === name
                const winner = !pickSpin && pickOut === name
                return (
                  <div
                    key={name}
                    className={`viz-pick-chip ${active ? 'active' : ''} ${winner ? 'winner' : ''}`}
                  >
                    <span className="viz-pick-avatar" aria-hidden="true">
                      {name.slice(0, 1)}
                    </span>
                    <span className="viz-pick-name">{name}</span>
                  </div>
                )
              })}
            </div>
            <div className="viz-pick-spotlight">
              {pickSpin ? (
                <div className="viz-pick-rolling">
                  <span className="viz-pick-rolling-name">{pickFlash || '…'}</span>
                  <small>抽取中</small>
                </div>
              ) : pickOut ? (
                <div className="viz-pick-winner pop-in">
                  <div className="viz-pick-winner-avatar">{pickOut.slice(0, 1)}</div>
                  <div>
                    <div className="viz-pick-winner-label">本轮点到</div>
                    <div className="viz-pick-winner-name">{pickOut}</div>
                  </div>
                </div>
              ) : (
                <p className="muted">点击点名，名单会轮播高亮</p>
              )}
            </div>
          </div>
          <div className="actions">
            <button
              type="button"
              disabled={pickSpin}
              onClick={() =>
                void wrap(async () => {
                  const names = pickIn
                    .split('\n')
                    .map((s) => s.trim())
                    .filter(Boolean)
                  if (!names.length) throw new Error('请先填写名单')
                  setPickNames(names)
                  setPickSpin(true)
                  setPickOut('')
                  let i = 0
                  const tick = window.setInterval(() => {
                    setPickFlash(names[i % names.length])
                    i += 1
                  }, 90)
                  const d = await runPickName(pickIn)
                  window.setTimeout(() => {
                    window.clearInterval(tick)
                    setPickFlash(d.result)
                    setPickOut(d.result)
                    setPickSpin(false)
                  }, 1100)
                })
              }
            >
              点名
            </button>
          </div>
        </section>
      ) : null}

      {tool === 'rps' ? (
        <section className="tool-panel tool-stage">
          <div className={`viz-rps ${rpsPulse ? 'pulse' : ''}`}>
            <div className="viz-rps-hand">
              <span className="viz-emoji">{rpsYou ? RPS_EMOJI[rpsYou] || '❔' : '❔'}</span>
              <small>你</small>
            </div>
            <div className="viz-rps-vs">VS</div>
            <div className="viz-rps-hand">
              <span className="viz-emoji">{rpsCpu ? RPS_EMOJI[rpsCpu] || '❔' : '❔'}</span>
              <small>系统</small>
            </div>
          </div>
          {rpsOutcome ? <p className={`viz-caption pop-in ${rpsOutcome.includes('赢') ? 'ok' : ''}`}>{rpsOutcome}</p> : null}
          <div className="actions">
            {(['石头', '剪刀', '布'] as const).map((c) => (
              <button
                key={c}
                type="button"
                className="viz-rps-btn"
                onClick={() =>
                  void wrap(async () => {
                    setRpsPulse(true)
                    const d = await runRPS(c)
                    setRpsYou(d.you)
                    setRpsCpu(d.cpu)
                    setRpsOutcome(d.outcome)
                    window.setTimeout(() => setRpsPulse(false), 500)
                  })
                }
              >
                <span>{RPS_EMOJI[c]}</span>
                {c}
              </button>
            ))}
          </div>
        </section>
      ) : null}

      {tool === 'numberguess' ? (
        <section className="tool-panel tool-stage">
          <div className="filters">
            <input type="number" value={guessLow} onChange={(e) => setGuessLow(Number(e.target.value))} placeholder="下限" />
            <input type="number" value={guessHigh} onChange={(e) => setGuessHigh(Number(e.target.value))} placeholder="上限" />
            <input value={guessVal} onChange={(e) => setGuessVal(e.target.value)} placeholder="你的猜测" />
          </div>
          <div className="viz-meter">
            <div className="viz-meter-track">
              <div className="viz-meter-fill" style={{ width: `${guessPct}%` }} />
              <div className="viz-meter-knob" style={{ left: `${guessPct}%` }} />
            </div>
            <div className="viz-meter-labels">
              <span>{guessLow}</span>
              <span>{guessHigh}</span>
            </div>
          </div>
          {guessHint ? (
            <p className={`viz-caption pop-in ${guessHint === '正确' ? 'ok' : ''}`}>
              {guessHint === '正确' ? '🎉 猜对了！' : guessHint === '小了' ? '⬆️ 再大一点' : '⬇️ 再小一点'}
            </p>
          ) : (
            <p className="muted">{guessOut || '先点开始，再猜数字'}</p>
          )}
          <div className="actions">
            <button
              type="button"
              onClick={() =>
                void wrap(async () => {
                  const d = await runNumberGuess({ action: 'start', low: guessLow, high: guessHigh })
                  setGuessTarget(d.target ?? null)
                  setGuessOut(d.result)
                  setGuessHint('')
                })
              }
            >
              开始
            </button>
            <button
              type="button"
              disabled={guessTarget == null}
              onClick={() =>
                void wrap(async () => {
                  const g = Number(guessVal)
                  if (Number.isNaN(g) || guessTarget == null) throw new Error('请先开始并输入数字')
                  const d = await runNumberGuess({ action: 'guess', target: guessTarget, guess: g })
                  setGuessOut(d.result)
                  setGuessHint(d.hint || d.result)
                  if (d.correct) setGuessTarget(null)
                })
              }
            >
              猜
            </button>
          </div>
        </section>
      ) : null}

      {tool === 'memory' ? (
        <section className="tool-panel tool-stage">
          <div className="actions">
            <button
              type="button"
              onClick={() =>
                void wrap(async () => {
                  const d = await runMemory(6)
                  setMemCards(d.cards || [])
                  setMemFlipped([])
                  setMemMatched([])
                })
              }
            >
              新局（6 对）
            </button>
          </div>
          {memCards.length ? (
            <div className="memory-grid">
              {memCards.map((face, i) => {
                const show = memFlipped.includes(i) || memMatched.includes(i)
                const matched = memMatched.includes(i)
                return (
                  <button
                    key={`${face}-${i}`}
                    type="button"
                    className={`memory-card ${show ? 'open' : ''} ${matched ? 'matched' : ''}`}
                    onClick={() => flipMemory(i)}
                  >
                    <span className="memory-card-inner">
                      <span className="memory-card-front">?</span>
                      <span className="memory-card-back">{face}</span>
                    </span>
                  </button>
                )
              })}
            </div>
          ) : (
            <p className="muted">点击「新局」开始翻牌</p>
          )}
          {memMatched.length === memCards.length && memCards.length > 0 ? (
            <p className="viz-caption ok pop-in">✨ 全部配对成功</p>
          ) : null}
        </section>
      ) : null}

      {tool === 'fortune' ? (
        <section className="tool-panel tool-stage">
          <input value={fortuneName} onChange={(e) => setFortuneName(e.target.value)} placeholder="名字（可选）" />
          <div
            className={`viz-ring ${fortuneShow ? 'show' : ''}`}
            style={{ ['--score' as string]: String(fortuneDeg) }}
          >
            <div className="viz-ring-score">{fortuneShow ? fortuneScore : '—'}</div>
            <div className="viz-ring-label">运势指数</div>
          </div>
          {fortuneLine ? <p className="viz-fortune-line pop-in">{fortuneLine}</p> : null}
          <div className="actions">
            <button
              type="button"
              onClick={() =>
                void wrap(async () => {
                  setFortuneShow(false)
                  const d = await runFortune(fortuneName)
                  setFortuneScore(d.score || 0)
                  setFortuneLine(d.line || '')
                  requestAnimationFrame(() => setFortuneShow(true))
                })
              }
            >
              看运势
            </button>
          </div>
        </section>
      ) : null}

      {tool === 'idiomchain' ? (
        <section className="tool-panel tool-stage">
          <div className="viz-idiom">
            <div className="viz-idiom-word">{idiomPrev || '开始接龙'}</div>
            {idiomHintChar ? <div className="viz-idiom-next pop-in">接下字「{idiomHintChar}」</div> : null}
          </div>
          {idiomChain.length > 0 ? (
            <div className="viz-idiom-trail" aria-label="接龙全过程">
              <div className="viz-idiom-trail-head">
                接龙过程 · 共 {idiomChain.length} 步
              </div>
              <ol className="viz-idiom-steps">
                {idiomChain.map((w, i) => (
                  <li key={`${w}-${i}`} className="viz-idiom-step" style={{ animationDelay: `${Math.min(i, 8) * 0.05}s` }}>
                    <span className="viz-idiom-step-idx">{i + 1}</span>
                    <span className="viz-idiom-step-word">{w}</span>
                    {i < idiomChain.length - 1 ? <span className="viz-idiom-step-link" aria-hidden="true">→</span> : null}
                  </li>
                ))}
              </ol>
              <p className="viz-idiom-join muted">{idiomChain.join(' → ')}</p>
            </div>
          ) : (
            <p className="muted">开始后这里会记录完整接龙链路</p>
          )}
          <input value={idiomWord} onChange={(e) => setIdiomWord(e.target.value)} placeholder="接一个成语" />
          <div className="actions">
            <button
              type="button"
              onClick={() =>
                void wrap(async () => {
                  const d = await runIdiomChain('start')
                  const w = d.word || d.result
                  setIdiomPrev(w)
                  setIdiomHintChar(d.nextChar || '')
                  setIdiomOut(d.result)
                  setIdiomChain([w])
                  setIdiomWord('')
                })
              }
            >
              开始
            </button>
            <button
              type="button"
              disabled={!idiomPrev}
              onClick={() =>
                void wrap(async () => {
                  const d = await runIdiomChain('next', idiomPrev, idiomWord)
                  const w = d.word || idiomWord
                  setIdiomPrev(w)
                  setIdiomHintChar(d.nextChar || '')
                  setIdiomOut(d.result)
                  setIdiomChain((prev) => [...prev, w])
                  setIdiomWord('')
                })
              }
            >
              接龙
            </button>
            <button
              type="button"
              disabled={!idiomPrev}
              onClick={() => void wrap(async () => setIdiomOut((await runIdiomChain('hint', idiomPrev)).result))}
            >
              提示
            </button>
            <button
              type="button"
              className="ghost"
              disabled={!idiomChain.length}
              onClick={() => {
                setIdiomPrev('')
                setIdiomHintChar('')
                setIdiomOut('')
                setIdiomChain([])
                setIdiomWord('')
              }}
            >
              清空过程
            </button>
          </div>
          {idiomOut ? <p className="muted">{idiomOut}</p> : null}
        </section>
      ) : null}

      {tool === 'bmi' ? (
        <section className="tool-panel tool-stage">
          <div className="filters">
            <input value={bmiH} onChange={(e) => setBmiH(e.target.value)} placeholder="身高 cm" />
            <input value={bmiW} onChange={(e) => setBmiW(e.target.value)} placeholder="体重 kg" />
          </div>
          <div className="viz-gauge">
            <div className="viz-gauge-track">
              <div className="viz-gauge-zones" />
              <div className="viz-gauge-needle" style={{ left: `${bmiPct}%` }} />
            </div>
            <div className="viz-gauge-labels">
              <span>偏瘦</span>
              <span>正常</span>
              <span>超重</span>
              <span>肥胖</span>
            </div>
          </div>
          {bmiVal > 0 ? (
            <p className="viz-caption pop-in">
              BMI <strong>{bmiVal}</strong> · {bmiLevel}
            </p>
          ) : (
            <p className="muted">输入身高体重后计算</p>
          )}
          <div className="actions">
            <button
              type="button"
              onClick={() =>
                void wrap(async () => {
                  const h = Number(bmiH)
                  const w = Number(bmiW)
                  if (Number.isNaN(h) || Number.isNaN(w)) throw new Error('数值无效')
                  const d = await runBMI(h, w)
                  setBmiVal(d.bmi)
                  setBmiLevel(d.level)
                })
              }
            >
              计算
            </button>
          </div>
        </section>
      ) : null}

      {tool === 'mortgage' ? (
        <section className="tool-panel tool-stage">
          <div className="filters filters-inline mort-fields">
            <label className="field-inline">
              <span>本金</span>
              <input value={mortPrincipal} onChange={(e) => setMortPrincipal(e.target.value)} placeholder="元" />
            </label>
            <label className="field-inline">
              <span>年利率%</span>
              <input value={mortRate} onChange={(e) => setMortRate(e.target.value)} placeholder="%" />
            </label>
            <label className="field-inline">
              <span>年限</span>
              <input value={mortYears} onChange={(e) => setMortYears(e.target.value)} placeholder="年" />
            </label>
            <div className="seg-control" role="group" aria-label="还款方式">
              <button
                type="button"
                className={mortMode === 'equal_installment' ? 'seg active' : 'seg'}
                onClick={() => setMortMode('equal_installment')}
              >
                等额本息
              </button>
              <button
                type="button"
                className={mortMode === 'equal_principal' ? 'seg active' : 'seg'}
                onClick={() => setMortMode('equal_principal')}
              >
                等额本金
              </button>
            </div>
          </div>
          {mortTotal > 0 ? (
            <div className="viz-bars pop-in">
              <div className="viz-bar">
                <span>月供</span>
                <div className="viz-bar-track">
                  <div className="viz-bar-fill accent" style={{ width: '100%' }} />
                </div>
                <strong>{mortMonthly.toLocaleString()}</strong>
              </div>
              <div className="viz-bar">
                <span>利息</span>
                <div className="viz-bar-track">
                  <div
                    className="viz-bar-fill warm"
                    style={{ width: `${Math.min(100, (mortInterest / mortTotal) * 100)}%` }}
                  />
                </div>
                <strong>{mortInterest.toLocaleString()}</strong>
              </div>
              <div className="viz-bar">
                <span>总额</span>
                <div className="viz-bar-track">
                  <div className="viz-bar-fill" style={{ width: '100%' }} />
                </div>
                <strong>{mortTotal.toLocaleString()}</strong>
              </div>
            </div>
          ) : (
            <p className="muted">试算后显示月供与利息占比</p>
          )}
          <div className="actions">
            <button
              type="button"
              onClick={() =>
                void wrap(async () => {
                  const p = Number(mortPrincipal)
                  const r = Number(mortRate)
                  const y = Number(mortYears)
                  if ([p, r, y].some((n) => Number.isNaN(n))) throw new Error('数值无效')
                  const d = await runMortgage(p, r, y, mortMode)
                  setMortMonthly(d.monthly)
                  setMortInterest(d.totalInterest)
                  setMortTotal(d.totalPay)
                })
              }
            >
              试算
            </button>
          </div>
        </section>
      ) : null}

      {tool === 'countdown' ? (
        <section className="tool-panel tool-stage">
          <CalendarField mode="day" value={countDate} onChange={setCountDate} placeholder="目标日期" />
          {countDays != null ? (
            <div className="viz-countdown pop-in">
              <div className="viz-countdown-num">{Math.abs(countDays)}</div>
              <div className="viz-countdown-unit">{countDays >= 0 ? '天' : '天前'}</div>
              <p className="muted">{countText}</p>
            </div>
          ) : (
            <p className="muted">选择目标日期</p>
          )}
          <div className="actions">
            <button
              type="button"
              onClick={() =>
                void wrap(async () => {
                  const d = await runCountdown(countDate)
                  setCountDays(d.days)
                  setCountText(d.result)
                })
              }
            >
              计算
            </button>
          </div>
        </section>
      ) : null}

      {tool === 'agezodiac' ? (
        <section className="tool-panel tool-stage">
          <CalendarField mode="day" value={birthday} onChange={setBirthday} placeholder="出生日期" />
          {ageZodiac ? (
            <div className="viz-badges pop-in">
              <div className="viz-badge">
                <strong>{ageNum}</strong>
                <span>周岁</span>
              </div>
              <div className="viz-badge">
                <strong>{ZODIAC_EMOJI[ageZodiac] || '✨'}</strong>
                <span>{ageZodiac}</span>
              </div>
              <div className="viz-badge">
                <strong>★</strong>
                <span>{ageStar}</span>
              </div>
            </div>
          ) : (
            <p className="muted">选择生日后查询</p>
          )}
          <div className="actions">
            <button
              type="button"
              onClick={() =>
                void wrap(async () => {
                  const d = await runAgeZodiac(birthday)
                  setAgeNum(d.age)
                  setAgeZodiac(d.zodiac)
                  setAgeStar(d.star)
                })
              }
            >
              查询
            </button>
          </div>
        </section>
      ) : null}

      {tool === 'worldclock' ? (
        <section className="tool-panel tool-stage">
          <input value={zones} onChange={(e) => setZones(e.target.value)} placeholder="时区，逗号分隔" />
          <p className="muted">例：Asia/Shanghai,America/New_York</p>
          {clockItems.length ? (
            <div className="viz-clocks">
              {clockItems.map((it) => (
                <div key={it.zone} className="viz-clock-card">
                  <div className="viz-clock-face" aria-hidden="true">
                    <span className="viz-clock-hand" />
                  </div>
                  <div>
                    <div className="viz-clock-zone">{it.zone.split('/').pop()}</div>
                    <div className="viz-clock-time">{it.time.slice(11)}</div>
                    <div className="muted">{it.time.slice(0, 10)}</div>
                  </div>
                </div>
              ))}
            </div>
          ) : null}
          <div className="actions">
            <button
              type="button"
              onClick={() =>
                void wrap(async () => {
                  const d = await runWorldClock(zones)
                  setClockItems(d.items || [])
                })
              }
            >
              刷新
            </button>
          </div>
        </section>
      ) : null}

      {tool === 'tipsplit' ? (
        <section className="tool-panel tool-stage">
          <div className="filters">
            <input value={tipBill} onChange={(e) => setTipBill(e.target.value)} placeholder="账单" />
            <input value={tipPct} onChange={(e) => setTipPct(e.target.value)} placeholder="小费 %" />
            <input value={tipPeople} onChange={(e) => setTipPeople(e.target.value)} placeholder="人数" />
          </div>
          {tipTotal > 0 ? (
            <div className="viz-split pop-in">
              <div
                className="viz-pie"
                style={{
                  background: `conic-gradient(var(--accent) 0 ${tipTotal ? (Number(tipBill) / tipTotal) * 100 : 0}%, #f59e0b ${tipTotal ? (Number(tipBill) / tipTotal) * 100 : 0}% 100%)`,
                }}
              />
              <div className="viz-split-stats">
                <div>
                  <span className="muted">小费</span>
                  <strong>{tipTip.toFixed(2)}</strong>
                </div>
                <div>
                  <span className="muted">合计</span>
                  <strong>{tipTotal.toFixed(2)}</strong>
                </div>
                <div>
                  <span className="muted">人均</span>
                  <strong className="accent-text">{tipEach.toFixed(2)}</strong>
                </div>
              </div>
            </div>
          ) : (
            <p className="muted">分账后显示占比</p>
          )}
          <div className="actions">
            <button
              type="button"
              onClick={() =>
                void wrap(async () => {
                  const b = Number(tipBill)
                  const p = Number(tipPct)
                  const n = Number(tipPeople)
                  if ([b, p, n].some((x) => Number.isNaN(x))) throw new Error('数值无效')
                  const d = await runTipSplit(b, p, n)
                  setTipTip(d.tip)
                  setTipTotal(d.total)
                  setTipEach(d.each)
                })
              }
            >
              分账
            </button>
          </div>
        </section>
      ) : null}

      {tool === 'water' ? (
        <section className="tool-panel tool-stage">
          <div className="filters">
            <label>
              间隔（分钟）{' '}
              <input type="number" min={1} value={waterMin} onChange={(e) => setWaterMin(Number(e.target.value) || 45)} />
            </label>
          </div>
          <div className={`viz-water ${waterRunning ? 'running' : ''} ${waterLeft === 0 && waterOut.includes('该喝') ? 'done' : ''}`}>
            <div className="viz-water-fill" style={{ height: `${waterProgress}%` }} />
            <div className="viz-water-label">
              {waterRunning
                ? `${String(Math.floor(waterLeft / 60)).padStart(2, '0')}:${String(waterLeft % 60).padStart(2, '0')}`
                : waterOut.includes('该喝')
                  ? '💧'
                  : '—'}
            </div>
          </div>
          {waterOut ? <p className="viz-caption">{waterOut}</p> : <p className="muted">开始后杯子会逐渐装满</p>}
          <div className="actions">
            <button
              type="button"
              onClick={() =>
                void wrap(async () => {
                  const d = await runWater(waterMin)
                  setWaterOut(d.result)
                  setWaterLeft(d.intervalSec)
                  setWaterTotal(d.intervalSec)
                  setWaterRunning(true)
                })
              }
            >
              开始提醒
            </button>
            <button
              type="button"
              onClick={() => {
                setWaterRunning(false)
                setWaterLeft(0)
              }}
            >
              停止
            </button>
          </div>
        </section>
      ) : null}

      {tool === 'kinship' ? (
        <section className="tool-panel tool-stage">
          <input value={kinChain} onChange={(e) => setKinChain(e.target.value)} placeholder="如：爸爸的姐姐" />
          <p className="muted">用「的」连接关系，例：妈妈的哥哥的儿子</p>
          <div className="viz-kin">
            {kinChain
              .split('的')
              .filter(Boolean)
              .map((p, i) => (
                <span key={`${p}-${i}`} className="viz-kin-chip" style={{ animationDelay: `${i * 0.08}s` }}>
                  {p}
                </span>
              ))}
            {kinTitle ? (
              <>
                <span className="viz-kin-arrow">→</span>
                <span className={`viz-kin-result ${kinOk ? 'ok' : ''}`}>{kinTitle || '？'}</span>
              </>
            ) : null}
          </div>
          {kinText ? <p className="muted">{kinText}</p> : null}
          <div className="actions">
            <button
              type="button"
              onClick={() =>
                void wrap(async () => {
                  const d = await runKinship(kinChain)
                  setKinTitle(d.title || '')
                  setKinText(d.result)
                  setKinOk(!!d.ok)
                })
              }
            >
              推算
            </button>
          </div>
        </section>
      ) : null}
    </div>
  )
}
