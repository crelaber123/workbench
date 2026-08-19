package capture

import (
	"compress/gzip"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"unicode/utf8"
)

// MobileSafariUA helps some sites return mobile HTML.
const MobileSafariUA = "Mozilla/5.0 (iPhone; CPU iPhone OS 17_2 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.2 Mobile/15E148 Safari/604.1"

type Article struct {
	Title    string `json:"title"`
	CoverURL string `json:"coverUrl"`
	HTML     string `json:"html"`
	Text     string `json:"text"`
	FinalURL string `json:"finalUrl"`
}

var (
	scriptTagRe   = regexp.MustCompile(`(?is)<script[^>]*>.*?</script>`)
	styleTagRe    = regexp.MustCompile(`(?is)<style[^>]*>.*?</style>`)
	noscriptRe    = regexp.MustCompile(`(?is)<noscript[^>]*>.*?</noscript>`)
	iframeTagRe   = regexp.MustCompile(`(?is)<iframe[^>]*>.*?</iframe>`)
	onAttrRe      = regexp.MustCompile(`(?i)\s+on[a-z]+\s*=\s*("[^"]*"|'[^']*'|[^\s>]+)`)
	jsContentOpen = regexp.MustCompile(`(?is)<div[^>]*\bid=["']js_content["'][^>]*>`)
	articleOpen   = regexp.MustCompile(`(?is)<(article|main)[^>]*>`)
	dataSrcImgRe  = regexp.MustCompile(`(?is)<img([^>]*?)(?:\s+src=["'][^"']*["'])?([^>]*?)data-src=["']([^"']+)["']([^>]*)>`)
	dataSrcImgRe2 = regexp.MustCompile(`(?is)<img([^>]*?)data-src=["']([^"']+)["']([^>]*?)(?:\s+src=["'][^"']*["'])?([^>]*)>`)
	imgSrcRe      = regexp.MustCompile(`(?is)(<img[^>]+src=["'])([^"']+)(["'])`)
	tagStripRe    = regexp.MustCompile(`(?is)<[^>]+>`)
	wsRe          = regexp.MustCompile(`\s+`)
	styleAttrRe   = regexp.MustCompile(`(?i)\sstyle\s*=\s*("[^"]*"|'[^']*')`)
)

// FetchArticle downloads a page and extracts a readable body (微信 js_content 优先).
func FetchArticle(link string, timeoutSec int) Article {
	out := Article{FinalURL: link}
	if strings.TrimSpace(link) == "" {
		return out
	}
	client := httpClient(timeoutSec)
	req, err := http.NewRequest(http.MethodGet, link, nil)
	if err != nil {
		return out
	}
	setBrowserHeaders(req, MobileSafariUA)
	resp, err := client.Do(req)
	if err != nil {
		return out
	}
	defer resp.Body.Close()
	if resp.Request != nil && resp.Request.URL != nil {
		out.FinalURL = resp.Request.URL.String()
	}
	reader := io.Reader(resp.Body)
	if strings.Contains(strings.ToLower(resp.Header.Get("Content-Encoding")), "gzip") {
		if gr, err := gzip.NewReader(resp.Body); err == nil {
			defer gr.Close()
			reader = gr
		}
	}
	raw, err := io.ReadAll(io.LimitReader(reader, 3<<20))
	if err != nil {
		return out
	}
	page := string(raw)
	if !utf8.ValidString(page) {
		page = string([]rune(string(raw)))
	}

	meta := parseMetaFromHTML(page, out.FinalURL)
	out.Title = meta.Title
	out.CoverURL = meta.CoverURL
	if out.Title == "" {
		out.Title = meta.Title
	}

	bodyHTML := ""
	if m := jsContentOpen.FindStringIndex(page); m != nil {
		bodyHTML = extractBalancedDiv(page, m[0])
	}
	if bodyHTML == "" {
		if m := articleOpen.FindStringIndex(page); m != nil {
			bodyHTML = extractBalancedTag(page, m[0])
		}
	}
	if bodyHTML == "" && meta.Summary != "" {
		bodyHTML = "<p>" + html.EscapeString(meta.Summary) + "</p>"
	}
	bodyHTML = sanitizeArticleHTML(bodyHTML, out.FinalURL)
	out.HTML = bodyHTML
	out.Text = clipRunes(plainText(bodyHTML), 8000)
	if out.Title == "" {
		out.Title = fallbackMeta(out.FinalURL).Title
	}
	return out
}

