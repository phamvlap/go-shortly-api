package mailer

import (
	"bytes"
	"context"
	"embed"
	"html/template"

	"github.com/resend/resend-go/v4"
)

type Resend struct {
	client        *resend.Client
	fromEmail     string
	emailTemplate *template.Template
}

//go:embed templates/*.html
var templateFS embed.FS

func NewResend(apiKey string, fromEmail string) (*Resend, error) {
	emailTemplate, err := template.ParseFS(templateFS, "templates/*.html")
	if err != nil {
		return nil, err
	}

	return &Resend{
		client:        resend.NewClient(apiKey),
		fromEmail:     fromEmail,
		emailTemplate: emailTemplate,
	}, nil
}

var _ Mailer = (*Resend)(nil)

type verificationEmailData struct {
	Token string
}

func (m *Resend) SendRegistrationVerificationEmail(ctx context.Context, email string, token string) error {
	data := verificationEmailData{
		Token: token,
	}

	var htmlBody bytes.Buffer
	if err := m.emailTemplate.ExecuteTemplate(&htmlBody, "registration_verification.html", data); err != nil {
		return err
	}

	params := &resend.SendEmailRequest{
		From:    m.fromEmail,
		To:      []string{email},
		Subject: "Verify your email",
		Html:    htmlBody.String(),
	}
	_, err := m.client.Emails.SendWithContext(ctx, params)
	return err
}

func (m *Resend) SendPasswordResetEmail(ctx context.Context, email string, token string) error {
	data := verificationEmailData{
		Token: token,
	}

	var htmlBody bytes.Buffer
	if err := m.emailTemplate.ExecuteTemplate(&htmlBody, "password_reset.html", data); err != nil {
		return err
	}

	params := &resend.SendEmailRequest{
		From:    m.fromEmail,
		To:      []string{email},
		Subject: "Reset your password",
		Html:    htmlBody.String(),
	}
	_, err := m.client.Emails.SendWithContext(ctx, params)
	return err
}
