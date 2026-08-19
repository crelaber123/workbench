package bindmsg_test

import (
	"encoding/json"
	"testing"

	"github.com/go-playground/validator/v10"

	"workbench/server/util/bindmsg"
)

type sampleReq struct {
	Title  string `json:"title" validate:"required"`
	Amount int64  `json:"amount" validate:"gt=0"`
	Kind   string `json:"kind" validate:"oneof=income expense"`
}

func TestFormatValidationRequired(t *testing.T) {
	v := validator.New()
	err := v.Struct(sampleReq{})
	msg := bindmsg.Format(err)
	if msg == "" || msg == "参数错误" {
		t.Fatalf("expected detailed message, got %q", msg)
	}
	if !contains(msg, "不能为空") {
		t.Fatalf("want 不能为空 in %q", msg)
	}
}

func TestFormatValidationOneof(t *testing.T) {
	v := validator.New()
	err := v.Struct(sampleReq{Title: "a", Amount: 1, Kind: "x"})
	msg := bindmsg.Format(err)
	if !contains(msg, "须为以下之一") {
		t.Fatalf("want oneof hint in %q", msg)
	}
}

func TestFormatUnmarshalType(t *testing.T) {
	var dst struct {
		Amount int64 `json:"amount"`
	}
	err := json.Unmarshal([]byte(`{"amount":"abc"}`), &dst)
	msg := bindmsg.Format(err)
	if !contains(msg, "整数") {
		t.Fatalf("want 整数 hint in %q", msg)
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(sub) == 0 ||
		(func() bool {
			for i := 0; i+len(sub) <= len(s); i++ {
				if s[i:i+len(sub)] == sub {
					return true
				}
			}
			return false
		})())
}
