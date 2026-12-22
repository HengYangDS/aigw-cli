package terminal

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestExecuteRendersARefusalAndRunsASuccessThroughTheCallback(t *testing.T) {
	var refusal bytes.Buffer
	if code := Execute("tool  sub", &refusal, func(*Renderer) error { return errors.New("bad input") }); code != 1 ||
		!strings.Contains(refusal.String(), "tool  sub  failed") || !strings.Contains(refusal.String(), "bad input") {
		t.Fatalf("refusal code=%d output=%q", code, refusal.String())
	}
	var success bytes.Buffer
	if code := Execute("tool  sub", &success, func(renderer *Renderer) error {
		renderer.Title("tool  sub", "done")
		return nil
	}); code != 0 || !strings.Contains(success.String(), "tool  sub  done") {
		t.Fatalf("success code=%d output=%q", code, success.String())
	}
}
