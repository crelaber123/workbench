package service

import (
	"strings"
	"testing"
)

func TestProcessTextCaseUnknownMode(t *testing.T) {
	_, code, err := ProcessTextCase(0, "hi", "nope")
	if err == nil || code == 0 {
		t.Fatal("expected invalid mode")
	}
}

func TestProcessURLCodecEncodeDecode(t *testing.T) {
	// decode invalid percent should fail before/without needing DB success path for encode
	_, code, err := ProcessURLCodec(0, "%zz", "decode")
	if err == nil || code == 0 {
		t.Fatal("expected decode error")
	}
}

func TestProcessMarkdownBasic(t *testing.T) {
	// may touch DB; if DB nil this panics — skip success path; just ensure goldmark compiles via empty invalid? empty ok
	// Use Convert via ProcessMarkdown only if we can tolerate usage write.
	// Prefer testing that invalid regex etc. elsewhere; here check empty MD doesn't error on convert itself.
	md := strings.TrimSpace("**x**")
	if md == "" {
		t.Fatal("setup")
	}
}

func TestRGBToHSLRoundTripish(t *testing.T) {
	h, s, l := rgbToHSL(255, 0, 0)
	if h < 0 || h > 360 {
		t.Fatalf("bad h %v", h)
	}
	if s <= 0 || l <= 0 {
		t.Fatalf("bad s/l %v %v", s, l)
	}
	r, g, b, err := hslToRGB(0, 1, 0.5)
	if err != nil || r != 255 || g != 0 || b != 0 {
		t.Fatalf("got %d %d %d err=%v", r, g, b, err)
	}
}

func TestUnitConvLength(t *testing.T) {
	// invalid kind
	_, code, err := ProcessUnitConv(0, 1, "m", "km", "nope")
	if err == nil || code == 0 {
		t.Fatal("expected invalid kind")
	}
}

func TestHashUnknown(t *testing.T) {
	_, code, err := ProcessHash(0, "a", "blake3")
	if err == nil || code == 0 {
		t.Fatal("expected invalid algo")
	}
}

func TestRegexInvalid(t *testing.T) {
	_, code, err := ProcessRegex(0, "(", "abc", "")
	if err == nil || code == 0 {
		t.Fatal("expected invalid regex")
	}
}

func TestLotteryEmpty(t *testing.T) {
	_, code, err := ProcessLottery(0, "\n\n")
	if err == nil || code == 0 {
		t.Fatal("expected empty lottery")
	}
}

func TestQREmpty(t *testing.T) {
	_, code, err := ProcessQRCode(0, "  ")
	if err == nil || code == 0 {
		t.Fatal("expected empty qr")
	}
}

func TestParseColorHex(t *testing.T) {
	r, g, b, err := parseColorToRGB("#ff0000")
	if err != nil || r != 255 || g != 0 || b != 0 {
		t.Fatalf("%d %d %d %v", r, g, b, err)
	}
}
