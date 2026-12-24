//go:build go1.27

package local

func (validator) transform[T error](inputErr T) (outputErr T) { // want "the local error name `inputErr` should conform to the `errXxx` format" "the local error name `outputErr` should conform to the `errXxx` format"
	return inputErr
}

func (validator) validTransform[T error](errInput T) (errOutput T) {
	return errInput
}
