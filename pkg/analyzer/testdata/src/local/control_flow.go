package local

func controlFlow(ch <-chan error) {
	if _, conditionErr := validate(); conditionErr != nil { // want "the local error name `conditionErr` should conform to the `errXxx` format"
		return
	}
	if _, errCondition := validate(); errCondition != nil {
		return
	}

	for _, loopErr := validate(); loopErr != nil; loopErr = nil { // want "the local error name `loopErr` should conform to the `errXxx` format"
	}
	for _, errLoop := validate(); errLoop != nil; errLoop = nil {
	}

	switch _, switchErr := validate(); switchErr { // want "the local error name `switchErr` should conform to the `errXxx` format"
	case nil:
	}
	switch _, errSwitch := validate(); errSwitch {
	case nil:
	}

	select {
	case receiveErr := <-ch: // want "the local error name `receiveErr` should conform to the `errXxx` format"
		_ = receiveErr
	case receivedErr, ok := <-ch: // want "the local error name `receivedErr` should conform to the `errXxx` format"
		_, _ = receivedErr, ok
	case errReceive := <-ch:
		_ = errReceive
	case errReceived, ok := <-ch:
		_, _ = errReceived, ok
	}

	for keyErr, valueErr := range map[error]error{} { // want "the local error name `keyErr` should conform to the `errXxx` format" "the local error name `valueErr` should conform to the `errXxx` format"
		_, _ = keyErr, valueErr
	}
	for errKey, errValue := range map[error]error{} {
		_, _ = errKey, errValue
	}

	for iteratorErr := range func(yield func(error) bool) { yield(nil) } { // want "the local error name `iteratorErr` should conform to the `errXxx` format"
		_ = iteratorErr
	}
	for errIterator := range func(yield func(error) bool) { yield(nil) } {
		_ = errIterator
	}

	var assignedErr error // want "the local error name `assignedErr` should conform to the `errXxx` format"
	var errAssigned error
	select {
	case assignedErr = <-ch:
	case errAssigned = <-ch:
	default:
	}
	for _, assignedErr = range []error{} {
	}
	for _, errAssigned = range []error{} {
	}
	_, _ = assignedErr, errAssigned
}

func constrained[ErrorType error](genericErr ErrorType) (errResult ErrorType) { // want "the local error name `genericErr` should conform to the `errXxx` format"
	return genericErr
}

func validConstrained[ErrorType error](errGeneric ErrorType) (errResult ErrorType) {
	return errGeneric
}
