package utils

import (
	"bytes"
	"embed"
	"fmt"
	htmltemplate "html/template"
	"log"
	"net/url"
	"strings"
	texttemplate "text/template"
	"time"

	"github.com/wneessen/go-mail"
)

//go:embed templates/*
var templateFS embed.FS

// Movie logo shown at the top of the email, embedded inline as cid:logo.png.
//
//go:embed assets/email-logo.png
var emailLogo []byte

var (
	htmlTemplates = htmltemplate.Must(htmltemplate.ParseFS(templateFS, "templates/*.html"))
	textTemplates = texttemplate.Must(texttemplate.ParseFS(templateFS, "templates/*.txt"))
)

// RegistrationEmail holds the values rendered into the registration templates.
// Time, VenueAddress, EventURL and QRCode are optional; their sections are
// hidden when empty. MapsURL is filled in automatically from the venue.
type RegistrationEmail struct {
	FirstName    string
	LastName     string
	Email        string
	EventName    string
	Date         string
	Time         string
	Venue        string // venue name, e.g. "Youth Church Auditorium"
	VenueAddress string // street address shown under the venue name
	MapsURL      string
	EventURL     string
	Year         int
	QRCode       []byte // PNG bytes; embedded inline and shown in the HTML version
}

func (m *Mailer) SendRegistration(to string, data RegistrationEmail) error {
	if data.Email == "" {
		data.Email = to
	}
	if data.Year == 0 {
		data.Year = time.Now().Year()
	}
	// Accept a single "Name, street, city" string and split off the name.
	if data.VenueAddress == "" {
		if name, address, ok := strings.Cut(data.Venue, ", "); ok {
			data.Venue, data.VenueAddress = name, address
		}
	}
	if data.MapsURL == "" && data.Venue != "" {
		query := strings.TrimSuffix(data.Venue+", "+data.VenueAddress, ", ")
		data.MapsURL = "https://www.google.com/maps/search/?api=1&query=" + url.QueryEscape(query)
	}

	msg := mail.NewMsg()
	if err := msg.FromFormat(data.EventName, m.from); err != nil {
		return fmt.Errorf("set from: %w", err)
	}
	if err := msg.To(to); err != nil {
		return fmt.Errorf("set to: %w", err)
	}
	msg.Subject(fmt.Sprintf("Your seat is reserved: %s", data.EventName))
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
	// go-mail sets Content-ID to <logo.png>; the HTML template references it as cid:logo.png.
	if err := msg.EmbedReader("logo.png", bytes.NewReader(emailLogo)); err != nil {
		return fmt.Errorf("embed logo: %w", err)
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
