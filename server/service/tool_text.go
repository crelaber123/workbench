package service

import (
	"bytes"
	"errors"
	"net/url"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/renderer/html"

	"workbench/server/dao"
	apierr "workbench/server/util/errors"
)

func ProcessTextStat(userID int64, raw string) (map[string]any, int, error) {
	chars := utf8.RuneCountInString(raw)
	bytesLen := len(raw)
	lines := 0
	if raw != "" {
		lines = strings.Count(raw, "\n") + 1
		if strings.HasSuffix(raw, "\n") {
			lines--
		}
		if lines == 0 {
			lines = 1
		}
	}
	words := 0
	inWord := false
	for _, r := range raw {
		if unicode.IsSpace(r) {
			inWord = false
			continue
		}
		if !inWord {
			words++
			inWord = true
		}
	}
	_ = dao.RecordToolUsage(userID, "textstat")
	return map[string]any{
		"chars": chars,
		"bytes": bytesLen,
		"words": words,
		"lines": lines,
		"result": strings.Join([]string{
			"chars=" + strconv.Itoa(chars),
			"words=" + strconv.Itoa(words),
			"lines=" + strconv.Itoa(lines),
			"bytes=" + strconv.Itoa(bytesLen),
		}, "\n"),
	}, 0, nil
}

func ProcessTextCase(userID int64, raw, mode string) (map[string]any, int, error) {
	var out string
	switch mode {
	case "upper":
		out = strings.ToUpper(raw)
	case "lower":
		out = strings.ToLower(raw)
	case "trim":
		out = strings.TrimSpace(raw)
	case "collapse":
		out = strings.Join(strings.Fields(raw), " ")
	default:
		return nil, apierr.CodeToolTextInvalid, errors.New("unknown mode")
	}
	_ = dao.RecordToolUsage(userID, "textcase")
	return map[string]any{"result": out}, 0, nil
}

func ProcessURLCodec(userID int64, raw, mode string) (map[string]any, int, error) {
	switch mode {
	case "decode":
		s, err := url.QueryUnescape(raw)
		if err != nil {
			return nil, apierr.CodeToolTextInvalid, err
		}
		_ = dao.RecordToolUsage(userID, "urlcodec")
		return map[string]any{"result": s}, 0, nil
	case "encode":
		_ = dao.RecordToolUsage(userID, "urlcodec")
		return map[string]any{"result": url.QueryEscape(raw)}, 0, nil
	default:
		return nil, apierr.CodeToolTextInvalid, errors.New("unknown mode")
	}
}

func ProcessMarkdown(userID int64, raw string) (map[string]any, int, error) {
	md := goldmark.New(
		goldmark.WithExtensions(extension.GFM),
		goldmark.WithRendererOptions(html.WithHardWraps()),
	)
	var buf bytes.Buffer
	if err := md.Convert([]byte(raw), &buf); err != nil {
		return nil, apierr.CodeToolFailed, err
	}
	_ = dao.RecordToolUsage(userID, "markdown")
	htmlOut := buf.String()
	return map[string]any{"result": htmlOut, "html": htmlOut}, 0, nil
}
