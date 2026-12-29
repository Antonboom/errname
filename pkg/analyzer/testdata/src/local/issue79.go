package local

import stderrors "errors"

var packageErr = stderrors.New("package") // want "the sentinel error name `packageErr` should conform to the `errXxx` format"
var firstErr, secondErr error             // want "the sentinel error name `firstErr` should conform to the `errXxx` format" "the sentinel error name `secondErr` should conform to the `errXxx` format"
var errPackage = stderrors.New("package")
var errFirst, errSecond error

func validate() (int, error) { return 0, nil }

func run() error {
	_, validationError := validate() // want "^the local error name `validationError` should match the pattern `\\^\\[eE\\]rr\\\\p\\{Lu\\}\\.\\*\\$` \\(check the config\\)$"
	n, validationError := validate() // Only n is new.
	_, validationError = validate()
	_, errValidation := validate()
	m, errValidation := validate()
	_, errValidation = validate()
	_, err := validate()
	_, _, _, _ = n, m, errValidation, err

	if _, validationErr := validate(); validationErr != nil { // want "^the local error name `validationErr` should match the pattern `\\^\\[eE\\]rr\\\\p\\{Lu\\}\\.\\*\\$` \\(check the config\\)$"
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
	var errFirst, SecondErr error // want "^the local error name `SecondErr` should match the pattern `\\^\\[eE\\]rr\\\\p\\{Lu\\}\\.\\*\\$` \\(check the config\\)$"
	var errThird, ErrSecond error
	var plainValue plainStruct
	_, _, _ = errFirst, SecondErr, plainValue
	_, _ = errThird, ErrSecond

	for _, itemErr := range []error{localError{}} { // want "^the local error name `itemErr` should match the pattern `\\^\\[eE\\]rr\\\\p\\{Lu\\}\\.\\*\\$` \\(check the config\\)$"
		_ = itemErr
	}
	for _, errItem := range []error{localError{}} {
		_ = errItem
	}
}

var callback = func() {
	f := func() {
		type nestedErr struct{ error }              // want "the error type name `nestedErr` should conform to the `xxxError` format"
		var nestedFailure = stderrors.New("nested") // want "^the local error name `nestedFailure` should match the pattern `\\^\\[eE\\]rr\\\\p\\{Lu\\}\\.\\*\\$` \\(check the config\\)$"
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
	const invalidCode codeError = "invalid"     // want "^the local error name `invalidCode` should match the pattern `\\^\\[eE\\]rr\\\\p\\{Lu\\}\\.\\*\\$` \\(check the config\\)$"
	type wrappedErr struct{ requestError[int] } // want "the error type name `wrappedErr` should conform to the `xxxError` format"
	const errInvalidCode codeError = "invalid"
	type wrappedError struct{ requestError[int] }
	requestValue := requestError[int]{}
	requestFailure := &requestValue // want "^the local error name `requestFailure` should match the pattern `\\^\\[eE\\]rr\\\\p\\{Lu\\}\\.\\*\\$` \\(check the config\\)$"
	errRequest := &requestValue
	_, _ = requestFailure, errRequest
}

func groupedDeclarations() {
	var readErr, writeErr error // want "^the local error name `readErr` should match the pattern `\\^\\[eE\\]rr\\\\p\\{Lu\\}\\.\\*\\$` \\(check the config\\)$" "^the local error name `writeErr` should match the pattern `\\^\\[eE\\]rr\\\\p\\{Lu\\}\\.\\*\\$` \\(check the config\\)$"
	var errRead, errWrite error
	_, _, _, _ = readErr, writeErr, errRead, errWrite

	const (
		openErr, errClose codeError = "open", "close" // want "^the local error name `openErr` should match the pattern `\\^\\[eE\\]rr\\\\p\\{Lu\\}\\.\\*\\$` \\(check the config\\)$"
		errOpen, closeErr                             // want "^the local error name `closeErr` should match the pattern `\\^\\[eE\\]rr\\\\p\\{Lu\\}\\.\\*\\$` \\(check the config\\)$"
		errOpenAgain, errCloseAgain
	)

	firstErr, secondErr := stderrors.New("first"), stderrors.New("second") // want "^the local error name `firstErr` should match the pattern `\\^\\[eE\\]rr\\\\p\\{Lu\\}\\.\\*\\$` \\(check the config\\)$" "^the local error name `secondErr` should match the pattern `\\^\\[eE\\]rr\\\\p\\{Lu\\}\\.\\*\\$` \\(check the config\\)$"
	errFirst, errSecond := stderrors.New("first"), stderrors.New("second")
	_, _, _, _ = firstErr, secondErr, errFirst, errSecond
}
