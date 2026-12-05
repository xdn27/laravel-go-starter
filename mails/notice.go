package mails

import "go.laravel.com/mail"

// Notice is the email for short account notifications: a greeting, a paragraph, and an optional button.
type Notice struct {
	Subject    string
	Name       string
	Body       string
	ActionText string
	ActionURL  string
}

func (m Notice) Build() mail.Message {
	return mail.Message{Subject: m.Subject, View: "mails.notice", Data: m}
}
