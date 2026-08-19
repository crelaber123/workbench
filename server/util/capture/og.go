package capture

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

type Meta struct {
	Title    string
	Summary  string
	CoverURL string
	FinalURL string
}

const DefaultUA = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/122.0.0.0 Safari/537.36"

var (
	ogTitleRe   = regexp.MustCompile(`(?i)<meta[^>]+property=["']og:title["'][^>]*content=["']([^"']*)["']`)
	ogTitleRe2  = regexp.MustCompile(`(?i)<meta[^>]+content=["']([^"']*)["'][^>]*property=["']og:title["']`)
	ogDescRe    = regexp.MustCompile(`(?i)<meta[^>]+property=["']og:description["'][^>]*content=["']([^"']*)["']`)
	ogDescRe2   = regexp.MustCompile(`(?i)<meta[^>]+content=["']([^"']*)["'][^>]*property=["']og:description["']`)
	nameDescRe  = regexp.MustCompile(`(?i)<meta[^>]+name=["']description["'][^>]*content=["']([^"']*)["']`)
	nameDescRe2 = regexp.MustCompile(`(?i)<meta[^>]+content=["']([^"']*)["'][^>]*name=["']description["']`)
	ogImageRe   = regexp.MustCompile(`(?i)<meta[^>]+property=["']og:image["'][^>]*content=["']([^"']*)["']`)
	ogImageRe2  = regexp.MustCompile(`(?i)<meta[^>]+content=["']([^"']*)["'][^>]*property=["']og:image["']`)
	titleRe     = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)
	msgTitleRe  = regexp.MustCompile(`msg_title\s*=\s*["']([^"']+)["']`)
	msgDescRe   = regexp.MustCompile(`msg_desc\s*=\s*["']([^"']+)["']`)
	douyinHint  = regexp.MustCompile(`(?s)【([^】]+)】`)
	xhsNoteRe   = regexp.MustCompile(`(?:复制打开小红书[，,]?\s*(?:查看笔记[！!]?)?|发布了一篇小红书笔记[，,]?快来看吧[！!]?)`)
	junkLine    = regexp.MustCompile(`(?i)(复制(此)?链接|打开抖音|打开微信|打开小红书|来自小红书|小红书网页版|长按识别|点击链接|请点击|快来看吧)`)
)

// ParseShareText extracts title/summary from pasted share copy (抖音/微信/小红书常见格式).
func ParseShareText(raw string) (title, summary string) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", ""
	}
	urls := ExtractURLs(raw)
	text := raw
	for _, u := range urls {
		text = strings.ReplaceAll(text, u, "\n")
	}
	text = xhsNoteRe.ReplaceAllString(text, "\n")
	lines := make([]string, 0, 8)
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || junkLine.MatchString(line) {
			continue
		}
		// strip leading share index like "84 " or "5.18 "
		line = stripSharePrefix(line)
		if line == "" {
			continue
		}
		lines = append(lines, line)
	}
	if len(lines) == 0 {
		return "", ""
	}
	// 抖音/小红书：【作品名】
	if m := douyinHint.FindStringSubmatch(raw); len(m) > 1 {
		title = strings.TrimSpace(m[1])
	}
	if title == "" {
		title = lines[0]
	}
	rest := lines
	if len(rest) > 0 && rest[0] == title {
		rest = rest[1:]
	} else if len(rest) > 0 && strings.Contains(rest[0], title) {
		rest = rest[1:]
	}
	if len(rest) > 0 {
		summary = strings.Join(rest, " ")
	}
	title = clipRunes(title, 120)
	summary = clipRunes(summary, 500)
	return title, summary
}

var sharePrefixRe = regexp.MustCompile(`^(\d+(?:\.\d+)?\s+|@\S+\s+)`)

func stripSharePrefix(line string) string {
	line = strings.TrimSpace(line)
	for {
		next := strings.TrimSpace(sharePrefixRe.ReplaceAllString(line, ""))
		if next == line {
			return line
		}
		line = next
	}
}

