package service

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"

	"workbench/server/dao"
	apierr "workbench/server/util/errors"
)

func ProcessPomodoro(userID int64, action string) (map[string]any, int, error) {
	if action == "" {
		action = "start"
	}
	switch action {
	case "start", "reset", "config":
	default:
		return nil, apierr.CodeToolFailed, errors.New("unknown action")
	}
	_ = dao.RecordToolUsage(userID, "pomodoro")
	return map[string]any{
		"workSec":  25 * 60,
		"breakSec": 5 * 60,
		"result":   "work=25m break=5m",
	}, 0, nil
}

func ProcessLottery(userID int64, raw string) (map[string]any, int, error) {
	lines := strings.Split(raw, "\n")
	opts := make([]string, 0, len(lines))
	for _, line := range lines {
		s := strings.TrimSpace(line)
		if s != "" {
			opts = append(opts, s)
		}
	}
	if len(opts) == 0 {
		return nil, apierr.CodeToolLotteryInvalid, errors.New("empty options")
	}
	n, err := rand.Int(rand.Reader, big.NewInt(int64(len(opts))))
	if err != nil {
		return nil, apierr.CodeToolFailed, err
	}
	pick := opts[n.Int64()]
	_ = dao.RecordToolUsage(userID, "lottery")
	return map[string]any{"result": pick, "index": n.Int64(), "total": len(opts)}, 0, nil
}

func ProcessUnitConv(userID int64, value float64, from, to, kind string) (map[string]any, int, error) {
	from = strings.ToLower(strings.TrimSpace(from))
	to = strings.ToLower(strings.TrimSpace(to))
	kind = strings.ToLower(strings.TrimSpace(kind))

	var base float64
	switch kind {
	case "length":
		// meters
		factors := map[string]float64{
			"m": 1, "km": 1000, "cm": 0.01, "mm": 0.001,
			"in": 0.0254, "ft": 0.3048, "mi": 1609.344,
		}
		bf, ok1 := factors[from]
		tf, ok2 := factors[to]
		if !ok1 || !ok2 {
			return nil, apierr.CodeToolUnitInvalid, errors.New("unknown length unit")
		}
		base = value * bf
		out := base / tf
		_ = dao.RecordToolUsage(userID, "unitconv")
		return map[string]any{"result": formatFloat(out), "value": out}, 0, nil
	case "weight":
		// kilograms
		factors := map[string]float64{
			"kg": 1, "g": 0.001, "mg": 0.000001, "lb": 0.45359237, "oz": 0.028349523125,
		}
		bf, ok1 := factors[from]
		tf, ok2 := factors[to]
		if !ok1 || !ok2 {
			return nil, apierr.CodeToolUnitInvalid, errors.New("unknown weight unit")
		}
		base = value * bf
		out := base / tf
		_ = dao.RecordToolUsage(userID, "unitconv")
		return map[string]any{"result": formatFloat(out), "value": out}, 0, nil
	case "temp", "temperature":
		c, err := toCelsius(value, from)
		if err != nil {
			return nil, apierr.CodeToolUnitInvalid, err
		}
		out, err := fromCelsius(c, to)
		if err != nil {
			return nil, apierr.CodeToolUnitInvalid, err
		}
		_ = dao.RecordToolUsage(userID, "unitconv")
		return map[string]any{"result": formatFloat(out), "value": out}, 0, nil
	default:
		return nil, apierr.CodeToolUnitInvalid, errors.New("unknown kind")
	}
}

func toCelsius(v float64, from string) (float64, error) {
	switch from {
	case "c", "celsius":
		return v, nil
	case "f", "fahrenheit":
		return (v - 32) * 5 / 9, nil
	case "k", "kelvin":
		return v - 273.15, nil
	default:
		return 0, errors.New("unknown temp unit")
	}
}

func fromCelsius(c float64, to string) (float64, error) {
	switch to {
	case "c", "celsius":
		return c, nil
	case "f", "fahrenheit":
		return c*9/5 + 32, nil
	case "k", "kelvin":
		return c + 273.15, nil
	default:
		return 0, errors.New("unknown temp unit")
	}
}

func formatFloat(v float64) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return "0"
	}
	return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.8f", v), "0"), ".")
}

func ProcessColor(userID int64, raw, mode string) (map[string]any, int, error) {
	raw = strings.TrimSpace(raw)
	mode = strings.ToLower(strings.TrimSpace(mode))
	r, g, b, err := parseColorToRGB(raw)
	if err != nil {
		return nil, apierr.CodeToolColorInvalid, err
	}
	h, s, l := rgbToHSL(r, g, b)
	hex := fmt.Sprintf("#%02X%02X%02X", r, g, b)
	rgb := fmt.Sprintf("rgb(%d, %d, %d)", r, g, b)
	hsl := fmt.Sprintf("hsl(%.0f, %.0f%%, %.0f%%)", h, s*100, l*100)
	var result string
	switch mode {
	case "hex":
		result = hex
	case "rgb":
		result = rgb
	case "hsl":
		result = hsl
	default:
		result = hex + "\n" + rgb + "\n" + hsl
	}
	_ = dao.RecordToolUsage(userID, "color")
	return map[string]any{
		"result": result,
		"hex":    hex,
		"rgb":    rgb,
		"hsl":    hsl,
		"r":      r, "g": g, "b": b,
	}, 0, nil
}

