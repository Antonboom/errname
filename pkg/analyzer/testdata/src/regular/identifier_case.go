package regular

import "errors"

var _badName = errors.New("bad")     // want "the sentinel error name `_badName` should conform to the `errXxx` format"
var ǅinvalidName = errors.New("bad") // want "the sentinel error name `ǅinvalidName` should conform to the `errXxx` format"
var éBadName = errors.New("bad")     // want "the sentinel error name `éBadName` should conform to the `errXxx` format"
var ÉbadName = errors.New("bad")     // want "the sentinel error name `ÉbadName` should conform to the `ErrXxx` format"

var errBadName = errors.New("bad")
var errInvalidName = errors.New("bad")
var errÉbadName = errors.New("bad")
var ErrÉbadName = errors.New("bad")

type _badType struct{ error } // want "the error type name `_badType` should conform to the `xxxError` format"
type badTypeError struct{ error }

type _badArray []error // want "the error type name `_badArray` should conform to the `xxxErrors` or `xxxError` format"

func (_badArray) Error() string { return "" }

type badArrayErrors []error

func (badArrayErrors) Error() string { return "" }
