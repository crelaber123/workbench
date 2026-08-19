package capture

import (
	"net/url"
	"strings"
)

func DetectSource(link string, raw string) string {
	u, err := url.Parse(strings.TrimSpace(link))
	host := ""
	if err == nil {
		host = strings.ToLower(u.Hostname())
	}
	if host != "" {
		if src := sourceFromHost(host, u.Path); src != "" {
			return src
		}
		if strings.HasPrefix(link, "http://") || strings.HasPrefix(link, "https://") {
			return "web"
		}
	}
	if src := sourceFromRaw(raw); src != "" {
		return src
	}
	if strings.Contains(strings.ToLower(raw), "http://") || strings.Contains(strings.ToLower(raw), "https://") {
		return "web"
	}
	return "unknown"
}

func sourceFromHost(host, path string) string {
	if strings.Contains(host, "douyin.com") || strings.Contains(host, "iesdouyin.com") {
		return "douyin"
	}
	if strings.Contains(host, "mp.weixin.qq.com") || (strings.Contains(host, "weixin.qq.com") && strings.Contains(path, "/s")) {
		return "wechat"
	}
	if strings.Contains(host, "xiaohongshu.com") || strings.Contains(host, "xhslink.com") {
		return "xhs"
	}
	return ""
}

func sourceFromRaw(raw string) string {
	lower := strings.ToLower(raw)
	if strings.Contains(lower, "douyin.com") || strings.Contains(lower, "iesdouyin.com") {
		return "douyin"
	}
	if strings.Contains(lower, "mp.weixin.qq.com") {
		return "wechat"
	}
	if strings.Contains(lower, "xiaohongshu.com") || strings.Contains(lower, "xhslink.com") || strings.Contains(raw, "小红书") {
		return "xhs"
	}
	return ""
}
