package local

func controlFlow(ch <-chan error) {
	if _, conditionErr := validate(); conditionErr != nil { // want "the local error name `conditionErr` should conform to the `errXxx` format"
		return
	}

	for _, loopErr := validate(); loopErr != nil; loopErr = nil { // want "the local error name `loopErr` should conform to the `errXxx` format"
	}

	switch _, switchErr := validate(); switchErr { // want "the local error name `switchErr` should conform to the `errXxx` format"
	case nil:
	}

	select {
	case receiveErr := <-ch: // want "the local error name `receiveErr` should conform to the `errXxx` format"
		_ = receiveErr
	case receivedErr, ok := <-ch: // want "the local error name `receivedErr` should conform to the `errXxx` format"
		_, _ = receivedErr, ok
	case errReceive := <-ch:
		_ = errReceive
	}

	for keyErr, valueErr := range map[error]error{} { // want "the local error name `keyErr` should conform to the `errXxx` format" "the local error name `valueErr` should conform to the `errXxx` format"
		_, _ = keyErr, valueErr
	}

	for iteratorErr := range func(yield func(error) bool) { yield(nil) } { // want "the local error name `iteratorErr` should conform to the `errXxx` format"
		_ = iteratorErr
	}

	var assignedErr error // want "the local error name `assignedErr` should conform to the `errXxx` format"
	select {
	case assignedErr = <-ch:
	default:
	}
	for _, assignedErr = range []error{} {
	}
	_ = assignedErr
}

func constrained[ErrorType error](genericErr ErrorType) (errResult ErrorType) { // want "the local error name `genericErr` should conform to the `errXxx` format"
	return genericErr
}
