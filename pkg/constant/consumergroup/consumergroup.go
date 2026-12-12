// The reason Consumer group naming convention: is because
// <topic>.<role>-<detail>
//
// Roles:
//
//	send - per-record delivery (for example, sending the verification email)
package consumergroup

const (
	EmailVerificationSend = "email.verification.send"

	EmailVerificationSendRetry = "email.verification.send.retry"
)
