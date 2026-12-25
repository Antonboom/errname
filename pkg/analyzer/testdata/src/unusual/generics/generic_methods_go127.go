//go:build go1.27

package generics

// A generic Error method cannot implement the predeclared error interface.
type GenericMethodErr struct{}

func (GenericMethodErr) Error[T any]() string { return "" }

var GenericMethodFailure = GenericMethodErr{}

type GenericReceiverErr struct{} // want "the error type name `GenericReceiverErr` should conform to the `XxxError` format"

func (*GenericReceiverErr) Error() string { return "" }

type GenericReceiverError struct{}

func (*GenericReceiverError) Error() string { return "" }

func (*GenericReceiverErr) Transform[T error](inputErr T) (outputErr T) {
	return inputErr
}

var GenericReceiverFailure = &GenericReceiverErr{} // want "the sentinel error name `GenericReceiverFailure` should conform to the `ErrXxx` format"
var ErrGenericReceiver = &GenericReceiverErr{}
