//go:build go1.27

package local

func (validator) transform[T error](inputErr T) (outputErr T) { // want "\\Qthe local error name `inputErr` should match the pattern `^[eE]rr\\p{Lu}.*$` (check the config)\\E" "\\Qthe local error name `outputErr` should match the pattern `^[eE]rr\\p{Lu}.*$` (check the config)\\E"
	return inputErr
}

func (validator) validTransform[T error](errInput T) (errOutput T) {
	return errInput
}