func parseMetaFromHTML(htmlPage, finalURL string) Meta {
	meta := Meta{FinalURL: finalURL}
	meta.Title = htmlUnescape(firstSub(ogTitleRe, ogTitleRe2, htmlPage))
	meta.Summary = htmlUnescape(firstSub(ogDescRe, ogDescRe2, htmlPage))
	if meta.Summary == "" {
		meta.Summary = htmlUnescape(firstSub(nameDescRe, nameDescRe2, htmlPage))
	}
	meta.CoverURL = strings.TrimSpace(firstSub(ogImageRe, ogImageRe2, htmlPage))
	if meta.Title == "" {
		if m := msgTitleRe.FindStringSubmatch(htmlPage); len(m) > 1 {
			meta.Title = htmlUnescape(m[1])
		}
	}
	if meta.Summary == "" {
		if m := msgDescRe.FindStringSubmatch(htmlPage); len(m) > 1 {
			meta.Summary = htmlUnescape(m[1])
		}
	}
	if meta.Title == "" {
		if m := titleRe.FindStringSubmatch(htmlPage); len(m) > 1 {
			meta.Title = htmlUnescape(trimSpaceHTML(m[1]))
		}
	}
	meta.Title = strings.TrimSpace(strings.TrimSuffix(meta.Title, " - 微信公众平台"))
	meta.Title = clipRunes(meta.Title, 120)
	meta.Summary = clipRunes(meta.Summary, 500)
	return meta
}

func extractBalancedDiv(page string, start int) string {
	return extractBalancedTag(page, start)
}

func extractBalancedTag(page string, start int) string {
	if start < 0 || start >= len(page) {
		return ""
	}
	rest := page[start:]
	tagMatch := regexp.MustCompile(`(?i)^<\s*([a-z0-9]+)`).FindStringSubmatch(rest)
	if len(tagMatch) < 2 {
		return ""
	}
	tag := strings.ToLower(tagMatch[1])
	gt := strings.IndexByte(rest, '>')
	if gt < 0 {
		return ""
	}
	contentStart := start + gt + 1
	openPat := "<" + tag
	closePat := "</" + tag
	lower := strings.ToLower(page)
	depth := 1
	i := contentStart
	for i < len(page) && depth > 0 {
		relOpen := strings.Index(lower[i:], openPat)
		relClose := strings.Index(lower[i:], closePat)
		if relOpen < 0 && relClose < 0 {
			break
		}
		if relClose >= 0 && (relOpen < 0 || relClose < relOpen) {
			closeAt := i + relClose
			depth--
			if depth == 0 {
				return page[contentStart:closeAt]
			}
			end := strings.IndexByte(page[closeAt:], '>')
			if end < 0 {
				return ""
			}
			i = closeAt + end + 1
			continue
		}
		openAt := i + relOpen
		end := strings.IndexByte(page[openAt:], '>')
		if end < 0 {
			return ""
		}
		tagHTML := page[openAt : openAt+end+1]
		i = openAt + end + 1
		trimmed := strings.TrimSpace(tagHTML)
		if strings.HasSuffix(trimmed, "/>") {
			continue
		}
		// ignore other tags that merely contain the prefix (e.g. <divider)
		nameEnd := openAt + len(openPat)
		if nameEnd < len(page) {
			c := page[nameEnd]
			if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') {
				continue
			}
		}
		depth++
		if i-contentStart > 1_500_000 {
			break
		}
	}
	return ""
}

