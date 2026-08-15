package sample

import "errors"

var ErrInvalid = errors.New("invalid logsampler value")

func Validate(e LogEvent) error {
	if e.ID == "" { return ErrInvalid }
	if e.Priority < 0 { return ErrInvalid }
	return nil
}
