package service

import (
	"crypto/md5"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"math/big"
	"regexp"
	"strings"

	qrcode "github.com/skip2/go-qrcode"

	"workbench/server/dao"
	apierr "workbench/server/util/errors"
)

func ProcessQRCode(userID int64, raw string) (map[string]any, int, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, apierr.CodeToolQRInvalid, errors.New("empty content")
	}
	png, err := qrcode.Encode(raw, qrcode.Medium, 256)
	if err != nil {
		return nil, apierr.CodeToolFailed, err
	}
	b64 := base64.StdEncoding.EncodeToString(png)
	dataURL := "data:image/png;base64," + b64
	_ = dao.RecordToolUsage(userID, "qrcode")
	return map[string]any{"result": dataURL, "pngBase64": b64}, 0, nil
}

func ProcessHash(userID int64, raw, algo string) (map[string]any, int, error) {
	algo = strings.ToLower(strings.TrimSpace(algo))
	var sum []byte
	switch algo {
	case "md5":
		h := md5.Sum([]byte(raw))
		sum = h[:]
	case "sha1":
		h := sha1.Sum([]byte(raw))
		sum = h[:]
	case "sha256", "":
		if algo == "" {
			algo = "sha256"
		}
		h := sha256.Sum256([]byte(raw))
		sum = h[:]
	default:
		return nil, apierr.CodeToolHashInvalid, errors.New("unknown algo")
	}
	out := hex.EncodeToString(sum)
	_ = dao.RecordToolUsage(userID, "hash")
	return map[string]any{"result": out, "algo": algo}, 0, nil
}

func ProcessPassword(userID int64, length int, upper, lower, digits, symbols, excludeAmb bool) (map[string]any, int, error) {
	if length <= 0 {
		length = 16
	}
	if length > 128 {
		return nil, apierr.CodeToolPasswordInvalid, errors.New("length too large")
	}
	if !upper && !lower && !digits && !symbols {
		upper, lower, digits = true, true, true
	}
	const (
		up = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
		lo = "abcdefghijklmnopqrstuvwxyz"
		di = "0123456789"
		sy = "!@#$%^&*()-_=+[]{}?"
	)
	amb := "O0Il1"
	var pool strings.Builder
	if upper {
		pool.WriteString(up)
	}
	if lower {
		pool.WriteString(lo)
	}
	if digits {
		pool.WriteString(di)
	}
	if symbols {
		pool.WriteString(sy)
	}
	chars := pool.String()
	if excludeAmb {
		var filtered strings.Builder
		for _, r := range chars {
			if strings.ContainsRune(amb, r) {
				continue
			}
			filtered.WriteRune(r)
		}
		chars = filtered.String()
	}
	if chars == "" {
		return nil, apierr.CodeToolPasswordInvalid, errors.New("empty charset")
	}
	out := make([]byte, length)
	max := big.NewInt(int64(len(chars)))
	for i := 0; i < length; i++ {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			return nil, apierr.CodeToolFailed, err
		}
		out[i] = chars[n.Int64()]
	}
	_ = dao.RecordToolUsage(userID, "password")
	return map[string]any{"result": string(out)}, 0, nil
}

func ProcessRegex(userID int64, pattern, raw, flags string) (map[string]any, int, error) {
	pattern = strings.TrimSpace(pattern)
	if pattern == "" {
		return nil, apierr.CodeToolRegexInvalid, errors.New("empty pattern")
	}
	expr := pattern
	if strings.Contains(flags, "i") {
		expr = "(?i)" + pattern
	}
	re, err := regexp.Compile(expr)
	if err != nil {
		return nil, apierr.CodeToolRegexInvalid, err
	}
	matches := re.FindAllStringSubmatch(raw, 50)
	flat := make([]string, 0, len(matches))
	for _, m := range matches {
		if len(m) > 0 {
			flat = append(flat, m[0])
		}
	}
	_ = dao.RecordToolUsage(userID, "regex")
	return map[string]any{
		"result":  strings.Join(flat, "\n"),
		"matches": matches,
		"count":   len(matches),
	}, 0, nil
}
