package services

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/smtp"
	"os"
)

func SendVerificationEmail(to, token string) error {
	baseURL := os.Getenv("FRONTEND_URL")
	if baseURL == "" {
		baseURL = "http://localhost:8080"
	}

	link := fmt.Sprintf("%s/auth/verify-email?token=%s", baseURL, token)
	subject := "Subject: Verify your email\n"
	body := fmt.Sprintf("Click the link to verify your email:\n\n%s", link)
	message := []byte(subject + "\n" + body)

	auth := smtp.PlainAuth(
		"",
		os.Getenv("SMTP_USER"),
		os.Getenv("SMTP_PASS"),
		os.Getenv("SMTP_HOST"),
	)

	addr := fmt.Sprintf("%s:%s", os.Getenv("SMTP_HOST"), os.Getenv("SMTP_PORT"))

	err := smtp.SendMail(
		addr,
		auth,
		os.Getenv("SMTP_USER"),
		[]string{to},
		message,
	)
	if err != nil {
		fmt.Println("[Email Error]", err)
		return err
	} else {
		fmt.Println("[Email Sent] to", to)
		return nil
	}
}

// GenerateVerificationToken creates a secure random token
func GenerateVerificationToken() (string, error) {
	bytes := make([]byte, 16) // 128-bit token
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}
func SendResetPasswordEmail(email, token string) error {
	baseURL := os.Getenv("FRONTEND_URL")
	if baseURL == "" {
		baseURL = "http://localhost:8080"
	}
	link := fmt.Sprintf("%s/auth/reset-password?token=%s", baseURL, token)
	fmt.Printf("Send reset email to %s with link: %s\n", email, link)

	// Optional: Use SMTP similar to SendVerificationEmail
	auth := smtp.PlainAuth(
		"",
		os.Getenv("SMTP_USER"),
		os.Getenv("SMTP_PASS"),
		os.Getenv("SMTP_HOST"),
	)
	addr := fmt.Sprintf("%s:%s", os.Getenv("SMTP_HOST"), os.Getenv("SMTP_PORT"))
	err := smtp.SendMail(
		addr,
		auth,
		os.Getenv("SMTP_USER"),
		[]string{email},
		[]byte(fmt.Sprintf("Subject: Reset your password\n\nClick the link to reset your password:\n\n%s", link)),
	)
	if err != nil {
		fmt.Println("[Email Error]", err)
		return err
	} else {
		fmt.Println("[Email Sent] to", email)
		return nil
	}
}
