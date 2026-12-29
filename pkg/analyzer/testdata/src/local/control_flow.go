package local

func controlFlow(ch <-chan error) {
	if _, conditionErr := validate(); conditionErr != nil { // want "\\Qthe local error name `conditionErr` should match the pattern `^[eE]rr\\p{Lu}.*$` (check the config)\\E"
		return
	}
	if _, errCondition := validate(); errCondition != nil {
		return
	}

	for _, loopErr := validate(); loopErr != nil; loopErr = nil { // want "\\Qthe local error name `loopErr` should match the pattern `^[eE]rr\\p{Lu}.*$` (check the config)\\E"
	}
	for _, errLoop := validate(); errLoop != nil; errLoop = nil {
	}

	switch _, switchErr := validate(); switchErr { // want "\\Qthe local error name `switchErr` should match the pattern `^[eE]rr\\p{Lu}.*$` (check the config)\\E"
	case nil:
	}
	switch _, errSwitch := validate(); errSwitch {
	case nil:
	}

	select {
	case receiveErr := <-ch: // want "\\Qthe local error name `receiveErr` should match the pattern `^[eE]rr\\p{Lu}.*$` (check the config)\\E"
		_ = receiveErr
	case receivedErr, ok := <-ch: // want "\\Qthe local error name `receivedErr` should match the pattern `^[eE]rr\\p{Lu}.*$` (check the config)\\E"
		_, _ = receivedErr, ok
	case errReceive := <-ch:
		_ = errReceive
	case errReceived, ok := <-ch:
		_, _ = errReceived, ok
	}

	for keyErr, valueErr := range map[error]error{} { // want "\\Qthe local error name `keyErr` should match the pattern `^[eE]rr\\p{Lu}.*$` (check the config)\\E" "\\Qthe local error name `valueErr` should match the pattern `^[eE]rr\\p{Lu}.*$` (check the config)\\E"
		_, _ = keyErr, valueErr
	}
	for errKey, errValue := range map[error]error{} {
		_, _ = errKey, errValue
	}

	for iteratorErr := range func(yield func(error) bool) { yield(nil) } { // want "\\Qthe local error name `iteratorErr` should match the pattern `^[eE]rr\\p{Lu}.*$` (check the config)\\E"
		_ = iteratorErr
	}
	for errIterator := range func(yield func(error) bool) { yield(nil) } {
		_ = errIterator
	}

	var assignedErr error // want "\\Qthe local error name `assignedErr` should match the pattern `^[eE]rr\\p{Lu}.*$` (check the config)\\E"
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

func constrained[ErrorType error](genericErr ErrorType) (errResult ErrorType) { // want "\\Qthe local error name `genericErr` should match the pattern `^[eE]rr\\p{Lu}.*$` (check the config)\\E"
	return genericErr
}

func validConstrained[ErrorType error](errGeneric ErrorType) (errResult ErrorType) {
	return errGeneric
}
