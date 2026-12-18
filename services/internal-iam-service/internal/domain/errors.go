package domain

import "errors"

var (
	ErrStaffNotFound      = errors.New("staff not found")
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrStaffInactive      = errors.New("staff account is deactivated")
	ErrEmailExists        = errors.New("staff email already exists")
	ErrInvalidStaffRole   = errors.New("invalid staff role")
)
