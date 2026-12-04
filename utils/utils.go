package utils

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/Masterminds/squirrel"
	"github.com/Parachurami/config"
	"github.com/skip2/go-qrcode"
	"github.com/wneessen/go-mail"
)

var Builder = squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar)

type Mailer struct {
	client *mail.Client
	from   string
}

func NewMailer() (*Mailer, error) {
	port, err := strconv.Atoi(config.SMTP_PORT)
	if err != nil {
		return nil, errors.New("Invalid smtp port")
	}
	client, err := mail.NewClient(
		config.SMTP_HOST,
		mail.WithPort(port),
		mail.WithSMTPAuth(mail.SMTPAuthPlain),
		mail.WithUsername(config.SMTP_USER),
		mail.WithPassword(config.SMTP_PASSWORD),
		mail.WithTLSPortPolicy(mail.TLSMandatory),
	)
	if err != nil {
		return nil, fmt.Errorf("create mail client: %w", err)
	}
	return &Mailer{client: client, from: config.SMTP_USER}, nil
}

func (m *Mailer) Send(to, subject, htmlBody, textBody string) error {
	msg := mail.NewMsg()
	if err := msg.FromFormat("Event manager", m.from); err != nil {
		return fmt.Errorf("provide from: %v", err)
	}
	if err := msg.To(to); err != nil {
		return fmt.Errorf("provide to: %v", err)
	}
	msg.SetDate()
	msg.SetMessageID()
	msg.Subject(subject)
	// Plain text first, HTML last: clients display the last part they can render.
	msg.SetBodyString(mail.TypeTextPlain, textBody)
	msg.AddAlternativeString(mail.TypeTextHTML, htmlBody)

	return m.client.DialAndSend(msg)
}

func GenerateQr(userId string) (string, error) {
	fileName := fmt.Sprintf("%s.png", userId)
	filePath := fmt.Sprintf("%s/%s", config.PUBLIC_QR_PATH, fileName)
	err := qrcode.WriteFile(userId, qrcode.High, 256, filePath)
	if err != nil {
		return "", err
	}
	return fileName, nil
}

// QrPNG returns the QR code for a user as PNG bytes, for embedding in emails.
func QrPNG(userId string) ([]byte, error) {
	return qrcode.Encode(userId, qrcode.High, 256)
}
