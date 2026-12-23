package local

import stderrors "errors"

var packageErr = stderrors.New("package") // want "the sentinel error name `packageErr` should conform to the `errXxx` format"
var firstErr, secondErr error             // want "the sentinel error name `firstErr` should conform to the `errXxx` format" "the sentinel error name `secondErr` should conform to the `errXxx` format"

func validate() (int, error) { return 0, nil }

func run() error {
	_, validationError := validate() // want "the local error name `validationError` should conform to the `errXxx` format"
	n, validationError := validate() // Only n is new.
	_, validationError = validate()
	_, errValidation := validate()
	_, err := validate()
	_, _, _ = n, errValidation, err

	if _, validationErr := validate(); validationErr != nil { // want "the local error name `validationErr` should conform to the `errXxx` format"
		return validationErr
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
	)
	var errFirst, SecondErr error // want "the local error name `SecondErr` should conform to the `ErrXxx` format"
	var plainValue plainStruct
	_, _, _ = errFirst, SecondErr, plainValue

	for _, itemErr := range []error{localError{}} { // want "the local error name `itemErr` should conform to the `errXxx` format"
		_ = itemErr
	}
}

var callback = func() {
	f := func() {
		type nestedErr struct{ error }              // want "the error type name `nestedErr` should conform to the `xxxError` format"
		var nestedFailure = stderrors.New("nested") // want "the local error name `nestedFailure` should conform to the `errXxx` format"
		_ = nestedFailure
	}
	f()
}

type codeError string

func (e codeError) Error() string { return string(e) }

type requestError[T any] struct{ value T }

func (*requestError[T]) Error() string { return "request" }

func typedErrors() {
	const invalidCode codeError = "invalid"     // want "the local error name `invalidCode` should conform to the `errXxx` format"
	type wrappedErr struct{ requestError[int] } // want "the error type name `wrappedErr` should conform to the `xxxError` format"
	requestValue := requestError[int]{}
	requestFailure := &requestValue // want "the local error name `requestFailure` should conform to the `errXxx` format"
	_ = requestFailure
}
