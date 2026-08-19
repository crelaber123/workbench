package service

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"math/big"
	mrand "math/rand"
	"strings"
	"time"
	"unicode/utf8"

	"workbench/server/dao"
	apierr "workbench/server/util/errors"
)

func ProcessDice(userID int64, count, sides int) (map[string]any, int, error) {
	if count <= 0 {
		count = 1
	}
	if sides <= 0 {
		sides = 6
	}
	if count > 10 || sides > 100 || sides < 2 {
		return nil, apierr.CodeToolFunInvalid, errors.New("invalid dice params")
	}
	rolls := make([]int, 0, count)
	sum := 0
	for i := 0; i < count; i++ {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(sides)))
		if err != nil {
			return nil, apierr.CodeToolFailed, err
		}
		v := int(n.Int64()) + 1
		rolls = append(rolls, v)
		sum += v
	}
	_ = dao.RecordToolUsage(userID, "dice")
	parts := make([]string, len(rolls))
	for i, v := range rolls {
		parts[i] = fmt.Sprintf("%d", v)
	}
	return map[string]any{
		"result": strings.Join(parts, " + ") + fmt.Sprintf(" = %d", sum),
		"rolls":  rolls,
		"sum":    sum,
		"count":  count,
		"sides":  sides,
	}, 0, nil
}

func ProcessCoin(userID int64) (map[string]any, int, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(2))
	if err != nil {
		return nil, apierr.CodeToolFailed, err
	}
	side := "正面"
	if n.Int64() == 1 {
		side = "反面"
	}
	_ = dao.RecordToolUsage(userID, "coin")
	return map[string]any{"result": side, "value": n.Int64()}, 0, nil
}

func ProcessPickName(userID int64, raw string) (map[string]any, int, error) {
	out, code, err := ProcessLottery(userID, raw)
	if err != nil {
		if code == apierr.CodeToolLotteryInvalid {
			return nil, apierr.CodeToolFunInvalid, err
		}
		return nil, code, err
	}
	_ = dao.RecordToolUsage(userID, "pickname")
	return out, 0, nil
}

func ProcessRPS(userID int64, choice string) (map[string]any, int, error) {
	choice = strings.ToLower(strings.TrimSpace(choice))
	switch choice {
	case "rock", "石头":
		choice = "rock"
	case "paper", "布":
		choice = "paper"
	case "scissors", "剪刀":
		choice = "scissors"
	default:
		return nil, apierr.CodeToolFunInvalid, errors.New("choice must be rock/paper/scissors")
	}
	n, err := rand.Int(rand.Reader, big.NewInt(3))
	if err != nil {
		return nil, apierr.CodeToolFailed, err
	}
	opts := []string{"rock", "paper", "scissors"}
	labels := map[string]string{"rock": "石头", "paper": "布", "scissors": "剪刀"}
	cpu := opts[n.Int64()]
	var outcome string
	switch {
	case choice == cpu:
		outcome = "平局"
	case (choice == "rock" && cpu == "scissors") ||
		(choice == "paper" && cpu == "rock") ||
		(choice == "scissors" && cpu == "paper"):
		outcome = "你赢了"
	default:
		outcome = "你输了"
	}
	_ = dao.RecordToolUsage(userID, "rps")
	return map[string]any{
		"result":  fmt.Sprintf("你出%s，系统出%s → %s", labels[choice], labels[cpu], outcome),
		"you":     labels[choice],
		"cpu":     labels[cpu],
		"outcome": outcome,
		"youKey":  choice,
		"cpuKey":  cpu,
	}, 0, nil
}

