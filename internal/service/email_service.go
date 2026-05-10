package service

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

func (s *EmailService) SendPaymentNotification(to string, amount float64) error {
	body := fmt.Sprintf(`<h1>Платеж проведен</h1><p>Сумма: <strong>%.2f RUB</strong></p>`, amount)
	return s.send(to, "Платеж успешно проведен", body)
}

func (s *EmailService) SendCreditIssuedNotification(to string, amount, rate float64, months int) error {
	body := fmt.Sprintf(
		`<h1>Кредит оформлен</h1><p>Сумма: <strong>%.2f RUB</strong></p><p>Ставка: <strong>%.2f%%</strong></p><p>Срок: <strong>%d мес.</strong></p>`,
		amount, rate, months,
	)
	return s.send(to, "Кредит успешно оформлен", body)
}

func (s *EmailService) SendOverdueNotification(to string, amount float64) error {
	body := fmt.Sprintf(
		`<h1>Просроченный платеж</h1><p>Сумма с штрафом: <strong>%.2f RUB</strong></p>`,
		amount,
	)
	return s.send(to, "Просроченный платеж по кредиту", body)
}

func (s *EmailService) send(to, subject, htmlBody string) error {
	addr := net.JoinHostPort(s.host, fmt.Sprintf("%d", s.port))

	msg := strings.Join([]string{
		fmt.Sprintf("From: %s", s.user),
		fmt.Sprintf("To: %s", to),
		fmt.Sprintf("Subject: %s", subject),
		"MIME-Version: 1.0",
		`Content-Type: text/html; charset="UTF-8"`,
		"",
		htmlBody,
	}, "\r\n")

	tlsCfg := &tls.Config{ServerName: s.host}
	conn, err := tls.Dial("tcp", addr, tlsCfg)
	if err != nil {
		// fallback to plain connection for port 587
		plainConn, plainErr := net.Dial("tcp", addr)
		if plainErr != nil {
			s.log.WithError(err).Error("Ошибка подключения к SMTP")
			return fmt.Errorf("подключение к SMTP: %w", err)
		}
		client, clientErr := smtp.NewClient(plainConn, s.host)
		if clientErr != nil {
			return fmt.Errorf("SMTP-клиент: %w", clientErr)
		}
		defer client.Close()
		if err := client.StartTLS(tlsCfg); err != nil {
			s.log.WithError(err).Warn("STARTTLS не поддерживается, отправка без TLS")
		}
		auth := smtp.PlainAuth("", s.user, s.pass, s.host)
		if err := client.Auth(auth); err != nil {
			return fmt.Errorf("аутентификация SMTP: %w", err)
		}
		if err := client.Mail(s.user); err != nil {
			return err
		}
		if err := client.Rcpt(to); err != nil {
			return err
		}
		wc, err := client.Data()
		if err != nil {
			return err
		}
		defer wc.Close()
		_, err = fmt.Fprint(wc, msg)
		return err
	}

	client, err := smtp.NewClient(conn, s.host)
	if err != nil {
		return fmt.Errorf("SMTP-клиент: %w", err)
	}
	defer client.Close()

	auth := smtp.PlainAuth("", s.user, s.pass, s.host)
	if err := client.Auth(auth); err != nil {
		return fmt.Errorf("аутентификация SMTP: %w", err)
	}
	if err := client.Mail(s.user); err != nil {
		return err
	}
	if err := client.Rcpt(to); err != nil {
		return err
	}
	wc, err := client.Data()
	if err != nil {
		return err
	}
	defer wc.Close()
	_, err = fmt.Fprint(wc, msg)
	if err != nil {
		s.log.WithError(err).Error("Ошибка отправки письма")
		return err
	}
	s.log.WithField("to", to).Info("Письмо отправлено")
	return nil
}
