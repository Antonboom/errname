//go:build go1.27

package local

func (validator) transform[T error](inputErr T) (outputErr T) { // want "the local error name `inputErr` should match the pattern" "the local error name `outputErr` should match the pattern"
	return inputErr
}

func (validator) validTransform[T error](errInput T) (errOutput T) {
	return errInput
}
