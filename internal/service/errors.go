package service

import "errors"

var (
	ErrInvalidPassword    = errors.New("password hash failed")
	ErrIncorrectPassword  = errors.New("incorrect password")
	ErrEmailAlreadyExists = errors.New("email already exists")
	ErrInvalidEmail       = errors.New("invalid email")
)
