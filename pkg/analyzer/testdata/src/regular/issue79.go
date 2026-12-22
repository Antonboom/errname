package regular

// Local declarations are ignored by default.
func validateLocal() error {
	type validationErr struct{ error }
	validationError := validationErr{}
	return validationError
}
