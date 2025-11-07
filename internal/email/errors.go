package email

import "errors"

var (
	// ErrNoRecipients is returned when no recipients are provided
	ErrNoRecipients = errors.New("no recipients provided")

	// ErrEmptySubject is returned when subject is empty
	ErrEmptySubject = errors.New("subject cannot be empty")

	// ErrEmptyBody is returned when body is empty
	ErrEmptyBody = errors.New("body cannot be empty")

	// ErrInvalidEmail is returned when email format is invalid
	ErrInvalidEmail = errors.New("invalid email address")

	// ErrSendFailed is returned when email sending fails
	ErrSendFailed = errors.New("failed to send email")
)
