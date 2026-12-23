package local

type listErrors []error

func (listErrors) Error() string { return "list" }

type pairErrors [2]error

func (pairErrors) Error() string { return "pair" }

func localTypes() {
	type (
		errorInterface  interface{ Error() string } // want "the error type name `errorInterface` should conform to the `xxxError` format"
		detailedError   interface{ error }
		errorAlias      = error // want "the error type name `errorAlias` should conform to the `xxxError` format"
		aliasError      = error
		pointerAlias    = *requestError[int] // want "the error type name `pointerAlias` should conform to the `xxxError` format"
		pointerError    = *requestError[int]
		valueAlias      = codeError  // want "the error type name `valueAlias` should conform to the `xxxError` format"
		listAlias       = listErrors // want "the error type name `listAlias` should conform to the `xxxErrors` or `xxxError` format"
		localListErrors = listErrors
		pairAlias       = pairErrors // want "the error type name `pairAlias` should conform to the `xxxErrors` or `xxxError` format"
		localPairErrors = pairErrors
		plainSlice      []error
		plainDefinition listErrors
		plainInterface  interface{ String() string }
		errorConstraint interface {
			error
			~string
		}
	)
}
