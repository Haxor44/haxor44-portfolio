package mailer

import (
	"fmt"
	"net/mail"
	"net/smtp"
	"strings"
)

// Mailer sends contact-form notifications over SMTP. It is deliberately
// dependency-free (net/smtp) since a portfolio contact form doesn't need
// more than plain-text notification email.
type Mailer struct {
	Host     string
	Port     string
	User     string
	Password string
	ToEmail  string
}

func New(host, port, user, password, toEmail string) *Mailer {
	return &Mailer{Host: host, Port: port, User: user, Password: password, ToEmail: toEmail}
}

// Configured reports whether enough SMTP settings are present to attempt sending.
func (m *Mailer) Configured() bool {
	return m.Host != "" && m.User != "" && m.Password != "" && m.ToEmail != ""
}

// SendContactNotification emails the site owner about a new contact form
// submission. Callers should check Configured() first if they need to
// distinguish "skipped, SMTP not set up" from "sent"; this always attempts
// to send and only returns an error for an actual send failure.
func (m *Mailer) SendContactNotification(fromName, fromEmail, subject, body string) error {
	if !m.Configured() {
		return fmt.Errorf("mailer: SMTP not configured")
	}

	addr := fmt.Sprintf("%s:%s", m.Host, m.Port)
	auth := smtp.PlainAuth("", m.User, m.Password, m.Host)

	// Subject and the visitor's email go into mail headers, so strip line
	// breaks: otherwise a visitor could inject extra headers or recipients.
	subject = oneLine(subject)
	if subject == "" {
		subject = "New portfolio contact message"
	}

	// Reply-To lets you answer the visitor directly from your inbox. Only
	// set it when the address they typed actually parses as an address.
	replyTo := ""
	if addr, err := mail.ParseAddress(oneLine(fromEmail)); err == nil {
		replyTo = fmt.Sprintf("Reply-To: %s\r\n", addr.Address)
	}

	msg := fmt.Appendf(nil,
		"To: %s\r\nFrom: %s\r\n%sSubject: %s\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\nFrom: %s <%s>\r\n\r\n%s\r\n",
		m.ToEmail, m.User, replyTo, subject, fromName, fromEmail, body,
	)

	if err := smtp.SendMail(addr, auth, m.User, []string{m.ToEmail}, msg); err != nil {
		return fmt.Errorf("mailer: send failed: %w", err)
	}
	return nil
}

// oneLine collapses CR/LF (and surrounding whitespace) to single spaces so a
// value is safe to place in a mail header.
func oneLine(s string) string {
	return strings.Join(strings.Fields(strings.NewReplacer("\r", " ", "\n", " ").Replace(s)), " ")
}
