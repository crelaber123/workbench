package service

import "testing"

func TestProcessDiceInvalid(t *testing.T) {
	_, code, err := ProcessDice(0, 100, 6)
	if err == nil || code == 0 {
		t.Fatal("expected invalid")
	}
}

func TestProcessRPSInvalid(t *testing.T) {
	_, code, err := ProcessRPS(0, "lizard")
	if err == nil || code == 0 {
		t.Fatal("expected invalid")
	}
}

func TestProcessNumberGuessRange(t *testing.T) {
	_, code, err := ProcessNumberGuess(0, "start", 10, 5, 0, 0)
	if err == nil || code == 0 {
		t.Fatal("expected invalid range")
	}
}

func TestProcessBMI(t *testing.T) {
	out, code, err := ProcessBMI(0, 170, 65)
	if err != nil || code != 0 {
		t.Fatalf("err=%v code=%d", err, code)
	}
	bmi, _ := out["bmi"].(float64)
	if bmi < 20 || bmi > 25 {
		t.Fatalf("unexpected bmi %v", bmi)
	}
}

func TestProcessMortgage(t *testing.T) {
	out, code, err := ProcessMortgage(0, 1_000_000, 3.5, 30, "equal_installment")
	if err != nil || code != 0 {
		t.Fatalf("err=%v code=%d", err, code)
	}
	m, _ := out["monthly"].(float64)
	if m <= 0 {
		t.Fatalf("monthly %v", m)
	}
}

func TestProcessKinship(t *testing.T) {
	out, code, err := ProcessKinship(0, "爸爸的姐姐")
	if err != nil || code != 0 {
		t.Fatalf("err=%v code=%d", err, code)
	}
	if out["title"] != "姑妈" {
		t.Fatalf("got %#v", out["title"])
	}
}

func TestProcessCountdownBadDate(t *testing.T) {
	_, code, err := ProcessCountdown(0, "2026/01/01")
	if err == nil || code == 0 {
		t.Fatal("expected bad date")
	}
}
