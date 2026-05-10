package repository

import "errors"

var (
	ErrNotFound          = errors.New("запись не найдена")
	ErrEmailExists       = errors.New("email уже существует")
	ErrUsernameExists    = errors.New("имя пользователя уже существует")
	ErrInsufficientFunds = errors.New("недостаточно средств")
)
