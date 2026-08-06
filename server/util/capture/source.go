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
	if host == "" {
		lower := strings.ToLower(raw)
		if strings.Contains(lower, "douyin.com") || strings.Contains(lower, "iesdouyin.com") {
			return "douyin"
		}
		if strings.Contains(lower, "mp.weixin.qq.com") {
			return "wechat"
		}
		if strings.Contains(lower, "http://") || strings.Contains(lower, "https://") {
			return "web"
		}
		return "unknown"
	}
	if strings.Contains(host, "douyin.com") || strings.Contains(host, "iesdouyin.com") {
		return "douyin"
	}
	if strings.Contains(host, "mp.weixin.qq.com") || (strings.Contains(host, "weixin.qq.com") && strings.Contains(u.Path, "/s")) {
		return "wechat"
	}
	if strings.HasPrefix(link, "http://") || strings.HasPrefix(link, "https://") {
		return "web"
	}
	return "unknown"
}
