package mails

import "go.laravel.com/mail"

type ResetPassword struct {
	Name string
	URL  string
}

func (m ResetPassword) Build() mail.Message {
	return mail.Message{Subject: "Atur ulang kata sandi Anda", View: "mails.reset-password", Data: m}
}

type Invitation struct {
	Name string
	URL  string
}

func (m Invitation) Build() mail.Message {
	return mail.Message{Subject: "Anda diundang untuk bergabung", View: "mails.invitation", Data: m}
}

type VerifyEmail struct {
	Name string
	URL  string
}

func (m VerifyEmail) Build() mail.Message {
	return mail.Message{Subject: "Verifikasi alamat email Anda", View: "mails.verify-email", Data: m}
}
