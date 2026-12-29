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

func (mountError codeError) wrap(inputError error) (resultErr error) { // want "\\Qthe local error name `inputError` should match the pattern `^.*\\p{Ll}Err$` (check the config)\\E"
	return inputError
}

func (mountError *codeError) validWrap(inputErr error) (resultErr error) {
	return inputErr
}

func run(errRead error) (ErrResult error) { // want "\\Qthe local error name `errRead` should match the pattern `^.*\\p{Ll}Err$` (check the config)\\E" "\\Qthe local error name `ErrResult` should match the pattern `^.*\\p{Ll}Err$` (check the config)\\E"
	var errWrite, writeErr error     // want "\\Qthe local error name `errWrite` should match the pattern `^.*\\p{Ll}Err$` (check the config)\\E"
	const errCode codeError = "code" // want "\\Qthe local error name `errCode` should match the pattern `^.*\\p{Ll}Err$` (check the config)\\E"
	const codeErr codeError = "code"
	errParse := errors.New("parse") // want "\\Qthe local error name `errParse` should match the pattern `^.*\\p{Ll}Err$` (check the config)\\E"
	parseErr := errors.New("parse")
	_, _, _, _ = errWrite, writeErr, errParse, parseErr
	return errRead
}

func validRun(readErr error) (ResultErr error) {
	err := readErr
	errReadErr := err
	_ = errReadErr
	return readErr
}

func suffixBoundary(ошибкаErr, readHttpErr error) {
	var readHTTPErr error // want "\\Qthe local error name `readHTTPErr` should match the pattern `^.*\\p{Ll}Err$` (check the config)\\E"
	var read2Err error    // want "\\Qthe local error name `read2Err` should match the pattern `^.*\\p{Ll}Err$` (check the config)\\E"
	var read_Err error    // want "\\Qthe local error name `read_Err` should match the pattern `^.*\\p{Ll}Err$` (check the config)\\E"
	_, _, _ = readHTTPErr, read2Err, read_Err
}

func controlFlow(value any) {
	for _, errLoop := range []error{} { // want "\\Qthe local error name `errLoop` should match the pattern `^.*\\p{Ll}Err$` (check the config)\\E"
		_ = errLoop
	}
	for _, loopErr := range []error{} {
		_ = loopErr
	}
	switch errCase := value.(type) { // want "\\Qthe local error name `errCase` should match the pattern `^.*\\p{Ll}Err$` (check the config)\\E"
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
