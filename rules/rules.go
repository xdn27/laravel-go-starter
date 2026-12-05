// Package rules holds the validation rules the application uses, with Indonesian messages.
package rules

import (
	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/validation/rule"
)

var (
	Required        = rule.Required.Message("Kolom ini wajib diisi.")
	Email           = rule.Email.Message("Masukkan alamat email yang valid.")
	Confirmed       = rule.Confirmed.Message("Konfirmasi kata sandi tidak cocok.")
	Password        = hash.Password.Message("Kata sandi terlalu panjang.")
	CurrentPassword = auth.CurrentPassword.Message("Kata sandi salah.")
)

func Min(n int) rule.Check {
	return rule.Min(n).Message("Minimal :min karakter.")
}

func Max(n int) rule.Check {
	return rule.Max(n).Message("Maksimal :max karakter.")
}

func MaxItems(n int) rule.Check {
	return rule.Max(n).Message("Maksimal :max pilihan.")
}

func NotIn(values ...string) rule.Check {
	return rule.NotIn(values...).Message("Nilai ini tidak boleh digunakan.")
}

func Unique[T any]() model.UniqueRule[T] {
	return model.Unique[T]().Message("Sudah digunakan.")
}

func Exists[T any]() model.ExistsRule[T] {
	return model.Exists[T]().Message("Pilihan tidak valid.")
}
