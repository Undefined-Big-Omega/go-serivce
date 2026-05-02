package services

import (
	"crypto/tls"
	"fmt"
	"net"
	"net/smtp"
	"strings"

	"github.com/sirupsen/logrus"
)

type EmailService struct {
	host string
	port int
	user string
	pass string
	log  *logrus.Logger
}

func NewEmailService(host string, port int, user, pass string, log *logrus.Logger) *EmailService {
	return &EmailService{host: host, port: port, user: user, pass: pass, log: log}
}

func (s *EmailService) SendPaymentNotification(toEmail string, amount float64, creditID int) error {
	body := fmt.Sprintf(
		"<h2>Уведомление о платеже</h2><p>Произведено списание по кредиту <strong>#%d</strong>.</p><p>Сумма: <strong>%.2f RUB</strong></p><small>Это автоматическое уведомление — не отвечайте на него.</small>",
		creditID, amount)
	return s.send(toEmail, "Платёж по кредиту проведён", body)
}

func (s *EmailService) SendPenaltyNotification(toEmail string, penalty, total float64, creditID int) error {
	body := fmt.Sprintf(
		"<h2>Уведомление о штрафе</h2><p>По кредиту <strong>#%d</strong> начислен штраф за просрочку.</p><p>Штраф: <strong>%.2f RUB</strong></p><p>Итоговый платёж: <strong>%.2f RUB</strong></p>",
		creditID, penalty, total)
	return s.send(toEmail, "Штраф за просрочку платежа", body)
}

func (s *EmailService) send(to, subject, htmlBody string) error {
	if s.host == "" {
		s.log.WithField("to", to).Info("email skipped: SMTP not configured")
		return nil
	}

	addr := fmt.Sprintf("%s:%d", s.host, s.port)
	msg := strings.Join([]string{
		"From: " + s.user,
		"To: " + to,
		"Subject: " + subject,
		"MIME-Version: 1.0",
		"Content-Type: text/html; charset=UTF-8",
		"",
		htmlBody,
	}, "\r\n")

	tlsCfg := &tls.Config{ServerName: s.host, InsecureSkipVerify: false}
	conn, err := tls.Dial("tcp", addr, tlsCfg)
	if err != nil {
		// Fallback: plain STARTTLS
		plainConn, err2 := net.Dial("tcp", addr)
		if err2 != nil {
			s.log.WithError(err).Warnf("SMTP connect failed to %s", addr)
			return fmt.Errorf("smtp connect: %w", err2)
		}
		client, err2 := smtp.NewClient(plainConn, s.host)
		if err2 != nil {
			return fmt.Errorf("smtp client: %w", err2)
		}
		defer client.Close()
		if err2 = client.StartTLS(tlsCfg); err2 != nil {
			return fmt.Errorf("starttls: %w", err2)
		}
		return s.sendViaClient(client, to, msg)
	}

	client, err := smtp.NewClient(conn, s.host)
	if err != nil {
		return fmt.Errorf("smtp client: %w", err)
	}
	defer client.Close()
	return s.sendViaClient(client, to, msg)
}

func (s *EmailService) sendViaClient(client *smtp.Client, to, msg string) error {
	auth := smtp.PlainAuth("", s.user, s.pass, s.host)
	if err := client.Auth(auth); err != nil {
		return fmt.Errorf("smtp auth: %w", err)
	}
	if err := client.Mail(s.user); err != nil {
		return fmt.Errorf("smtp mail from: %w", err)
	}
	if err := client.Rcpt(to); err != nil {
		return fmt.Errorf("smtp rcpt: %w", err)
	}
	w, err := client.Data()
	if err != nil {
		return fmt.Errorf("smtp data: %w", err)
	}
	defer w.Close()
	if _, err := fmt.Fprint(w, msg); err != nil {
		return fmt.Errorf("smtp write: %w", err)
	}
	s.log.WithField("to", to).Info("email sent")
	return nil
}
