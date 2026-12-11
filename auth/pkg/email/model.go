package email

import (
	"fmt"
	"time"
)

const (
	defaultQueueSize     = 256
	maxSendAttempts      = 3
	sendTimeout          = 15 * time.Second
	retryBaseDelay       = 2 * time.Second
	shutdownDrainTimeout = 30 * time.Second
)

type jobKind int

const (
	jobConfirmation jobKind = iota
	jobReset
)

type CodePurpose int

const (
	PurposeRegistration CodePurpose = iota
	PurposeEnableTotp
	PurposeDisableTotp
)

type mailJob struct {
	kind     jobKind
	purpose  CodePurpose
	to       string
	code     string
	resetURL string
}

type Config struct {
	SMTPHost  string
	SMTPPort  string
	Username  string
	Password  string
	FromEmail string
	FromName  string
}

func buildConfirmationMessage(purpose CodePurpose, code string) (subject, body string) {
	switch purpose {
	case PurposeEnableTotp:
		return "Enable two-factor authentication",
			fmt.Sprintf(`You started enabling two-factor authentication (2FA).

Your verification code:

%s

This code expires in 10 minutes.

If this was you, enter the code to finish setup.

If you did NOT start this, do not enter the code — someone else may have access to your account. Change your password immediately, sign out of other devices, and review recent activity in your account settings.
`, code)
	case PurposeDisableTotp:
		return "Disable two-factor authentication",
			fmt.Sprintf(`You started disabling two-factor authentication (2FA).

Your verification code:

%s

This code expires in 10 minutes.

If this was you, enter the code to confirm.

If you did NOT start this, do not enter the code — your account may be compromised. Change your password immediately, sign out of other devices, and review recent activity in your account settings.
`, code)
	default:
		return "Confirm your email",
			fmt.Sprintf(`Welcome!

Your confirmation code:

%s

This code will expire in 10 minutes.

If you did not request registration, ignore this email.
`, code)
	}
}

func buildResetPasswordEmail(resetURL string) string {
	return fmt.Sprintf(
		`We received a request to reset your password.

To reset your password, click the link below:

%s

This link will expire in a limited time.

If you did not request a password reset, ignore this email.
`,
		resetURL,
	)
}