func ProcessNumberGuess(userID int64, action string, low, high, target, guess int) (map[string]any, int, error) {
	action = strings.ToLower(strings.TrimSpace(action))
	if action == "" {
		action = "start"
	}
	switch action {
	case "start":
		if low == 0 && high == 0 {
			low, high = 1, 100
		}
		if high <= low || high-low > 10000 {
			return nil, apierr.CodeToolFunInvalid, errors.New("invalid range")
		}
		span := high - low + 1
		n, err := rand.Int(rand.Reader, big.NewInt(int64(span)))
		if err != nil {
			return nil, apierr.CodeToolFailed, err
		}
		t := low + int(n.Int64())
		_ = dao.RecordToolUsage(userID, "numberguess")
		return map[string]any{
			"result": fmt.Sprintf("已生成 %d–%d 的随机数，开始猜吧", low, high),
			"low":    low,
			"high":   high,
			"target": t,
		}, 0, nil
	case "guess":
		var hint string
		switch {
		case guess == target:
			hint = "正确"
		case guess < target:
			hint = "小了"
		default:
			hint = "大了"
		}
		_ = dao.RecordToolUsage(userID, "numberguess")
		return map[string]any{
			"result":  hint,
			"hint":    hint,
			"guess":   guess,
			"correct": guess == target,
		}, 0, nil
	default:
		return nil, apierr.CodeToolFunInvalid, errors.New("unknown action")
	}
}

var memoryFaces = []string{
	"🦊", "🐼", "🐸", "🐙", "🦋", "🦄",
	"⭐", "🌙", "☀️", "🔥", "💎", "🎯",
}

func ProcessMemory(userID int64, pairs int) (map[string]any, int, error) {
	if pairs <= 0 {
		pairs = 6
	}
	if pairs > len(memoryFaces) {
		pairs = len(memoryFaces)
	}
	if pairs < 2 {
		return nil, apierr.CodeToolFunInvalid, errors.New("pairs too small")
	}
	faces := make([]string, 0, pairs*2)
	for i := 0; i < pairs; i++ {
		faces = append(faces, memoryFaces[i], memoryFaces[i])
	}
	seed, _ := rand.Int(rand.Reader, big.NewInt(1<<62))
	r := mrand.New(mrand.NewSource(seed.Int64()))
	r.Shuffle(len(faces), func(i, j int) { faces[i], faces[j] = faces[j], faces[i] })
	_ = dao.RecordToolUsage(userID, "memory")
	return map[string]any{
		"result": fmt.Sprintf("%d 对牌已洗好", pairs),
		"cards":  faces,
		"pairs":  pairs,
	}, 0, nil
}

var fortuneLines = []string{
	"今日宜动手做一件拖延已久的小事。",
	"贵人运在午后，适合约人聊合作。",
	"灵感爆棚，适合写备忘或整理收藏。",
	"宜休息，少开会，多散步。",
	"小心口头承诺，落笔更稳妥。",
	"适合学习新工具，效率翻倍。",
	"财运平稳，别冲动下单。",
	"人际关系升温，记得回消息。",
	"适合整理房间与数字桌面。",
	"挑战欲强，适合突破一个小目标。",
	"情绪细腻，适合写日记。",
	"幸运色：蓝色；幸运数：7。",
}

func ProcessFortune(userID int64, name, date string) (map[string]any, int, error) {
	name = strings.TrimSpace(name)
	date = strings.TrimSpace(date)
	if date == "" {
		date = time.Now().Format("2006-01-02")
	}
	if _, err := time.ParseInLocation("2006-01-02", date, time.Local); err != nil {
		return nil, apierr.CodeToolFunInvalid, errors.New("date must be YYYY-MM-DD")
	}
	sum := sha256.Sum256([]byte(date + "|" + name))
	idx := int(binary.BigEndian.Uint32(sum[:4]) % uint32(len(fortuneLines)))
	score := int(sum[4]%61) + 40
	line := fortuneLines[idx]
	_ = dao.RecordToolUsage(userID, "fortune")
	title := "今日运势"
	if name != "" {
		title = name + "的今日运势"
	}
	return map[string]any{
		"result": fmt.Sprintf("%s（%s）指数 %d\n%s", title, date, score, line),
		"score":  score,
		"line":   line,
		"date":   date,
		"name":   name,
	}, 0, nil
}

