package service

import (
	"testing"
)

func TestProcessJSONFormat(t *testing.T) {
	// unit-level without DB usage record — call json logic via ProcessJSON may write DB;
	// keep pure check on invalid path only when DB may be nil.
	_, code, err := ProcessJSON(0, "{bad", "format")
	if err == nil || code == 0 {
		t.Fatal("expected invalid json")
	}
}
