package email

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/wneessen/go-mail"
	"xn--gckvb8fzb.com/glides/errs"
	"xn--gckvb8fzb.com/glides/models/asyncjob"
)

func (t *Email) PrepareMessage(
	jobType asyncjob.JobType,
	jobSubType asyncjob.JobSubType,
	envFrom string,
	rcptUsername string,
	rcptAddress string,
	lang string,
	subject string,
	data any,
) (message *mail.Msg, err error) {
	message = mail.NewMsg()

	if err = message.EnvelopeFrom(envFrom); err != nil {
		return nil, err
	}

	if err = message.FromFormat(
		t.def.Email.From.Name,
		t.def.Email.From.Email,
	); err != nil {
		return nil, err
	}

	if err = message.AddToFormat(
		rcptUsername,
		rcptAddress,
	); err != nil {
		return nil, err
	}

	message.SetMessageID()
	message.SetDate()
	message.SetBulk()
	message.Subject(subject)

	item, err := t.tmplCache.TemplatesFor(
		jobType,
		jobSubType,
		lang,
	)
	if err != nil {
		return nil, err
	}

	if err = message.SetBodyTextTemplate(
		item.TextTmpl,
		data,
	); err != nil {
		return nil, err
	}

	if err = message.AddAlternativeHTMLTemplate(
		item.HTMLTmpl,
		data,
	); err != nil {
		return nil, err
	}

	return message, nil
}

var reservedHeaders = []string{
	"bcc", "cc", "content-transfer-encoding", "content-type", "date", "from",
	"message-id", "mime-version", "precedence", "reply-to", "return-path",
	"sender", "subject", "to",
}

func setHeaders(message *mail.Msg, headers map[string]string) error {
	for _, name := range slices.Sorted(maps.Keys(headers)) {
		value := headers[name]
		if name == "" || strings.ContainsAny(name, "\r\n:\t ") || strings.ContainsAny(value, "\r\n") ||
			slices.Contains(reservedHeaders, strings.ToLower(name)) {
			return fmt.Errorf("%w: %q", errs.ErrMessageHeaderInvalid, name)
		}
		message.SetGenHeader(mail.Header(name), value)
	}
	return nil
}

func (t *Email) SendMessages(
	ctx context.Context,
	messages []*mail.Msg,
) (err error) {
	t.rt.Debug("execute", "send", "count", len(messages))

	client, err := mail.NewClient(
		t.def.Email.SMTPServer,
		mail.WithSMTPAuth(mail.SMTPAuthType(t.def.Email.SMTPAuthType)),
		mail.WithTLSPolicy(mail.TLSPolicy(t.def.Email.SMTPTLSPolicy)),
		mail.WithUsername(t.def.Email.SMTPUsername),
		mail.WithPassword(t.def.Email.SMTPPassword),
	)
	if err != nil {
		return err
	}

	return client.DialAndSendWithContext(ctx, messages...)
}
