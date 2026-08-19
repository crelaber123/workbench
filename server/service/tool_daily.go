package service

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"workbench/server/dao"
	apierr "workbench/server/util/errors"
)

func ProcessBMI(userID int64, heightCm, weightKg float64) (map[string]any, int, error) {
	if heightCm <= 0 || heightCm > 300 || weightKg <= 0 || weightKg > 500 {
		return nil, apierr.CodeToolDailyInvalid, errors.New("invalid height/weight")
	}
	m := heightCm / 100
	bmi := weightKg / (m * m)
	var level string
	switch {
	case bmi < 18.5:
		level = "偏瘦"
	case bmi < 24:
		level = "正常"
	case bmi < 28:
		level = "超重"
	default:
		level = "肥胖"
	}
	_ = dao.RecordToolUsage(userID, "bmi")
	return map[string]any{
		"result": fmt.Sprintf("BMI %.1f（%s）", bmi, level),
		"bmi":    math.Round(bmi*10) / 10,
		"level":  level,
	}, 0, nil
}

func ProcessMortgage(userID int64, principal, annualRate float64, years int, mode string) (map[string]any, int, error) {
	mode = strings.ToLower(strings.TrimSpace(mode))
	if mode == "" {
		mode = "equal_installment"
	}
	if principal <= 0 || years <= 0 || years > 50 || annualRate < 0 || annualRate > 100 {
		return nil, apierr.CodeToolDailyInvalid, errors.New("invalid mortgage params")
	}
	n := years * 12
	r := annualRate / 100 / 12
	var monthly, totalInterest, totalPay float64
	var detail string
	switch mode {
	case "equal_installment", "本息", "等额本息":
		mode = "equal_installment"
		if r == 0 {
			monthly = principal / float64(n)
			totalPay = principal
			totalInterest = 0
		} else {
			pow := math.Pow(1+r, float64(n))
			monthly = principal * r * pow / (pow - 1)
			totalPay = monthly * float64(n)
			totalInterest = totalPay - principal
		}
		detail = fmt.Sprintf("等额本息 · 月供 %.2f · 总利息 %.2f · 还款总额 %.2f", monthly, totalInterest, totalPay)
	case "equal_principal", "本金", "等额本金":
		mode = "equal_principal"
		base := principal / float64(n)
		first := base + principal*r
		last := base + base*r
		totalInterest = principal * r * float64(n+1) / 2
		totalPay = principal + totalInterest
		monthly = first
		detail = fmt.Sprintf("等额本金 · 首月 %.2f · 末月约 %.2f · 总利息 %.2f · 还款总额 %.2f", first, last, totalInterest, totalPay)
	default:
		return nil, apierr.CodeToolDailyInvalid, errors.New("mode must be equal_installment or equal_principal")
	}
	_ = dao.RecordToolUsage(userID, "mortgage")
	return map[string]any{
		"result":        detail,
		"monthly":       math.Round(monthly*100) / 100,
		"totalInterest": math.Round(totalInterest*100) / 100,
		"totalPay":      math.Round(totalPay*100) / 100,
		"months":        n,
		"mode":          mode,
	}, 0, nil
}

func ProcessCountdown(userID int64, date string) (map[string]any, int, error) {
	date = strings.TrimSpace(date)
	t, err := time.ParseInLocation("2006-01-02", date, time.Local)
	if err != nil {
		return nil, apierr.CodeToolDailyInvalid, errors.New("date must be YYYY-MM-DD")
	}
	now := time.Now().In(time.Local)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)
	target := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.Local)
	days := int(target.Sub(today).Hours() / 24)
	var result string
	switch {
	case days > 0:
		result = fmt.Sprintf("距 %s 还有 %d 天", date, days)
	case days < 0:
		result = fmt.Sprintf("%s 已过去 %d 天", date, -days)
	default:
		result = fmt.Sprintf("%s 就是今天", date)
	}
	_ = dao.RecordToolUsage(userID, "countdown")
	return map[string]any{"result": result, "days": days, "date": date}, 0, nil
}

