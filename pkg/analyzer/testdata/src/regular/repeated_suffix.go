package regular

type ValidationErrorErrors []error // want "the error type name `ValidationErrorErrors` should conform to the `XxxErrors` or `XxxError` format"

func (ValidationErrorErrors) Error() string { return "" }

type ValidationErrorsErrorErrors [2]error // want "the error type name `ValidationErrorsErrorErrors` should conform to the `XxxErrors` or `XxxError` format"

func (ValidationErrorsErrorErrors) Error() string { return "" }

type validationErrorsErrorsError []error // want "the error type name `validationErrorsErrorsError` should conform to the `xxxErrors` or `xxxError` format"

func (validationErrorsErrorsError) Error() string { return "" }
