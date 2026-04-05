package errorx

import (
	"errors"
)

type CommonError struct {
	msg  string
	code Code
	wrap error
}

func NewError(msg string, code Code) *CommonError {
	return &CommonError{msg, code, nil}
}

func Wrap(msg string, code Code, err error) *CommonError {
	return &CommonError{msg, code, err}
}

func (r *CommonError) Error() string {
	if r.wrap != nil {
		return r.msg + ": " + r.wrap.Error()
	}
	return r.msg
}

func (r *CommonError) Unwrap() error {
	return r.wrap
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
