package services

import (
	"fmt"
	"html/template"
	"os"
	"strings"

	"github.com/resend/resend-go/v4"
)

type EmailService struct {
	Client      *resend.Client
	FromEmail   string
	FrontendURL string
}

func NewEmailService() *EmailService {
	apiKey := os.Getenv("RESEND_API_KEY")
	fromEmail := os.Getenv("RESEND_FROM_EMAIL")
	frontendURL := os.Getenv("FRONTEND_URL")

	if apiKey == "" {
		panic("RESEND_API_KEY is not configured")
	}

	if fromEmail == "" {
		panic("RESEND_FROM_EMAIL is not configured")
	}

	if frontendURL == "" {
		panic("FRONTEND_URL is not configured")
	}

	return &EmailService{
		Client:      resend.NewClient(apiKey),
		FromEmail:   fromEmail,
		FrontendURL: strings.TrimRight(frontendURL, "/"),
	}
}

func (s *EmailService) SendPasswordResetEmail(
	toEmail string,
	resetToken string,
) error {

	resetURL := fmt.Sprintf(
		"%s/reset-password?token=%s",
		s.FrontendURL,
		template.URLQueryEscaper(resetToken),
	)

	htmlBody := fmt.Sprintf(`
		<div style="font-family: Arial, sans-serif; max-width: 600px; margin: auto; padding: 24px;">
			<h2>Reset Your AlgoLogic Password</h2>

			<p>We received a request to reset your AlgoLogic account password.</p>

			<p>Click the button below to create a new password:</p>

			<a href="%s"
			   style="display: inline-block; padding: 12px 24px;
			   background-color: #eab308; color: #000;
			   text-decoration: none; border-radius: 6px;">
				Reset Password
			</a>

			<p>This link expires in 30 minutes.</p>

			<p>If you did not request a password reset, you can ignore this email.</p>

			<p>Regards,<br>AlgoLogic Team</p>
		</div>
	`, resetURL)

	params := &resend.SendEmailRequest{
		From:    s.FromEmail,
		To:      []string{toEmail},
		Subject: "Reset Your AlgoLogic Password",
		Html:    htmlBody,
		Text: fmt.Sprintf(
			"Reset your AlgoLogic password using this link: %s\nThis link expires in 30 minutes.",
			resetURL,
		),
	}

	_, err := s.Client.Emails.Send(params)

	if err != nil {
		return fmt.Errorf("failed to send password reset email: %w", err)
	}

	return nil
}