func ResolveURL(link string, timeoutSec int, userAgent string) string {
	if link == "" {
		return ""
	}
	client := httpClient(timeoutSec)
	req, err := http.NewRequest(http.MethodGet, link, nil)
	if err != nil {
		return link
	}
	setBrowserHeaders(req, userAgent)
	resp, err := client.Do(req)
	if err != nil {
		return link
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
	if resp.Request != nil && resp.Request.URL != nil {
		return resp.Request.URL.String()
	}
	return link
}

func EnrichMeta(link string, timeoutSec int, userAgent string) Meta {
	meta := Meta{FinalURL: link}
	if link == "" {
		return meta
	}
	if userAgent == "" {
		userAgent = DefaultUA
	}
	client := httpClient(timeoutSec)
	req, err := http.NewRequest(http.MethodGet, link, nil)
	if err != nil {
		return fallbackMeta(link)
	}
	setBrowserHeaders(req, userAgent)
	resp, err := client.Do(req)
	if err != nil {
		return fallbackMeta(link)
	}
	defer resp.Body.Close()
	if resp.Request != nil && resp.Request.URL != nil {
		meta.FinalURL = resp.Request.URL.String()
	}
	reader := io.Reader(resp.Body)
	if strings.Contains(strings.ToLower(resp.Header.Get("Content-Encoding")), "gzip") {
		if gr, err := gzip.NewReader(resp.Body); err == nil {
			defer gr.Close()
			reader = gr
		}
	}
	body, err := io.ReadAll(io.LimitReader(reader, 2<<20))
	if err != nil {
		fb := fallbackMeta(link)
		fb.FinalURL = meta.FinalURL
		return fb
	}
	html := string(body)
	if !utf8.ValidString(html) {
		html = string([]rune(string(body))) // best-effort
	}
	meta.Title = htmlUnescape(firstSub(ogTitleRe, ogTitleRe2, html))
	meta.Summary = htmlUnescape(firstSub(ogDescRe, ogDescRe2, html))
	if meta.Summary == "" {
		meta.Summary = htmlUnescape(firstSub(nameDescRe, nameDescRe2, html))
	}
	meta.CoverURL = strings.TrimSpace(firstSub(ogImageRe, ogImageRe2, html))
	if meta.Title == "" {
		if m := msgTitleRe.FindStringSubmatch(html); len(m) > 1 {
			meta.Title = htmlUnescape(m[1])
		}
	}
	if meta.Summary == "" {
		if m := msgDescRe.FindStringSubmatch(html); len(m) > 1 {
			meta.Summary = htmlUnescape(m[1])
		}
	}
	if meta.Title == "" {
		if m := titleRe.FindStringSubmatch(html); len(m) > 1 {
			meta.Title = htmlUnescape(trimSpaceHTML(m[1]))
		}
	}
	// 去掉微信标题尾巴
	meta.Title = strings.TrimSpace(strings.TrimSuffix(meta.Title, " - 微信公众平台"))
	meta.Title = clipRunes(meta.Title, 120)
	meta.Summary = clipRunes(meta.Summary, 500)
	if meta.Title == "" {
		fb := fallbackMeta(link)
		fb.FinalURL = meta.FinalURL
		fb.Summary = meta.Summary
		fb.CoverURL = meta.CoverURL
		return fb
	}
	return meta
}

func httpClient(timeoutSec int) *http.Client {
	if timeoutSec <= 0 {
		timeoutSec = 12
	}
	return &http.Client{
		Timeout: time.Duration(timeoutSec) * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return http.ErrUseLastResponse
			}
			setBrowserHeaders(req, DefaultUA)
			return nil
		},
	}
}

func setBrowserHeaders(req *http.Request, ua string) {
	if ua == "" {
		ua = DefaultUA
	}
	req.Header.Set("User-Agent", ua)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9,en;q=0.8")
	req.Header.Set("Accept-Encoding", "gzip")
	req.Header.Set("Cache-Control", "no-cache")
}

func firstSub(a, b *regexp.Regexp, s string) string {
	if m := a.FindStringSubmatch(s); len(m) > 1 {
		return m[1]
	}
	if m := b.FindStringSubmatch(s); len(m) > 1 {
		return m[1]
	}
	return ""
}

func trimSpaceHTML(s string) string {
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "\r", " ")
	s = regexp.MustCompile(`\s+`).ReplaceAllString(s, " ")
	return strings.TrimSpace(s)
}

func htmlUnescape(s string) string {
	s = trimSpaceHTML(s)
	replacer := strings.NewReplacer(
		"&amp;", "&",
		"&lt;", "<",
		"&gt;", ">",
		"&quot;", `"`,
		"&#39;", "'",
		"&nbsp;", " ",
	)
	return replacer.Replace(s)
}

func fallbackMeta(link string) Meta {
	u, err := url.Parse(link)
	if err != nil || u.Hostname() == "" {
		title := link
		if len(title) > 64 {
			title = title[:64]
		}
		return Meta{Title: title, FinalURL: link}
	}
	return Meta{Title: u.Hostname(), FinalURL: link}
}

func clipRunes(s string, n int) string {
	s = strings.TrimSpace(s)
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n])
}
