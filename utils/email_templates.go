package utils

import (
	"bytes"
	"embed"
	"fmt"
	htmltemplate "html/template"
	"log"
	texttemplate "text/template"
	"time"

	"github.com/wneessen/go-mail"
)

//go:embed templates/*
var templateFS embed.FS

var (
	htmlTemplates = htmltemplate.Must(htmltemplate.ParseFS(templateFS, "templates/*.html"))
	textTemplates = texttemplate.Must(texttemplate.ParseFS(templateFS, "templates/*.txt"))
)

// RegistrationEmail holds the values rendered into the registration templates.
// Time and EventURL are optional; their sections are hidden when empty.
type RegistrationEmail struct {
	FirstName string
	Email     string
	EventName string
	Date      string
	Time      string
	Venue     string
	EventURL  string
	Year      int
	QRCode    []byte // PNG bytes; embedded inline and shown in the HTML version
}

func (m *Mailer) SendRegistration(to string, data RegistrationEmail) error {
	if data.Email == "" {
		data.Email = to
	}
	if data.Year == 0 {
		data.Year = time.Now().Year()
	}

	msg := mail.NewMsg()
	if err := msg.FromFormat(data.EventName, m.from); err != nil {
		return fmt.Errorf("set from: %w", err)
	}
	if err := msg.To(to); err != nil {
		return fmt.Errorf("set to: %w", err)
	}
	msg.Subject(fmt.Sprintf("You're registered for %s", data.EventName))
	msg.SetDate()
	msg.SetMessageID()

	// In multipart/alternative, mail clients display the LAST part they can render,
	// so the plain-text part must come first and the HTML part last.
	if err := msg.SetBodyTextTemplate(textTemplates.Lookup("registration.txt"), data); err != nil {
		return fmt.Errorf("render text template: %w", err)
	}
	if err := msg.AddAlternativeHTMLTemplate(htmlTemplates.Lookup("registration.html"), data); err != nil {
		return fmt.Errorf("render html template: %w", err)
	}
	if len(data.QRCode) > 0 {
		// go-mail sets Content-ID to <qrcode.png>; the HTML template references it as cid:qrcode.png.
		if err := msg.EmbedReader("qrcode.png", bytes.NewReader(data.QRCode)); err != nil {
			return fmt.Errorf("embed qr code: %w", err)
		}
	}

	err := m.client.DialAndSend(msg)
	log.Println(err)
	return err
}
