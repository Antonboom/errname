package multiname

import "errors"

// Explicit types.
var readErr, WriteErr error // want "the sentinel error name `readErr` should conform to the `errXxx` format" "the sentinel error name `WriteErr` should conform to the `ErrXxx` format"
var errRead, ErrWrite error

// Separate initializers with inferred types.
var errOpen, CloseErr = errors.New("open"), errors.New("close") // want "the sentinel error name `CloseErr` should conform to the `ErrXxx` format"
var parseErr, parseResult = errors.New("parse"), 42             // want "the sentinel error name `parseErr` should conform to the `errXxx` format"
var errOpenAgain, ErrClose = errors.New("open"), errors.New("close")
var errParse, parsed = errors.New("parse"), 42
var _, errIgnored = errors.New("ignored"), errors.New("ignored")

// A single initializer returning multiple values.
func validate() (int, error) { return 0, nil }

var validationResult, validationErr = validate() // want "the sentinel error name `validationErr` should conform to the `errXxx` format"
var validResult, errValidation = validate()
var _, errValidationOnly = validate()

// Grouped declarations and a name on a subsequent line.
var (
	errFirst,
	secondErr error // want "the sentinel error name `secondErr` should conform to the `errXxx` format"
	errThird  = errors.New("third")
	FourthErr = errors.New("fourth") // want "the sentinel error name `FourthErr` should conform to the `ErrXxx` format"
	errFirstAgain,
	errSecond error
	ErrFourth = errors.New("fourth")
)

type codeError string

func (e codeError) Error() string { return string(e) }

// Typed constants, including inherited types and values.
const (
	ErrReadCode, writeCodeErr codeError = "read", "write" // want "the sentinel error name `writeCodeErr` should conform to the `errXxx` format"
	ReadCodeErr, errWriteCode                             // want "the sentinel error name `ReadCodeErr` should conform to the `ErrXxx` format"
	ErrReadAgain, errWriteAgain
	readCode, writeCode = "read", "write"
)

const openCodeErr, ErrCloseCode = codeError("open"), codeError("close") // want "the sentinel error name `openCodeErr` should conform to the `errXxx` format"
const errOpenCode, ErrCloseAgain = codeError("open"), codeError("close")
