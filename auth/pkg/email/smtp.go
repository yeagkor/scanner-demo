package email

import (
	"context"
	"fmt"
	"net/smtp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/yeagkor/scanner-demo/internal/logger"
)

type SMTPEmailWorker struct {
	cfg *Config
	log *logger.Logger

	queue chan mailJob

	cancel context.CancelFunc
	wg     sync.WaitGroup
}

func NewSMTPEmailWorker(cfg *Config, log *logger.Logger) *SMTPEmailWorker {
	return &SMTPEmailWorker{
		cfg:   cfg,
		log:   log,
		queue: make(chan mailJob, defaultQueueSize),
	}
}

func (w *SMTPEmailWorker) Start(parent context.Context) {
	ctx, cancel := context.WithCancel(parent)
	w.cancel = cancel

	w.wg.Add(1)
	go w.run(ctx)
}

func (w *SMTPEmailWorker) Stop() {
	if w.cancel != nil {
		w.cancel()
	}

	w.wg.Wait()
}

func (w *SMTPEmailWorker) SendConfirmationCode(ctx context.Context, email, code string, purpose CodePurpose) error {
	const op = "email.SMTPEmailWorker.SendConfirmationCode"

	if strings.TrimSpace(email) == "" {
		return fmt.Errorf("%s: empty recipient", op)
	}

	return w.enqueue(ctx, mailJob{
		kind:    jobConfirmation,
		purpose: purpose,
		to:      email,
		code:    code,
	})
}

func (w *SMTPEmailWorker) SendResetURL(ctx context.Context, email, url string) error {
	const op = "email.SMTPEmailWorker.SendResetURL"

	if strings.TrimSpace(email) == "" {
		return fmt.Errorf("%s: empty recipient", op)
	}

	return w.enqueue(ctx, mailJob{
		kind:     jobReset,
		to:       email,
		resetURL: url,
	})
}

func (w *SMTPEmailWorker) enqueue(ctx context.Context, job mailJob) error {
	const op = "email.SMTPEmailWorker.enqueue"

	select {
	case <-ctx.Done():
		return fmt.Errorf("%s: %w", op, ctx.Err())
	case w.queue <- job:
		return nil
	default:
		return fmt.Errorf("%s: queue is full", op)
	}
}

func (w *SMTPEmailWorker) run(ctx context.Context) {
	defer w.wg.Done()

	for {
		select {
		case <-ctx.Done():
			return
		case job := <-w.queue:
			w.sendWithRetries(job)
		}
	}
}

func (w *SMTPEmailWorker) sendWithRetries(job mailJob) {
	const op = "smtp.worker.sendWithRetries"

	var lastErr error

	for attempt := 1; attempt <= maxSendAttempts; attempt++ {
		sendCtx, cancel := context.WithTimeout(context.Background(), sendTimeout)
		lastErr = w.sendOnce(sendCtx, job)
		cancel()

		if lastErr == nil {
			return
		}

		w.log.Error(fmt.Sprintf("%s: %v", op, lastErr))

		if attempt < maxSendAttempts {
			delay := retryBaseDelay * time.Duration(attempt)
			time.Sleep(delay)
		}
	}

	if job.kind == jobConfirmation {
		w.log.Error(fmt.Sprintf("%s: failed to send code(%s) to %s", op, job.code, job.to))
	} else {
		w.log.Error(fmt.Sprintf("%s: failed to send reset url(%s) to %s", op, job.resetURL, job.to))
	}
}

func (w *SMTPEmailWorker) sendOnce(ctx context.Context, job mailJob) error {
	const op = "email.SMTPEmailWorker.sendOnce"

	subject, body, err := w.buildMessage(job)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	msg := w.formatMessage(job.to, subject, body)

	done := make(chan error, 1)
	go func() {
		done <- smtp.SendMail(
			w.smtpAddr(),
			w.smtpAuth(),
			w.cfg.FromEmail,
			[]string{job.to},
			msg,
		)
	}()

	select {
	case <-ctx.Done():
		return fmt.Errorf("%s: %w", op, ctx.Err())
	case err := <-done:
		if err != nil {
			return fmt.Errorf("%s: smtp send: %w", op, err)
		}
		return nil
	}
}

func (w *SMTPEmailWorker) buildMessage(job mailJob) (subject, body string, err error) {
	switch job.kind {
	case jobConfirmation:
		subject, body := buildConfirmationMessage(job.purpose, job.code)
		return subject, body, nil
	case jobReset:
		return "Reset your password", buildResetPasswordEmail(job.resetURL), nil
	default:
		return "", "", fmt.Errorf("unknown job kind: %d", job.kind)
	}
}

func (w *SMTPEmailWorker) formatMessage(to, subject, body string) []byte {
	fromHeader := fmt.Sprintf("%s <%s>", w.cfg.FromName, w.cfg.FromEmail)

	return []byte(fmt.Sprintf(
		"From: %s\r\n"+
			"To: %s\r\n"+
			"Subject: %s\r\n"+
			"MIME-Version: 1.0\r\n"+
			"Content-Type: text/plain; charset=\"utf-8\"\r\n"+
			"\r\n%s",
		fromHeader,
		to,
		subject,
		body,
	))
}

func (w *SMTPEmailWorker) smtpAddr() string {
	port := w.cfg.SMTPPort
	if _, err := strconv.Atoi(port); err != nil {
		port = "587"
	}

	return fmt.Sprintf("%s:%s", w.cfg.SMTPHost, port)
}

func (w *SMTPEmailWorker) smtpAuth() smtp.Auth {
	return smtp.PlainAuth("", w.cfg.Username, w.cfg.Password, w.cfg.SMTPHost)
}
