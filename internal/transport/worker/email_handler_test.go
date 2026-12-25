package worker

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/hibiken/asynq"
	"github.com/phamvlap/shortly-api/internal/application/ports"
)

type spyMailer struct {
	called    bool
	gotCtx    context.Context
	gotEmail  string
	gotToken  string
	returnErr error
}

func (m *spyMailer) SendRegistrationVerificationEmail(ctx context.Context, toEmail string, token string) error {
	m.called = true
	m.gotCtx = ctx
	m.gotEmail = toEmail
	m.gotToken = token
	return m.returnErr
}

func (m *spyMailer) SendPasswordResetEmail(ctx context.Context, toEmail string, token string) error {
	m.called = true
	m.gotCtx = ctx
	m.gotEmail = toEmail
	m.gotToken = token
	return m.returnErr
}

func TestEmailHandler_HandleSendRegisterVerificationEmailTask(t *testing.T) {
	t.Run("unmarshals payload and invokes mailer with context", func(t *testing.T) {
		m := &spyMailer{}
		h := NewEmailHandler(m)

		raw, _ := json.Marshal(ports.RegisterVerificationEmailPayload{
			Email: "alice@example.com",
			Token: "654321",
		})
		task := asynq.NewTask("email:send_register_verification", raw)

		type ctxKey string
		ctx := context.WithValue(context.Background(), ctxKey("trace"), "t-1")
		if err := h.HandleSendRegisterVerificationEmailTask(ctx, task); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !m.called || m.gotEmail != "alice@example.com" || m.gotToken != "654321" || m.gotCtx.Value(ctxKey("trace")) != "t-1" {
			t.Fatalf("unexpected mailer invocation: %+v", m)
		}
	})

	t.Run("returns unmarshal error without calling mailer on invalid JSON", func(t *testing.T) {
		m := &spyMailer{}
		h := NewEmailHandler(m)

		task := asynq.NewTask("email:send_register_verification", []byte("{invalid-json"))
		if err := h.HandleSendRegisterVerificationEmailTask(context.Background(), task); err == nil {
			t.Fatal("expected unmarshal error")
		}
		if m.called {
			t.Fatal("expected mailer not to be called on bad payload")
		}
	})

	t.Run("propagates mailer error for Asynq retry", func(t *testing.T) {
		sendErr := errors.New("resend 503")
		m := &spyMailer{returnErr: sendErr}
		h := NewEmailHandler(m)

		raw, _ := json.Marshal(ports.RegisterVerificationEmailPayload{Email: "a@b.com", Token: "111111"})
		task := asynq.NewTask("email:send_register_verification", raw)

		if err := h.HandleSendRegisterVerificationEmailTask(context.Background(), task); !errors.Is(err, sendErr) {
			t.Fatalf("expected %v, got %v", sendErr, err)
		}
	})
}

func TestEmailHandler_HandleSendPasswordResetEmailTask(t *testing.T) {
	t.Run("unmarshals payload and invokes mailer", func(t *testing.T) {
		m := &spyMailer{}
		h := NewEmailHandler(m)

		raw, _ := json.Marshal(ports.PasswordResetEmailPayload{
			Email: "bob@example.com",
			Token: "987654",
		})
		task := asynq.NewTask("email:send_password_reset", raw)

		if err := h.HandleSendPasswordResetEmailTask(context.Background(), task); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !m.called || m.gotEmail != "bob@example.com" || m.gotToken != "987654" {
			t.Fatalf("unexpected mailer invocation: %+v", m)
		}
	})

	t.Run("returns unmarshal error on invalid JSON", func(t *testing.T) {
		m := &spyMailer{}
		h := NewEmailHandler(m)

		task := asynq.NewTask("email:send_password_reset", []byte("{bad"))
		if err := h.HandleSendPasswordResetEmailTask(context.Background(), task); err == nil || m.called {
			t.Fatalf("expected unmarshal error without mailer call")
		}
	})
}