var zodiacAnimals = []string{"鼠", "牛", "虎", "兔", "龙", "蛇", "马", "羊", "猴", "鸡", "狗", "猪"}

func ProcessAgeZodiac(userID int64, birthday string) (map[string]any, int, error) {
	birthday = strings.TrimSpace(birthday)
	bd, err := time.ParseInLocation("2006-01-02", birthday, time.Local)
	if err != nil {
		return nil, apierr.CodeToolDailyInvalid, errors.New("birthday must be YYYY-MM-DD")
	}
	now := time.Now().In(time.Local)
	age := now.Year() - bd.Year()
	if now.Month() < bd.Month() || (now.Month() == bd.Month() && now.Day() < bd.Day()) {
		age--
	}
	if age < 0 {
		age = 0
	}
	animal := zodiacAnimals[((bd.Year()-1900)%12+12)%12]
	star := starSign(int(bd.Month()), bd.Day())
	_ = dao.RecordToolUsage(userID, "agezodiac")
	return map[string]any{
		"result":   fmt.Sprintf("周岁 %d · 生肖%s · 星座%s", age, animal, star),
		"age":      age,
		"zodiac":   animal,
		"star":     star,
		"birthday": birthday,
	}, 0, nil
}

func starSign(month, day int) string {
	md := month*100 + day
	ranges := []struct {
		name string
		from int
		to   int
	}{
		{"摩羯座", 1222, 1231},
		{"摩羯座", 101, 119},
		{"水瓶座", 120, 218},
		{"双鱼座", 219, 320},
		{"白羊座", 321, 419},
		{"金牛座", 420, 520},
		{"双子座", 521, 621},
		{"巨蟹座", 622, 722},
		{"狮子座", 723, 822},
		{"处女座", 823, 922},
		{"天秤座", 923, 1023},
		{"天蝎座", 1024, 1122},
		{"射手座", 1123, 1221},
	}
	for _, r := range ranges {
		if md >= r.from && md <= r.to {
			return r.name
		}
	}
	return "摩羯座"
}

func ProcessWorldClock(userID int64, zones string) (map[string]any, int, error) {
	zones = strings.TrimSpace(zones)
	list := []string{}
	if zones == "" {
		list = []string{"Asia/Shanghai", "Asia/Tokyo", "America/New_York", "Europe/London", "UTC"}
	} else {
		for _, z := range strings.Split(zones, ",") {
			z = strings.TrimSpace(z)
			if z != "" {
				list = append(list, z)
			}
		}
	}
	if len(list) == 0 || len(list) > 12 {
		return nil, apierr.CodeToolDailyInvalid, errors.New("need 1-12 timezones")
	}
	now := time.Now()
	lines := make([]string, 0, len(list))
	items := make([]map[string]string, 0, len(list))
	for _, z := range list {
		loc, err := time.LoadLocation(z)
		if err != nil {
			return nil, apierr.CodeToolDailyInvalid, fmt.Errorf("unknown zone %s", z)
		}
		t := now.In(loc).Format("2006-01-02 15:04:05")
		lines = append(lines, z+"  "+t)
		items = append(items, map[string]string{"zone": z, "time": t})
	}
	_ = dao.RecordToolUsage(userID, "worldclock")
	return map[string]any{"result": strings.Join(lines, "\n"), "items": items}, 0, nil
}

func ProcessTipSplit(userID int64, bill, tipPct float64, people int) (map[string]any, int, error) {
	if bill < 0 || tipPct < 0 || tipPct > 100 || people <= 0 || people > 100 {
		return nil, apierr.CodeToolDailyInvalid, errors.New("invalid tip/split params")
	}
	tip := bill * tipPct / 100
	total := bill + tip
	each := total / float64(people)
	_ = dao.RecordToolUsage(userID, "tipsplit")
	return map[string]any{
		"result": fmt.Sprintf("小费 %.2f · 合计 %.2f · 人均 %.2f（%d 人）", tip, total, each, people),
		"tip":    math.Round(tip*100) / 100,
		"total":  math.Round(total*100) / 100,
		"each":   math.Round(each*100) / 100,
		"people": people,
	}, 0, nil
}

