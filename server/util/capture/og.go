package capture

import (
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

type Meta struct {
	Title    string
	CoverURL string
}

var (
	ogTitleRe = regexp.MustCompile(`(?i)<meta[^>]+property=["']og:title["'][^>]+content=["']([^"']+)["']`)
	ogTitleRe2 = regexp.MustCompile(`(?i)<meta[^>]+content=["']([^"']+)["'][^>]+property=["']og:title["']`)
	ogImageRe = regexp.MustCompile(`(?i)<meta[^>]+property=["']og:image["'][^>]+content=["']([^"']+)["']`)
	ogImageRe2 = regexp.MustCompile(`(?i)<meta[^>]+content=["']([^"']+)["'][^>]+property=["']og:image["']`)
	titleRe   = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)
)

func EnrichMeta(link string, timeoutSec int, userAgent string) Meta {
	meta := Meta{}
	if link == "" {
		return meta
	}
	if timeoutSec <= 0 {
		timeoutSec = 8
	}
	if userAgent == "" {
		userAgent = "Workbench/1.0"
	}
	client := &http.Client{
		Timeout: time.Duration(timeoutSec) * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 8 {
				return http.ErrUseLastResponse
			}
			return nil
		},
	}
	req, err := http.NewRequest(http.MethodGet, link, nil)
	if err != nil {
		return fallbackMeta(link)
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := client.Do(req)
	if err != nil {
		return fallbackMeta(link)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return fallbackMeta(link)
	}
	html := string(body)
	if m := firstSub(ogTitleRe, ogTitleRe2, html); m != "" {
		meta.Title = trimSpaceHTML(m)
	}
	if m := firstSub(ogImageRe, ogImageRe2, html); m != "" {
		meta.CoverURL = strings.TrimSpace(m)
	}
	if meta.Title == "" {
		if m := titleRe.FindStringSubmatch(html); len(m) > 1 {
			meta.Title = trimSpaceHTML(m[1])
		}
	}
	if meta.Title == "" {
		return fallbackMeta(link)
	}
	return meta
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
	return strings.TrimSpace(s)
}

func fallbackMeta(link string) Meta {
	u, err := url.Parse(link)
	if err != nil || u.Hostname() == "" {
		title := link
		if len(title) > 64 {
			title = title[:64]
		}
		return Meta{Title: title}
	}
	return Meta{Title: u.Hostname()}
}
