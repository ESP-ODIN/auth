package service

type EmailSender interface {
	SendResetEmail(to, token string) error
	SendEmailChangeConfirmation(to, token string) error
}
