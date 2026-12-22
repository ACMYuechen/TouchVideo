// Code scaffolded by goctl. Only init once, Safe to edit.

package account

import (
	"errors"

	"gorm.io/gorm"
)

var ErrNotFound = gorm.ErrRecordNotFound

var (
	ErrInvalid           = errors.New("invalid request")
	ErrCode              = errors.New("verification code is invalid or expired")
	ErrPasswordPolicy    = errors.New("password does not meet the length or strength requirements")
	ErrAuth              = errors.New("email or password is incorrect")
	ErrSession           = errors.New("a valid session is required")
	ErrDisabled          = errors.New("account is disabled")
	ErrChanged           = errors.New("account changed, sign in again")
	ErrRate              = errors.New("too many attempts, try again later")
	ErrDependency        = errors.New("account service is temporarily unavailable")
	ErrMail              = errors.New("verification email could not be sent")
	ErrSchoolUnavailable = errors.New("school is not available")
	ErrSchoolLocked      = errors.New("account already has an active school")
)

const (
	PurposeLogin         = "login"
	PurposeSetPassword   = "set_password"
	PurposeResetPassword = "reset_password"
)
