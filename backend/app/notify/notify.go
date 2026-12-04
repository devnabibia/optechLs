// Package notify emails the shop owner when a new order arrives.
package notify

import (
	"fmt"
	"log"
	"net/smtp"
	"os"
	"strings"

	"optech/backend/app/models"
)

type Mailer struct{ Host, Port, User, Pass, To string }

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

// FromEnv returns nil (alerts off) unless SMTP_HOST is set.
func FromEnv() *Mailer {
	host := os.Getenv("SMTP_HOST")
	if host == "" {
		return nil
	}
	return &Mailer{
		Host: host,
		Port: env("SMTP_PORT", "587"),
		User: os.Getenv("SMTP_USER"),
		Pass: os.Getenv("SMTP_PASS"),
		To:   env("ALERT_EMAIL", "nangendodennis@gmail.com"),
	}
}

// NewOrder sends the alert. Call it in a goroutine so checkout is never slowed.
func (m *Mailer) NewOrder(o models.Order) {
	from := m.User
	if from == "" {
		from = "optech@localhost"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "From: Optech <%s>\r\nTo: %s\r\nSubject: New Optech order #%d (KES %d)\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=utf-8\r\n\r\n", from, m.To, o.ID, o.Total)
	fmt.Fprintf(&b, "New order #%d\nTotal: KES %d\n\nCustomer: %s\nPhone: %s\nDeliver to: %s\n\nItems:\n", o.ID, o.Total, o.Name, o.Phone, o.Address)
	for _, it := range o.Items {
		fmt.Fprintf(&b, "  - %s x %d\n", it.Name, it.Qty)
	}
	b.WriteString("\nOpen your Optech admin page (/admin) to confirm the order.\n")

	var auth smtp.Auth
	if m.User != "" {
		auth = smtp.PlainAuth("", m.User, m.Pass, m.Host)
	}
	if err := smtp.SendMail(m.Host+":"+m.Port, auth, from, []string{m.To}, []byte(b.String())); err != nil {
		log.Println("order alert email failed:", err)
		return
	}
	log.Printf("order alert sent for #%d", o.ID)
}

 
// OrderStatus notifies the shop owner when an order changes state.
func (m *Mailer) OrderStatus(o models.Order) {
	from := m.User
	if from == "" { from = "optech@localhost" }
	body := fmt.Sprintf("From: Optech <%s>\r\nTo: %s\r\nSubject: Optech order #%d: %s\r\nContent-Type: text/plain; charset=utf-8\r\n\r\nOrder #%d for %s is now %s. Total: KES %d.\n", from,m.To,o.ID,o.Status,o.ID,o.Name,o.Status,o.Total)
	var auth smtp.Auth
	if m.User != "" { auth = smtp.PlainAuth("",m.User,m.Pass,m.Host) }
	if err := smtp.SendMail(m.Host+":"+m.Port,auth,from,[]string{m.To},[]byte(body)); err != nil { log.Println("order status email failed:",err) }
}