func parseColorToRGB(raw string) (int, int, int, error) {
	raw = strings.TrimSpace(raw)
	lower := strings.ToLower(raw)
	if strings.HasPrefix(lower, "#") {
		h := strings.TrimPrefix(lower, "#")
		if len(h) == 3 {
			h = string([]byte{h[0], h[0], h[1], h[1], h[2], h[2]})
		}
		if len(h) != 6 {
			return 0, 0, 0, errors.New("bad hex")
		}
		var n int64
		n, err := parseHex6(h)
		if err != nil {
			return 0, 0, 0, err
		}
		return int(n >> 16), int((n >> 8) & 0xff), int(n & 0xff), nil
	}
	if strings.HasPrefix(lower, "rgb") {
		inside := raw
		if i := strings.Index(raw, "("); i >= 0 {
			inside = raw[i+1:]
		}
		inside = strings.TrimSuffix(strings.TrimSpace(inside), ")")
		parts := strings.Split(inside, ",")
		if len(parts) < 3 {
			return 0, 0, 0, errors.New("bad rgb")
		}
		ri, err1 := atoiClamp(parts[0], 0, 255)
		gi, err2 := atoiClamp(parts[1], 0, 255)
		bi, err3 := atoiClamp(parts[2], 0, 255)
		if err1 != nil || err2 != nil || err3 != nil {
			return 0, 0, 0, errors.New("bad rgb")
		}
		return ri, gi, bi, nil
	}
	if strings.HasPrefix(lower, "hsl") {
		inside := raw
		if i := strings.Index(raw, "("); i >= 0 {
			inside = raw[i+1:]
		}
		inside = strings.TrimSuffix(strings.TrimSpace(inside), ")")
		parts := strings.Split(inside, ",")
		if len(parts) < 3 {
			return 0, 0, 0, errors.New("bad hsl")
		}
		hh, err1 := parseFloat(strings.TrimSpace(parts[0]))
		ss, err2 := parsePercent(parts[1])
		ll, err3 := parsePercent(parts[2])
		if err1 != nil || err2 != nil || err3 != nil {
			return 0, 0, 0, errors.New("bad hsl")
		}
		return hslToRGB(hh, ss, ll)
	}
	// bare hex without #
	if len(raw) == 6 || len(raw) == 3 {
		return parseColorToRGB("#" + raw)
	}
	return 0, 0, 0, errors.New("unsupported color")
}

func parseHex6(h string) (int64, error) {
	var n int64
	for i := 0; i < 6; i++ {
		c := h[i]
		var v byte
		switch {
		case c >= '0' && c <= '9':
			v = c - '0'
		case c >= 'a' && c <= 'f':
			v = c - 'a' + 10
		case c >= 'A' && c <= 'F':
			v = c - 'A' + 10
		default:
			return 0, errors.New("bad hex")
		}
		n = n<<4 | int64(v)
	}
	return n, nil
}

func atoiClamp(s string, lo, hi int) (int, error) {
	s = strings.TrimSpace(s)
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, err
	}
	if n < lo || n > hi {
		return 0, errors.New("out of range")
	}
	return n, nil
}

func parseFloat(s string) (float64, error) {
	return strconv.ParseFloat(strings.TrimSpace(s), 64)
}

func parsePercent(s string) (float64, error) {
	s = strings.TrimSpace(s)
	s = strings.TrimSuffix(s, "%")
	f, err := parseFloat(s)
	if err != nil {
		return 0, err
	}
	if f > 1 {
		f = f / 100
	}
	return f, nil
}

func rgbToHSL(r, g, b int) (h, s, l float64) {
	rf := float64(r) / 255
	gf := float64(g) / 255
	bf := float64(b) / 255
	max := math.Max(rf, math.Max(gf, bf))
	min := math.Min(rf, math.Min(gf, bf))
	l = (max + min) / 2
	if max == min {
		return 0, 0, l
	}
	d := max - min
	if l > 0.5 {
		s = d / (2 - max - min)
	} else {
		s = d / (max + min)
	}
	switch max {
	case rf:
		h = (gf - bf) / d
		if gf < bf {
			h += 6
		}
	case gf:
		h = (bf-rf)/d + 2
	default:
		h = (rf-gf)/d + 4
	}
	h *= 60
	return h, s, l
}

func hslToRGB(h, s, l float64) (int, int, int, error) {
	if s == 0 {
		v := int(math.Round(l * 255))
		return v, v, v, nil
	}
	h = math.Mod(h, 360)
	if h < 0 {
		h += 360
	}
	c := (1 - math.Abs(2*l-1)) * s
	x := c * (1 - math.Abs(math.Mod(h/60, 2)-1))
	m := l - c/2
	var rf, gf, bf float64
	switch {
	case h < 60:
		rf, gf, bf = c, x, 0
	case h < 120:
		rf, gf, bf = x, c, 0
	case h < 180:
		rf, gf, bf = 0, c, x
	case h < 240:
		rf, gf, bf = 0, x, c
	case h < 300:
		rf, gf, bf = x, 0, c
	default:
		rf, gf, bf = c, 0, x
	}
	return int(math.Round((rf + m) * 255)), int(math.Round((gf + m) * 255)), int(math.Round((bf + m) * 255)), nil
}
