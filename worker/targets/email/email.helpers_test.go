package email

import (
	"errors"
	"testing"

	"github.com/wneessen/go-mail"
	"xn--gckvb8fzb.com/glides/errs"
)

func TestHeadersAreSetAndLineBreaksRejected(t *testing.T) {
	msg := mail.NewMsg()
	if err := setHeaders(msg, map[string]string{
		"List-Unsubscribe": "<https://example.org/unsubscribe?token=a.b>",
		"X-Board":          "test",
	}); err != nil {
		t.Fatal(err)
	}
	if got := msg.GetGenHeader(mail.Header("List-Unsubscribe")); len(got) != 1 || got[0] != "<https://example.org/unsubscribe?token=a.b>" {
		t.Errorf("List-Unsubscribe = %v", got)
	}
	if got := msg.GetGenHeader(mail.Header("X-Board")); len(got) != 1 || got[0] != "test" {
		t.Errorf("X-Board = %v", got)
	}

	for name, value := range map[string]string{
		"List-Unsubscribe":  "<https://example.org/>\r\nBcc: someone@example.org",
		"X-Board\r\nBcc":    "x",
		"X-Board: injected": "x",
		"":                  "x",
		"Bcc":               "someone@example.org",
		"from":              "other@example.org",
		"Content-Type":      "text/html",
	} {
		if err := setHeaders(mail.NewMsg(), map[string]string{name: value}); !errors.Is(err, errs.ErrMessageHeaderInvalid) {
			t.Errorf("header %q: %q = %v", name, value, err)
		}
	}
	if err := setHeaders(mail.NewMsg(), nil); err != nil {
		t.Errorf("no headers = %v", err)
	}
}
