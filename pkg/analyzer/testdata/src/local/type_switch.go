package local

func typeSwitches(value any, errInput error) {
	switch switchErr := value.(type) { // want "^the local error name `switchErr` should match the pattern `\\^\\[eE\\]rr\\\\p\\{Lu\\}\\.\\*\\$` \\(check the config\\)$"
	case string:
		_ = switchErr
	case error:
		_ = switchErr
	case *requestError[int]:
		_ = switchErr
	default:
		_ = switchErr
	}

	switch errSwitch := value.(type) {
	case string:
		_ = errSwitch
	case error:
		_ = errSwitch
	case *requestError[int]:
		_ = errSwitch
	default:
		_ = errSwitch
	}

	switch nonErrorValue := value.(type) {
	case string, int:
		_ = nonErrorValue
	case error, *requestError[int]:
		_ = nonErrorValue // The static type is any in a multi-type case.
	case nil:
		_ = nonErrorValue
	default:
		_ = nonErrorValue
	}

	switch concreteErr := value.(type) { // want "^the local error name `concreteErr` should match the pattern `\\^\\[eE\\]rr\\\\p\\{Lu\\}\\.\\*\\$` \\(check the config\\)$"
	case *requestError[int]:
		_ = concreteErr
	}
	switch errConcrete := value.(type) {
	case *requestError[int]:
		_ = errConcrete
	}

	switch multiCaseErr := errInput.(type) { // want "^the local error name `multiCaseErr` should match the pattern `\\^\\[eE\\]rr\\\\p\\{Lu\\}\\.\\*\\$` \\(check the config\\)$"
	case codeError, *requestError[int]:
		_ = multiCaseErr
	}
	switch errMultiCase := errInput.(type) {
	case codeError, *requestError[int]:
		_ = errMultiCase
	}

	switch nilCaseErr := errInput.(type) { // want "^the local error name `nilCaseErr` should match the pattern `\\^\\[eE\\]rr\\\\p\\{Lu\\}\\.\\*\\$` \\(check the config\\)$"
	case nil:
		_ = nilCaseErr
	}
	switch errNilCase := errInput.(type) {
	case nil:
		_ = errNilCase
	}

	switch defaultCaseErr := errInput.(type) { // want "^the local error name `defaultCaseErr` should match the pattern `\\^\\[eE\\]rr\\\\p\\{Lu\\}\\.\\*\\$` \\(check the config\\)$"
	default:
		_ = defaultCaseErr
	}
	switch errDefaultCase := errInput.(type) {
	default:
		_ = errDefaultCase
	}

	switch value.(type) {
	case error:
	}

	switch _, initErr := validate(); guardErr := any(initErr).(type) { // want "^the local error name `initErr` should match the pattern `\\^\\[eE\\]rr\\\\p\\{Lu\\}\\.\\*\\$` \\(check the config\\)$" "^the local error name `guardErr` should match the pattern `\\^\\[eE\\]rr\\\\p\\{Lu\\}\\.\\*\\$` \\(check the config\\)$"
	case error:
		n, guardErr := validate()
		_, _ = n, guardErr
	}
	switch _, errInit := validate(); errGuard := any(errInit).(type) {
	case error:
		n, errGuard := validate()
		_, _ = n, errGuard
	}
}
