package regular

// Local declarations are ignored by default.
func validateLocal() error {
	type validationErr struct{ error }
	validationError := validationErr{}
	return validationError
}

func validateSignature(inputErr error) (outputErr error) {
	return inputErr
}

var _ = func(inputErr error) (outputErr error) { return inputErr }

func validateTypeSwitch(value any) {
	switch switchErr := value.(type) {
	case error:
		_ = switchErr
	}
}
