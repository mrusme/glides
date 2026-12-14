package runtime

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
)

func TestLogsRedactSecrets(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, handlerOptions(slog.LevelDebug)))

	logger.Debug("Session.SignIn",
		"password", "hunter2-password",
		"api_token", "hunter2-token",
		"ClientSecret", "hunter2-secret",
		"otp_code", "123456",
		"username", "vera",
		slog.Group("secrets", "aws", "hunter2-group"),
		slog.Group("request", "new_password", "hunter2-nested", "path", "/session/signin"),
	)

	logger.Info("request",
		slog.Group("request",
			"query", "page=2&token=hunter2-query&reset%5Ftoken=hunter2-encoded",
			"referer", "https://board.example/session/reset?token=hunter2-referer#top",
			slog.Group("header",
				"Referer", []string{"https://board.example/session/confirm?Token=hunter2-header"},
				"X-Original-Uri", []string{"/session/reset?token=hunter2-proxy"},
			),
		),
		slog.Group("response", slog.Group("header",
			"Location", []string{"https://github.com/login/oauth/authorize?client_id=board&state=hunter2-state"},
		)),
		"callback", "code=hunter2-not-a-url-key",
	)
	logger.Info("callback", "query", "code=hunter2-code&state=hunter2-state2&provider=github")

	out := buf.String()
	for _, value := range []string{"hunter2-password", "hunter2-token", "hunter2-secret", "hunter2-group", "hunter2-nested",
		"hunter2-query", "hunter2-encoded", "hunter2-referer", "hunter2-header", "hunter2-proxy", "hunter2-state", "hunter2-code", "123456"} {
		if strings.Contains(strings.ReplaceAll(out, "hunter2-not-a-url-key", ""), value) {
			t.Errorf("the line holds %q: %s", value, out)
		}
	}
	for _, kept := range []string{`"username":"vera"`, `"path":"/session/signin"`, `"msg":"Session.SignIn"`, `"password":"[redacted]"`,
		`page=2&token=[redacted]`, `#top`, `client_id=board`, `provider=github`, `"callback":"code=hunter2-not-a-url-key"`} {
		if !strings.Contains(out, kept) {
			t.Errorf("the line lacks %s: %s", kept, out)
		}
	}
}
