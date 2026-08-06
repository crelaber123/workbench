package capture

import "testing"

func TestExtractURLs(t *testing.T) {
	raw := "看这个 https://v.douyin.com/abc123/ 不错"
	urls := ExtractURLs(raw)
	if len(urls) != 1 || urls[0] != "https://v.douyin.com/abc123/" {
		t.Fatalf("got %#v", urls)
	}
}

func TestDetectSource(t *testing.T) {
	if DetectSource("https://v.douyin.com/x", "") != "douyin" {
		t.Fatal("douyin")
	}
	if DetectSource("https://mp.weixin.qq.com/s/x", "") != "wechat" {
		t.Fatal("wechat")
	}
	if DetectSource("https://example.com", "") != "web" {
		t.Fatal("web")
	}
	if DetectSource("", "纯文本") != "unknown" {
		t.Fatal("unknown")
	}
}