var idiomBank = []string{
	"一心一意", "意气风发", "发愤图强", "强人所难", "难能可贵",
	"忘乎所以", "以德服人", "人山人海", "海纳百川", "川流不息", "息息相关",
	"如鱼得水", "水到渠成", "成人之美", "美中不足", "足智多谋", "谋事在人",
	"人定胜天", "天长地久", "久别重逢", "逢凶化吉", "吉祥如意", "事半功倍",
	"画龙点睛", "力挽狂澜", "随遇而安", "安居乐业", "业精于勤", "勤能补拙",
	"马到成功", "功成名就", "就事论事", "事在人为", "仁至义尽", "尽心尽力",
	"力不从心", "心平气和", "和风细雨", "雨过天晴", "晴空万里", "合情合理",
	"理直气壮", "壮志凌云", "云淡风轻", "轻而易举", "举一反三", "三心二意",
	"意犹未尽", "尽善尽美", "美轮美奂", "焕然一新", "新陈代谢", "地大物博",
	"博大精深", "深谋远虑", "一鸣惊人", "人来人往", "往返徒劳", "劳苦功高",
	"高瞻远瞩", "瞩目结舌", "舌战群儒", "儒雅随和", "和颜悦色", "色厉内荏",
}

func idiomLastRune(s string) rune {
	var last rune
	for _, r := range s {
		last = r
	}
	return last
}

func idiomFirstRune(s string) rune {
	r, _ := utf8.DecodeRuneInString(s)
	return r
}

func idiomInBank(word string) bool {
	for _, w := range idiomBank {
		if w == word {
			return true
		}
	}
	return false
}

func ProcessIdiomChain(userID int64, action, previous, word string) (map[string]any, int, error) {
	action = strings.ToLower(strings.TrimSpace(action))
	previous = strings.TrimSpace(previous)
	word = strings.TrimSpace(word)
	if action == "" {
		action = "start"
	}
	bank := idiomBank
	switch action {
	case "start":
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(bank))))
		if err != nil {
			return nil, apierr.CodeToolFailed, err
		}
		start := bank[n.Int64()]
		_ = dao.RecordToolUsage(userID, "idiomchain")
		return map[string]any{
			"result":   start,
			"word":     start,
			"nextChar": string(idiomLastRune(start)),
		}, 0, nil
	case "next":
		if previous == "" || word == "" {
			return nil, apierr.CodeToolFunInvalid, errors.New("need previous and word")
		}
		if !idiomInBank(word) {
			return nil, apierr.CodeToolFunInvalid, errors.New("不在本地词库（轻量版）")
		}
		if idiomFirstRune(word) != idiomLastRune(previous) {
			return nil, apierr.CodeToolFunInvalid, fmt.Errorf("须以「%c」开头", idiomLastRune(previous))
		}
		_ = dao.RecordToolUsage(userID, "idiomchain")
		return map[string]any{
			"result":   "接龙成功：" + word,
			"word":     word,
			"ok":       true,
			"nextChar": string(idiomLastRune(word)),
		}, 0, nil
	case "hint":
		if previous == "" {
			return nil, apierr.CodeToolFunInvalid, errors.New("need previous")
		}
		need := idiomLastRune(previous)
		cands := make([]string, 0)
		for _, w := range bank {
			if idiomFirstRune(w) == need && w != previous {
				cands = append(cands, w)
			}
		}
		if len(cands) == 0 {
			return nil, apierr.CodeToolFunInvalid, errors.New("暂无提示")
		}
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(cands))))
		if err != nil {
			return nil, apierr.CodeToolFailed, err
		}
		hint := cands[n.Int64()]
		_ = dao.RecordToolUsage(userID, "idiomchain")
		return map[string]any{
			"result": "提示：" + hint,
			"word":   hint,
			"hint":   hint,
		}, 0, nil
	default:
		return nil, apierr.CodeToolFunInvalid, errors.New("unknown action")
	}
}
