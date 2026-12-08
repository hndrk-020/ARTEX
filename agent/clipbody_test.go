package agent

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"strings"
	"testing"

	"github.com/Autumn-27/artex/llmrec"
)

func TestConnectionLogOmitsProviderSecrets(t *testing.T) {
	var logs bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	t.Cleanup(func() { slog.SetDefault(old) })

	_, capture := llmrec.NewCapture(context.Background())
	body := capture.TeeResponse(401, io.NopCloser(strings.NewReader("private-provider-response")))
	_, _ = io.Copy(io.Discard, body)
	_ = body.Close()
	logTestConnection(Config{BaseURL: "https://example.test/private-provider-path"}, capture)

	got := logs.String()
	if !strings.Contains(got, "status=401") || strings.Contains(got, "private-provider") {
		t.Fatalf("unexpected connection log: %s", got)
	}
}
