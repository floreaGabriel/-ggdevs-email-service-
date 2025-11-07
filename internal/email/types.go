package email

// SendRequest represents an email sending request
type SendRequest struct {
	To      []string `json:"to"`      // List of recipient emails
	Subject string   `json:"subject"` // Email subject
	Body    string   `json:"body"`    // Email body (plain text for now)
	CC      []string `json:"cc"`      // Optional: CC recipients
	BCC     []string `json:"bcc"`     // Optional: BCC recipients
}

// SendResponse represents the response after sending an email
type SendResponse struct {
	Success   bool   `json:"success"`
	MessageID string `json:"message_id,omitempty"`
	Error     string `json:"error,omitempty"`
}

// Validate checks if the send request is valid
func (r *SendRequest) Validate() error {
	if len(r.To) == 0 {
		return ErrNoRecipients
	}
	if r.Subject == "" {
		return ErrEmptySubject
	}
	if r.Body == "" {
		return ErrEmptyBody
	}
	// Basic email validation
	for _, email := range r.To {
		if !isValidEmail(email) {
			return ErrInvalidEmail
		}
	}
	for _, email := range r.CC {
		if !isValidEmail(email) {
			return ErrInvalidEmail
		}
	}
	for _, email := range r.BCC {
		if !isValidEmail(email) {
			return ErrInvalidEmail
		}
	}
	return nil
}

// isValidEmail performs basic email validation
func isValidEmail(email string) bool {
	if len(email) < 3 {
		return false
	}
	atIndex := -1
	for i, c := range email {
		if c == '@' {
			if atIndex != -1 {
				return false // Multiple @ symbols
			}
			atIndex = i
		}
	}
	// Must have @ and it shouldn't be first or last character
	return atIndex > 0 && atIndex < len(email)-1
}