func sanitizeArticleHTML(s, baseURL string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	s = scriptTagRe.ReplaceAllString(s, "")
	s = styleTagRe.ReplaceAllString(s, "")
	s = noscriptRe.ReplaceAllString(s, "")
	s = iframeTagRe.ReplaceAllString(s, "")
	s = onAttrRe.ReplaceAllString(s, "")
	s = scrubInlineStyles(s)
	// data-src -> src
	s = dataSrcImgRe.ReplaceAllString(s, `<img$1$2 src="$3"$4>`)
	s = dataSrcImgRe2.ReplaceAllString(s, `<img$1 src="$2"$3$4>`)
	base, _ := url.Parse(baseURL)
	s = imgSrcRe.ReplaceAllStringFunc(s, func(m string) string {
		parts := imgSrcRe.FindStringSubmatch(m)
		if len(parts) < 4 {
			return m
		}
		src := strings.TrimSpace(htmlUnescape(parts[2]))
		if src == "" || strings.HasPrefix(src, "data:") {
			return m
		}
		if strings.HasPrefix(src, "/api/media/proxy") {
			return m
		}
		abs := resolveRef(base, src)
		proxied := "/api/media/proxy?u=" + url.QueryEscape(abs)
		return parts[1] + proxied + parts[3]
	})
	return s
}

func scrubInlineStyles(s string) string {
	return styleAttrRe.ReplaceAllStringFunc(s, func(attr string) string {
		// attr like: style="..." or style='...'
		eq := strings.Index(attr, "=")
		if eq < 0 {
			return ""
		}
		raw := strings.TrimSpace(attr[eq+1:])
		if len(raw) < 2 {
			return ""
		}
		quote := raw[0]
		inner := raw[1 : len(raw)-1]
		parts := strings.Split(inner, ";")
		kept := make([]string, 0, len(parts))
		for _, p := range parts {
			p = strings.TrimSpace(p)
			if p == "" {
				continue
			}
			low := strings.ToLower(p)
			if strings.HasPrefix(low, "color:") ||
				strings.HasPrefix(low, "background:") ||
				strings.HasPrefix(low, "background-color:") ||
				strings.HasPrefix(low, "background-image:") ||
				strings.HasPrefix(low, "opacity:") ||
				strings.Contains(low, "-webkit-text-fill-color") ||
				strings.HasPrefix(low, "visibility:") {
				continue
			}
			kept = append(kept, p)
		}
		if len(kept) == 0 {
			return ""
		}
		return ` style=` + string(quote) + strings.Join(kept, "; ") + string(quote)
	})
}

func resolveRef(base *url.URL, ref string) string {
	if base == nil {
		return ref
	}
	u, err := url.Parse(ref)
	if err != nil {
		return ref
	}
	return base.ResolveReference(u).String()
}

func plainText(s string) string {
	s = tagStripRe.ReplaceAllString(s, " ")
	s = html.UnescapeString(s)
	s = wsRe.ReplaceAllString(s, " ")
	return strings.TrimSpace(s)
}

// ProxyMedia fetches a remote image/media with browser-like Referer (微信图床需要).
func ProxyMedia(rawURL string, timeoutSec int) (contentType string, body []byte, err error) {
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		return "", nil, errors.New("empty url")
	}
	u, err := url.Parse(rawURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return "", nil, errors.New("invalid url")
	}
	client := httpClient(timeoutSec)
	req, err := http.NewRequest(http.MethodGet, rawURL, nil)
	if err != nil {
		return "", nil, err
	}
	// Do not set Accept-Encoding: gzip — net/http then auto-decompresses.
	req.Header.Set("User-Agent", MobileSafariUA)
	req.Header.Set("Accept", "image/avif,image/webp,image/apng,image/*,*/*;q=0.8")
	req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9,en;q=0.8")
	req.Header.Set("Cache-Control", "no-cache")
	host := strings.ToLower(u.Hostname())
	if strings.Contains(host, "qpic.cn") || strings.Contains(host, "weixin") || strings.Contains(host, "qq.com") {
		req.Header.Set("Referer", "https://mp.weixin.qq.com/")
	} else if u.Scheme != "" && u.Host != "" {
		req.Header.Set("Referer", u.Scheme+"://"+u.Host+"/")
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return "", nil, fmt.Errorf("upstream status %d", resp.StatusCode)
	}
	ct := resp.Header.Get("Content-Type")
	if ct == "" {
		ct = "application/octet-stream"
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return "", nil, err
	}
	return ct, b, nil
}
