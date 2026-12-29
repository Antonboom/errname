package local

import stderrors "errors"

var packageErr = stderrors.New("package") // want "the sentinel error name `packageErr` should conform to the `errXxx` format"
var firstErr, secondErr error             // want "the sentinel error name `firstErr` should conform to the `errXxx` format" "the sentinel error name `secondErr` should conform to the `errXxx` format"
var errPackage = stderrors.New("package")
var errFirst, errSecond error

func validate() (int, error) { return 0, nil }

func run() error {
	_, validationError := validate() // want "\\Qthe local error name `validationError` should match the pattern `^[eE]rr\\p{Lu}.*$` (check the config)\\E"
	n, validationError := validate() // Only n is new.
	_, validationError = validate()
	_, errValidation := validate()
	m, errValidation := validate()
	_, errValidation = validate()
	_, err := validate()
	_, _, _, _ = n, m, errValidation, err

	if _, validationErr := validate(); validationErr != nil { // want "\\Qthe local error name `validationErr` should match the pattern `^[eE]rr\\p{Lu}.*$` (check the config)\\E"
		return validationErr
	}
	if _, errValidation := validate(); errValidation != nil {
		return errValidation
	}
	return validationError
}

type validator struct{}

func (validator) check() {
	type (
		localErr    struct{ error } // want "the error type name `localErr` should conform to the `xxxError` format"
		localError  struct{ error }
		plainStruct struct{ failure error }
		aliasErr    = localError // want "the error type name `aliasErr` should conform to the `xxxError` format"
		aliasError  = localError
	)
	var errFirst, SecondErr error // want "\\Qthe local error name `SecondErr` should match the pattern `^[eE]rr\\p{Lu}.*$` (check the config)\\E"
	var errThird, ErrSecond error
	var plainValue plainStruct
	_, _, _ = errFirst, SecondErr, plainValue
	_, _ = errThird, ErrSecond

	for _, itemErr := range []error{localError{}} { // want "\\Qthe local error name `itemErr` should match the pattern `^[eE]rr\\p{Lu}.*$` (check the config)\\E"
		_ = itemErr
	}
	for _, errItem := range []error{localError{}} {
		_ = errItem
	}
}

var callback = func() {
	f := func() {
		type nestedErr struct{ error }              // want "the error type name `nestedErr` should conform to the `xxxError` format"
		var nestedFailure = stderrors.New("nested") // want "\\Qthe local error name `nestedFailure` should match the pattern `^[eE]rr\\p{Lu}.*$` (check the config)\\E"
		type nestedError struct{ error }
		var errNested = stderrors.New("nested")
		_, _ = nestedFailure, errNested
	}
	f()
}

type codeError string

func (e codeError) Error() string { return string(e) }

type requestError[T any] struct{ value T }

func (*requestError[T]) Error() string { return "request" }

func typedErrors() {
	const invalidCode codeError = "invalid"     // want "\\Qthe local error name `invalidCode` should match the pattern `^[eE]rr\\p{Lu}.*$` (check the config)\\E"
	type wrappedErr struct{ requestError[int] } // want "the error type name `wrappedErr` should conform to the `xxxError` format"
	const errInvalidCode codeError = "invalid"
	type wrappedError struct{ requestError[int] }
	requestValue := requestError[int]{}
	requestFailure := &requestValue // want "\\Qthe local error name `requestFailure` should match the pattern `^[eE]rr\\p{Lu}.*$` (check the config)\\E"
	errRequest := &requestValue
	_, _ = requestFailure, errRequest
}

func groupedDeclarations() {
	var readErr, writeErr error // want "\\Qthe local error name `readErr` should match the pattern `^[eE]rr\\p{Lu}.*$` (check the config)\\E" "\\Qthe local error name `writeErr` should match the pattern `^[eE]rr\\p{Lu}.*$` (check the config)\\E"
	var errRead, errWrite error
	_, _, _, _ = readErr, writeErr, errRead, errWrite

	const (
		openErr, errClose codeError = "open", "close" // want "\\Qthe local error name `openErr` should match the pattern `^[eE]rr\\p{Lu}.*$` (check the config)\\E"
		errOpen, closeErr                             // want "\\Qthe local error name `closeErr` should match the pattern `^[eE]rr\\p{Lu}.*$` (check the config)\\E"
		errOpenAgain, errCloseAgain
	)

	firstErr, secondErr := stderrors.New("first"), stderrors.New("second") // want "\\Qthe local error name `firstErr` should match the pattern `^[eE]rr\\p{Lu}.*$` (check the config)\\E" "\\Qthe local error name `secondErr` should match the pattern `^[eE]rr\\p{Lu}.*$` (check the config)\\E"
	errFirst, errSecond := stderrors.New("first"), stderrors.New("second")
	_, _, _, _ = firstErr, secondErr, errFirst, errSecond
}
