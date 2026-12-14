package email

import (
	"context"

	"github.com/wneessen/go-mail"
	"xn--gckvb8fzb.com/glides/models/asyncjob"
	"xn--gckvb8fzb.com/glides/worker/targets/handler"
)

func HandlerFor[P any](
	t *Email,
	message func(payload P) handler.Message,
) handler.Handler {
	return func(ctx context.Context, job asyncjob.AsyncJob) (err error) {
		t.rt.Info("execute target", "email",
			"type", job.Type, "sub_type", job.SubType)

		payloads, err := asyncjob.Payloads[P](job)
		if err != nil {
			return err
		}

		var messages []*mail.Msg
		for _, payload := range payloads {
			var msg *mail.Msg
			m := message(payload)

			if msg, err = t.PrepareMessage(
				job.Type,
				job.SubType,
				t.def.Email.From.Email,
				m.Username,
				m.Address,
				m.Lang,
				m.Subject,
				payload,
			); err != nil {
				return err
			}
			if err = setHeaders(msg, m.Headers); err != nil {
				return err
			}

			messages = append(messages, msg)
		}

		return t.SendMessages(ctx, messages)
	}
}
