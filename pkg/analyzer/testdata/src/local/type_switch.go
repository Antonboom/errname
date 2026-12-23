package local

func typeSwitches(value any, errInput error) {
	switch switchErr := value.(type) { // want "the local error name `switchErr` should conform to the `errXxx` format"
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
	case error:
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

	switch multiCaseErr := errInput.(type) { // want "the local error name `multiCaseErr` should conform to the `errXxx` format"
	case codeError, *requestError[int]:
		_ = multiCaseErr
	}

	switch nilCaseErr := errInput.(type) { // want "the local error name `nilCaseErr` should conform to the `errXxx` format"
	case nil:
		_ = nilCaseErr
	}

	switch defaultCaseErr := errInput.(type) { // want "the local error name `defaultCaseErr` should conform to the `errXxx` format"
	default:
		_ = defaultCaseErr
	}

	switch value.(type) {
	case error:
	}

	switch _, initErr := validate(); guardErr := any(initErr).(type) { // want "the local error name `initErr` should conform to the `errXxx` format" "the local error name `guardErr` should conform to the `errXxx` format"
	case error:
		n, guardErr := validate()
		_, _ = n, guardErr
	}
}
