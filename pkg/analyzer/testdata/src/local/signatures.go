package local

func arguments(
	errRead, writeErr error, // want "\\Qthe local error name `writeErr` should match the pattern `^[eE]rr\\p{Lu}.*$` (check the config)\\E"
	_ error,
	plainValue string,
	errorValues ...error,
) (count int, ResultErr error) { // want "\\Qthe local error name `ResultErr` should match the pattern `^[eE]rr\\p{Lu}.*$` (check the config)\\E"
	n, ResultErr := validate()
	return n, ResultErr
}

func namedResults() (errOpen, closeErr error) { // want "\\Qthe local error name `closeErr` should match the pattern `^[eE]rr\\p{Lu}.*$` (check the config)\\E"
	return nil, nil
}

func validArguments(errRead, errWrite error, _ error, plainValue string, errorValues ...error) (count int, ErrResult error) {
	n, ErrResult := validate()
	return n, ErrResult
}

func validNamedResults() (errOpen, errClose error) {
	return nil, nil
}

func unnamed(error) error { return nil }

func prefixBoundary(errЧтение, errHTTP error) {
	var err2Read error  // want "\\Qthe local error name `err2Read` should match the pattern `^[eE]rr\\p{Lu}.*$` (check the config)\\E"
	var err_Read error  // want "\\Qthe local error name `err_Read` should match the pattern `^[eE]rr\\p{Lu}.*$` (check the config)\\E"
	var errorRead error // want "\\Qthe local error name `errorRead` should match the pattern `^[eE]rr\\p{Lu}.*$` (check the config)\\E"
	_, _, _ = err2Read, err_Read, errorRead
}

func (validator) method(methodErr error) (errMethod error) { // want "\\Qthe local error name `methodErr` should match the pattern `^[eE]rr\\p{Lu}.*$` (check the config)\\E"
	return methodErr
}

func (validator) validMethod(errMethod error) (errResult error) {
	return errMethod
}

func (receiverErr *requestError[T]) withError(err error) error {
	return err
}

func (errReceiver *requestError[T]) anotherMethod(err error) error {
	return err
}

var functionLiteral = func(callbackErr error) (resultErr error) { // want "\\Qthe local error name `callbackErr` should match the pattern `^[eE]rr\\p{Lu}.*$` (check the config)\\E" "\\Qthe local error name `resultErr` should match the pattern `^[eE]rr\\p{Lu}.*$` (check the config)\\E"
	return callbackErr
}

var validFunctionLiteral = func(errCallback error) (errResult error) {
	return errCallback
}

// Names in function types, interface methods and struct fields do not introduce
// variables in a function body.
type callbackFunc func(inputErr error) (outputErr error)

type callbackInterface interface {
	Execute(inputErr error) (outputErr error)
}

type payload struct {
	inputErr error
}
