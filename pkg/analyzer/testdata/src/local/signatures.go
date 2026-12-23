package local

func arguments(
	errRead, writeErr error, // want "the local error name `writeErr` should conform to the `errXxx` format"
	_ error,
	plainValue string,
	errorValues ...error,
) (count int, ResultErr error) { // want "the local error name `ResultErr` should conform to the `ErrXxx` format"
	n, ResultErr := validate()
	return n, ResultErr
}

func namedResults() (errOpen, closeErr error) { // want "the local error name `closeErr` should conform to the `errXxx` format"
	return nil, nil
}

func unnamed(error) error { return nil }

func (validator) method(methodErr error) (errMethod error) { // want "the local error name `methodErr` should conform to the `errXxx` format"
	return methodErr
}

func (receiverErr *requestError[T]) withError(err error) error { // want "the local error name `receiverErr` should conform to the `errXxx` format"
	return err
}

func (errReceiver *requestError[T]) anotherMethod(err error) error {
	return err
}

var functionLiteral = func(callbackErr error) (resultErr error) { // want "the local error name `callbackErr` should conform to the `errXxx` format" "the local error name `resultErr` should conform to the `errXxx` format"
	return callbackErr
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
