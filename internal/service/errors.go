package service

import "errors"

var (
    ErrInvalidPassword    = errors.New("invalid password")
    ErrEmailAlreadyExists = errors.New("email already exists")
    ErrInvalidEmail       = errors.New("invalid email")
)
