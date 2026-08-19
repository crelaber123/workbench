package service

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"workbench/server/dao"
	"workbench/server/internal/database"
	apierr "workbench/server/util/errors"
)

func ProcessJSON(userID int64, raw, mode string) (map[string]any, int, error) {
	raw = strings.TrimSpace(raw)
	var v any
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return nil, apierr.CodeToolJSONInvalid, err
	}
	out := map[string]any{"valid": true}
	switch mode {
	case "minify":
		b, err := json.Marshal(v)
		if err != nil {
			return nil, apierr.CodeToolFailed, err
		}
		out["result"] = string(b)
	case "validate":
		out["result"] = raw
	default:
		var buf bytes.Buffer
		enc := json.NewEncoder(&buf)
		enc.SetIndent("", "  ")
		if err := enc.Encode(v); err != nil {
			return nil, apierr.CodeToolFailed, err
		}
		out["result"] = strings.TrimSpace(buf.String())
	}
	_ = dao.RecordToolUsage(userID, "json")
	return out, 0, nil
}

func ProcessTimestamp(userID int64, raw, mode string) (map[string]any, int, error) {
	raw = strings.TrimSpace(raw)
	loc := time.Local
	switch mode {
	case "to_unix":
		t, err := time.ParseInLocation("2006-01-02 15:04:05", raw, loc)
		if err != nil {
			t, err = time.Parse(time.RFC3339, raw)
		}
		if err != nil {
			return nil, apierr.CodeToolTimestampInvalid, err
		}
		_ = dao.RecordToolUsage(userID, "timestamp")
		return map[string]any{"unix": t.Unix(), "result": strconv.FormatInt(t.Unix(), 10)}, 0, nil
	default:
		sec, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return nil, apierr.CodeToolTimestampInvalid, err
		}
		t := time.Unix(sec, 0).In(loc)
		_ = dao.RecordToolUsage(userID, "timestamp")
		return map[string]any{
			"unix":    sec,
			"result":  t.Format("2006-01-02 15:04:05"),
			"rfc3339": t.Format(time.RFC3339),
		}, 0, nil
	}
}

func ProcessBase64(userID int64, raw, mode string) (map[string]any, int, error) {
	raw = strings.TrimSpace(raw)
	switch mode {
	case "decode":
		b, err := base64.StdEncoding.DecodeString(raw)
		if err != nil {
			return nil, apierr.CodeToolBase64Invalid, err
		}
		_ = dao.RecordToolUsage(userID, "base64")
		return map[string]any{"result": string(b)}, 0, nil
	default:
		_ = dao.RecordToolUsage(userID, "base64")
		return map[string]any{"result": base64.StdEncoding.EncodeToString([]byte(raw))}, 0, nil
	}
}

func ProcessUUID(userID int64) (map[string]any, int, error) {
	id := uuid.NewString()
	_ = dao.RecordToolUsage(userID, "uuid")
	return map[string]any{"result": id}, 0, nil
}

func TestDB() (map[string]any, int, error) {
	gdb := database.DB()
	if gdb == nil {
		return nil, apierr.CodeSettingsDBFailed, errors.New("db not initialized")
	}
	sqlDB, err := gdb.DB()
	if err != nil {
		return nil, apierr.CodeSettingsDBFailed, err
	}
	if err := sqlDB.Ping(); err != nil {
		return nil, apierr.CodeSettingsDBFailed, err
	}
	return map[string]any{"ok": true}, 0, nil
}
