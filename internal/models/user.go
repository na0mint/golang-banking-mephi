package models

import (
	"errors"
	"regexp"
	"time"
)

type User struct {
	ID           string    `json:"id"`
	Username     string    `json:"username"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
}

type RegisterRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type AuthResponse struct {
	Token string `json:"token"`
	User  *User  `json:"user"`
}

var emailRe = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

func (r *RegisterRequest) Validate() error {
	if len(r.Username) < 3 || len(r.Username) > 50 {
		return errors.New("имя пользователя должно содержать от 3 до 50 символов")
	}
	if matched := regexp.MustCompile(`^[a-zA-Z0-9_]+$`).MatchString(r.Username); !matched {
		return errors.New("имя пользователя может содержать только буквы, цифры и символ подчёркивания")
	}
	if !emailRe.MatchString(r.Email) {
		return errors.New("некорректный адрес электронной почты")
	}
	if len(r.Password) < 8 {
		return errors.New("пароль должен содержать не менее 8 символов")
	}
	return nil
}

func (r *LoginRequest) Validate() error {
	if !emailRe.MatchString(r.Email) {
		return errors.New("некорректный адрес электронной почты")
	}
	if r.Password == "" {
		return errors.New("пароль обязателен")
	}
	return nil
}