func ProcessWater(userID int64, intervalMin int) (map[string]any, int, error) {
	if intervalMin <= 0 {
		intervalMin = 45
	}
	if intervalMin > 24*60 {
		return nil, apierr.CodeToolDailyInvalid, errors.New("interval too long")
	}
	_ = dao.RecordToolUsage(userID, "water")
	return map[string]any{
		"result":      fmt.Sprintf("建议每 %d 分钟喝一次水", intervalMin),
		"intervalMin": intervalMin,
		"intervalSec": intervalMin * 60,
	}, 0, nil
}

func ProcessKinship(userID int64, chain string) (map[string]any, int, error) {
	chain = strings.TrimSpace(chain)
	chain = strings.ReplaceAll(chain, " ", "")
	if chain == "" {
		return nil, apierr.CodeToolDailyInvalid, errors.New("empty chain")
	}
	parts := strings.Split(chain, "的")
	cur := "我"
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" || p == "我" {
			continue
		}
		next, ok := kinshipStep(cur, p)
		if !ok {
			_ = dao.RecordToolUsage(userID, "kinship")
			return map[string]any{
				"result": fmt.Sprintf("暂无法从「%s」经「%s」继续推算（轻量规则）", cur, p),
				"title":  "",
				"ok":     false,
			}, 0, nil
		}
		cur = next
	}
	_ = dao.RecordToolUsage(userID, "kinship")
	return map[string]any{
		"result": fmt.Sprintf("%s → 应称呼：%s", chain, cur),
		"title":  cur,
		"ok":     true,
	}, 0, nil
}

func kinshipStep(from, rel string) (string, bool) {
	if v, ok := kinshipMap[from+"|"+rel]; ok {
		return v, true
	}
	return "", false
}

var kinshipMap = map[string]string{
	"我|爸爸": "爸爸", "我|父亲": "爸爸", "我|妈妈": "妈妈", "我|母亲": "妈妈",
	"我|哥哥": "哥哥", "我|弟弟": "弟弟", "我|姐姐": "姐姐", "我|妹妹": "妹妹",
	"我|儿子": "儿子", "我|女儿": "女儿", "我|老公": "老公", "我|丈夫": "老公",
	"我|老婆": "老婆", "我|妻子": "老婆",
	"爸爸|爸爸": "爷爷", "爸爸|妈妈": "奶奶", "爸爸|哥哥": "伯父", "爸爸|弟弟": "叔叔",
	"爸爸|姐姐": "姑妈", "爸爸|妹妹": "姑妈",
	"妈妈|爸爸": "外公", "妈妈|妈妈": "外婆", "妈妈|哥哥": "舅舅", "妈妈|弟弟": "舅舅",
	"妈妈|姐姐": "姨妈", "妈妈|妹妹": "姨妈",
	"哥哥|儿子": "侄子", "哥哥|女儿": "侄女", "弟弟|儿子": "侄子", "弟弟|女儿": "侄女",
	"姐姐|儿子": "外甥", "姐姐|女儿": "外甥女", "妹妹|儿子": "外甥", "妹妹|女儿": "外甥女",
	"伯父|儿子": "堂兄弟", "叔叔|儿子": "堂兄弟", "姑妈|儿子": "表兄弟", "舅舅|儿子": "表兄弟",
	"姨妈|儿子": "表兄弟", "伯父|女儿": "堂姐妹", "叔叔|女儿": "堂姐妹", "姑妈|女儿": "表姐妹",
	"舅舅|女儿": "表姐妹", "姨妈|女儿": "表姐妹",
	"老公|爸爸": "公公", "老公|妈妈": "婆婆", "老婆|爸爸": "岳父", "老婆|妈妈": "岳母",
	"儿子|儿子": "孙子", "儿子|女儿": "孙女", "女儿|儿子": "外孙", "女儿|女儿": "外孙女",
}
