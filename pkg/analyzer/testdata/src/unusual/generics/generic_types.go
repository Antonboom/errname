package generics

type NotErrorGeneric[T float64 | int] struct {
	Limit T
}

type SomeError[T ~string] struct{ Code T }

func (e SomeError[T]) Error() string { return string(e.Code) }

type SomePtrError[T ~string] struct{ Code T }

func (e *SomePtrError[T]) Error() string { return string(e.Code) }

type GenericAlias[T ~string] = *SomePtrError[T] // want "the error type name `GenericAlias` should conform to the `XxxError` format"
type GenericError[T ~string] = *SomePtrError[T]

type someErr[T ~string] struct{ Code T } //  want "the error type name `someErr` should conform to the `xxxError` format"
func (e someErr[T]) Error() string       { return string(e.Code) }

type SomePtrErr[T ~string] struct{ Code T } //  want "the error type name `SomePtrErr` should conform to the `XxxError` format"
func (e *SomePtrErr[T]) Error() string      { return string(e.Code) }

var (
	ErrOK = &SomePtrError[string]{Code: "200 OK"}
	okErr = &SomePtrError[string]{Code: "200 OK"} // want "the sentinel error name `okErr` should conform to the `errXxx` format"

	ErrNotFound = SomeError[string]{Code: "Not Found"}
	NotFoundErr = SomeError[string]{Code: "Not Found"} // want "the sentinel error name `NotFoundErr` should conform to the `ErrXxx` format"

	statusCodeError       = new(SomePtrError[string]) // want "the sentinel error name `statusCodeError` should conform to the `errXxx` format"
	ExplicitError   error = new(SomePtrError[string]) // want "the sentinel error name `ExplicitError` should conform to the `ErrXxx` format"
	errStatusCode         = new(SomePtrError[string])
	ErrExplicit     error = new(SomePtrError[string])
)
