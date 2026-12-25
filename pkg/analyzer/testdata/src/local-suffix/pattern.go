package localsuffix

import "errors"

var ErrRead = errors.New("read")
var ReadErr = errors.New("read") // want "the sentinel error name `ReadErr` should conform to the `ErrXxx` format"

type listErrors []error

func (listErrors) Error() string { return "" }

type pairErrors [2]error

func (pairErrors) Error() string { return "" }

type codeError string

func (codeError) Error() string { return "" }

func run(errRead error) (ErrResult error) { // want "the local error name `errRead` should conform to the `xxxErr` format" "the local error name `ErrResult` should conform to the `XxxErr` format"
	var errWrite, writeErr error     // want "the local error name `errWrite` should conform to the `xxxErr` format"
	const errCode codeError = "code" // want "the local error name `errCode` should conform to the `xxxErr` format"
	const codeErr codeError = "code"
	errParse := errors.New("parse") // want "the local error name `errParse` should conform to the `xxxErr` format"
	parseErr := errors.New("parse")
	_, _, _, _ = errWrite, writeErr, errParse, parseErr
	return errRead
}

func validRun(readErr error) (ResultErr error) {
	err := readErr
	_ = err
	return readErr
}

func controlFlow(value any) {
	for _, errLoop := range []error{} { // want "the local error name `errLoop` should conform to the `xxxErr` format"
		_ = errLoop
	}
	for _, loopErr := range []error{} {
		_ = loopErr
	}
	switch errCase := value.(type) { // want "the local error name `errCase` should conform to the `xxxErr` format"
	case error:
		_ = errCase
	case codeError:
		_ = errCase
	}
	switch caseErr := value.(type) {
	case error:
		_ = caseErr
	case codeError:
		_ = caseErr
	}
}

func localTypes() {
	type localList = listErrors // want "the error type name `localList` should conform to the `xxxErrors` or `xxxError` format"
	type localListErrors = listErrors
	type localListError = listErrors
	type LocalPair = pairErrors // want "the error type name `LocalPair` should conform to the `XxxErrors` or `XxxError` format"
	type LocalPairErrors = pairErrors
	type LocalPairError = pairErrors
	type parseErr struct{ error } // want "the error type name `parseErr` should conform to the `xxxError` format"
	type parseError struct{ error }
}
