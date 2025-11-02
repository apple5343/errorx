package errorx

import (
	"errors"
)

type CommonError struct {
	msg  string
	code Code
}

func NewError(msg string, code Code) *CommonError {
	return &CommonError{msg, code}
}

func (r *CommonError) Error() string {
	return r.msg
}

func (r *CommonError) Code() Code {
	return r.code
}

func IsCommonError(err error) bool {
	var ce *CommonError
	return errors.As(err, &ce)
}

func ToCommonError(err error) (*CommonError, bool) {
	var ce *CommonError
	if !errors.As(err, &ce) {
		return nil, false
	}

	return ce, true
}
