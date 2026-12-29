package localpattern

var errRead error
var readError error // want "the sentinel error name `readError` should conform to the `errXxx` format"

func check(readErr, writeError, errClose error) { // want "^the local error name `errClose` should match the pattern `\\^\\.\\*\\\\p\\{Ll\\}Err\\(or\\)\\?\\$` \\(check the config\\)$"
	var parseError, parseErr error
	var parseFailure error // want "^the local error name `parseFailure` should match the pattern `\\^\\.\\*\\\\p\\{Ll\\}Err\\(or\\)\\?\\$` \\(check the config\\)$"
	_, _, _ = parseError, parseErr, parseFailure
}
