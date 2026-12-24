package logging

import (
	"bytes"
	"errors"
	"log/slog"
	"strings"
	"testing"
)

func TestRedactAttr_HidesTokenEverywhere(t *testing.T) {
	const token = "111:FAKE"
	var buf bytes.Buffer
	l := slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{ReplaceAttr: redactAttr(token)}))

	l.With("url", "bot"+token).Error("msg "+token, "err", errors.New("Post /bot"+token+"/send"), "n", 5)

	if out := buf.String(); strings.Contains(out, token) || !strings.Contains(out, "<TOKEN>") || !strings.Contains(out, `"n":5`) {
		t.Fatalf("bad log line: %s", out)
	}
}
