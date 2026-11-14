package mailer

import (
	"bytes"
	"context"
	"embed"
	"html/template"

	"github.com/resend/resend-go/v4"
)

type ResendMailer struct {
	client        *resend.Client
	fromEmail     string
	emailTemplate *template.Template
}

//go:embed templates/*.html
var templateFS embed.FS

func NewResendMailer(apiKey string, fromEmail string) (*ResendMailer, error) {
	emailTemplate, err := template.ParseFS(templateFS, "templates/*.html")
	if err != nil {
		return nil, err
	}

	return &ResendMailer{
		client:        resend.NewClient(apiKey),
		fromEmail:     fromEmail,
		emailTemplate: emailTemplate,
	}, nil
}

var _ Mailer = (*ResendMailer)(nil)

type verificationEmailData struct {
	Token string
}

func (m *ResendMailer) SendRegistrationVerificationEmail(ctx context.Context, email string, token string) error {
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
