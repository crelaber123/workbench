package capture

import (
	"strings"
	"testing"
)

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
	if DetectSource("https://www.xiaohongshu.com/explore/abc", "") != "xhs" {
		t.Fatal("xhs explore")
	}
	if DetectSource("http://xhslink.com/m/AbCd", "") != "xhs" {
		t.Fatal("xhslink")
	}
	if DetectSource("", "复制打开小红书，看看笔记") != "xhs" {
		t.Fatal("xhs raw")
	}
	if DetectSource("https://example.com", "") != "web" {
		t.Fatal("web")
	}
	if DetectSource("", "纯文本") != "unknown" {
		t.Fatal("unknown")
	}
}

func TestParseShareTextDouyin(t *testing.T) {
	raw := "5.18 复制打开抖音，看看【春天的花】的作品 https://v.douyin.com/AbC123/ 你好"
	title, _ := ParseShareText(raw)
	if title != "春天的花" {
		t.Fatalf("title=%q", title)
	}
}

func TestParseShareTextWechat(t *testing.T) {
	raw := "如何做好个人知识管理\n一篇讲清楚笔记方法\nhttps://mp.weixin.qq.com/s/abcdefg"
	title, summary := ParseShareText(raw)
	if title != "如何做好个人知识管理" {
		t.Fatalf("title=%q", title)
	}
	if !strings.Contains(summary, "笔记方法") {
		t.Fatalf("summary=%q", summary)
	}
}

func TestParseShareTextXHSBracket(t *testing.T) {
	raw := "84 【周末探店｜这家咖啡绝了】 http://xhslink.com/m/AbCdEf 来自小红书网页版"
	title, _ := ParseShareText(raw)
	if title != "周末探店｜这家咖啡绝了" {
		t.Fatalf("title=%q", title)
	}
}

func TestParseShareTextXHSCopyOpen(t *testing.T) {
	raw := "复制打开小红书，查看笔记！超好用的收纳技巧 https://www.xiaohongshu.com/explore/6655abcd"
	title, _ := ParseShareText(raw)
	if title != "超好用的收纳技巧" {
		t.Fatalf("title=%q", title)
	}
}
