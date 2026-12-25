# errname

![Latest release](https://img.shields.io/github/v/release/Antonboom/errname)
[![CI](https://github.com/Antonboom/errname/actions/workflows/ci.yml/badge.svg)](https://github.com/Antonboom/errname/actions/workflows/ci.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/Antonboom/errname)](https://goreportcard.com/report/github.com/Antonboom/errname)
[![Coverage](https://coveralls.io/repos/github/Antonboom/errname/badge.svg?branch=master)](https://coveralls.io/github/Antonboom/errname?branch=master)
[![MIT License](http://img.shields.io/badge/license-MIT-blue.svg?style=flat)](LICENSE)

Checks that sentinel errors are prefixed with the `Err` and error types
are suffixed with the `Error` or `Errors`.

## Installation & usage

```
$ go install github.com/Antonboom/errname@latest
$ errname ./...
```

By default, `errname` checks package-level declarations. To also check local names, use
[`-include-local-scopes`](#local-error-names).

```sh
$ errname -include-local-scopes ./...
```

## Motivation

[The convention](https://go.dev/wiki/Errors#naming) states that
> Error types end in "Error" and error variables start with "Err" or "err".

This can be found in the standard Go library:

```go
type AddrError struct{ /* ... */ }
type DecodeError struct{ /*...*/ }
type NoMatchingVersionError struct{ /*...*/ }
type nothingWrittenError struct{ /*...*/ }
type pasteIndicatorError struct{ /*...*/ }
type wrapError struct{ /*...*/ }

var ErrFinalToken = errors.New("final token")
var ErrRange = errors.New("value out of range")
var ErrUnsupportedAlgorithm = errors.New("x509: cannot verify signature: algorithm unimplemented")
var errMissing = errors.New("cannot find package")
var errNUL = errors.New("unexpected NUL in input")
var errTagValueSpace = errors.New("suspicious space in struct tag value")
```

Also, this can be found in some articles about errors in Go, for
example, [here](https://medium.com/travix-engineers-blog/errors-derived-from-constants-in-go-fda6748b4072):
> At first sight you’d think the naming is a bit weird, but that is because of conventions: types are suffixed with
> “Error”, while constants are prefixed with “Err”. So we’re just following the conventions here.

This is a good rule to improve the consistency of your code. **More uniformity, what could be better?**

### What if I think it's bullshit?

Just don't enable the linter.

### Why not [revive/error-naming](https://github.com/revive-lint/revive/blob/master/RULES_DESCRIPTIONS.md#error-naming)?

At the time of writing this linter, I was unaware of **revive**. <br>
**errname** performs more complex and better checks anyway.

## Examples

```go
// Bad.
type DecodeErr struct{} // the error type name `DecodeErr` should conform to the `xxxError` format
func (d *DecodeErr) Error() string { /*...*/ }

// Good.
type DecodeError struct{}
func (d *DecodeError) Error() string { /*...*/ }
```

```go
// Bad.
var InvalidURLErr = errors.New("invalid url") // the sentinel error name `InvalidURLErr` should conform to the `ErrXxx` format 

// Good.
var ErrInvalidURL = errors.New("invalid url") // or errInvalidURL
```

More examples in [tests](https://github.com/Antonboom/errname/blob/master/pkg/analyzer/facts_test.go).

## Local error names

The [Go naming convention](https://go.dev/wiki/Errors#naming) recommends `Err` or `err`
for error variables but leaves the choice of a pattern for local names open.
When we reviewed the Go and Kubernetes sources, we found that this choice varies by project.
Even the Go standard library uses both `errRead` in [encoding/csv](https://go.dev/src/encoding/csv/reader.go#L304)
and `readErr` in [os](https://go.dev/src/os/removeall_at.go#L111).

Since this is a matter of project style, local checks are off by default.
Enable `-include-local-scopes` to check names inside functions, methods, and closures.

```sh
$ errname -include-local-scopes -local-errors-pattern='^.*\p{Ll}Err(or)?$' ./...
$ errname -include-local-scopes -local-errors-pattern='^err\p{Lu}.*$' ./...
```

```go
func run() error {
    type parseErr struct{ error }   // use parseError
    _, validationError := validate() // use err or validationErr
    return validationError
}
```

Use `-local-errors-pattern` to match local error variables and constants against a Go regular expression.

| Pattern | Accepted names | Reported name |
|---|---|---|
| `^.*\p{Ll}Err$` (default) | `err`, `validationErr`, `ValidationErr` | `errValidation` |
| `^.*\p{Ll}Err(or)?$` | `err`, `validationErr`, `validationError` | `errValidation` |
| `^err\p{Lu}.*$` | `err`, `errValidation` | `validationErr`, `ErrValidation` |

`\p{Ll}` requires a lowercase letter immediately before `Err`. `\p{Lu}` requires an uppercase
letter immediately after `err`. Both classes support Unicode. For example, `readHttpErr`
matches the default pattern, while `readHTTPErr` and `read2Err` trigger a diagnostic.

The pattern takes effect only with `-include-local-scopes`. Matching is case-sensitive by default.
Use anchors to match the entire name. The single-case exception applies to every pattern.

The flag covers local `var`, `const`, and `type` declarations, variables
introduced by `:=` (including in `range`, `select`, and type switches),
function parameters, and named results. Method receivers and reassignments are ignored.
For a type switch, the name is checked once if the variable implements `error` in
any case.

## Assumptions

<details>
  <summary>Click to expand</summary>

<br>

- Local declarations are checked only with `-include-local-scopes`.
- Initialisms are ignored. As a result, all identifiers in a single case are ignored:

```go
var EOF = errors.New("end of file")
var eof = errors.New("end of file")
var W = errors.New("single letter error")   // on the developer's conscience
var ovflw = errors.New("value is overflow") // on the developer's conscience
```

- The naming of error constructors is not checked. But I recommend keeping it consistent:

```go
type DecodeError struct{}
func (d *DecodeError) Error() string { /*...*/ }

// Bad.
func NewErrDecode() error {
    return &DecodeError{}
}

// Good.
func NewDecodeError() error {
    return &DecodeError{}
}
```

- Package-level sentinel errors and error types require a unique prefix or suffix.
  Local error variables and constants follow the configured regular expression.
  For example, `errReadErr` matches the default `^.*\p{Ll}Err$` pattern.

```go
// Bad.
var ErrExecErr = errors.New("exec query error")

// Good.
var ErrExecQuery = errors.New("exec query error")
var ErrGdfjnskjdfskf = errors.New("strange error") // on the developer's conscience
```

- Error types based on arrays and slices can also use the `Errors` suffix.
  This includes aliases in both package and local scopes.

```go
// Bad.
type ValidationErrs []string
func (ve ValidationErrs) Error() string { /*...*/ }

// Good.
type ValidationErrors []string
func (ve ValidationErrors) Error() string { /*...*/ }
```

</details>
        
## Large projects examples

<details>
  <summary>Golang source code</summary>

```text
$ errname -include-local-scopes ./src/...
go/src/archive/zip/reader_test.go:1312:6: the local error name `errRepeat` should match the pattern `^.*\p{Ll}Err$` (check the config)
go/src/bufio/scan_test.go:308:5: the sentinel error name `testError` should conform to the `errXxx` format
go/src/context/context.go:168:5: the sentinel error name `Canceled` should conform to the `ErrXxx` format
go/src/context/context.go:172:5: the sentinel error name `DeadlineExceeded` should conform to the `ErrXxx` format
go/src/context/x_test.go:584:3: the local error name `parentCause` should match the pattern `^.*\p{Ll}Err$` (check the config)
go/src/context/x_test.go:585:3: the local error name `childCause` should match the pattern `^.*\p{Ll}Err$` (check the config)
go/src/context/x_test.go:586:3: the local error name `tooSlow` should match the pattern `^.*\p{Ll}Err$` (check the config)
go/src/context/x_test.go:587:3: the local error name `finishedEarly` should match the pattern `^.*\p{Ll}Err$` (check the config)
go/src/crypto/internal/fips140/hmac/hmac.go:133:6: the error type name `errCloneUnsupported` should conform to the `xxxError` format
go/src/crypto/internal/sysrand/rand.go:60:5: the sentinel error name `urandomErr` should conform to the `errXxx` format
go/src/crypto/mldsa/mldsa_wycheproof_test.go:147:6: the local error name `errMsg` should match the pattern `^.*\p{Ll}Err$` (check the config)
go/src/crypto/mldsa/mldsa_wycheproof_test.go:147:14: the local error name `errMu` should match the pattern `^.*\p{Ll}Err$` (check the config)
go/src/crypto/tls/alert.go:30:2: the sentinel error name `alertCloseNotify` should conform to the `errXxx` format
go/src/crypto/tls/alert.go:31:2: the sentinel error name `alertUnexpectedMessage` should conform to the `errXxx` format
go/src/crypto/tls/alert.go:32:2: the sentinel error name `alertBadRecordMAC` should conform to the `errXxx` format
go/src/crypto/tls/alert.go:33:2: the sentinel error name `alertDecryptionFailed` should conform to the `errXxx` format
go/src/crypto/tls/alert.go:34:2: the sentinel error name `alertRecordOverflow` should conform to the `errXxx` format
go/src/crypto/tls/alert.go:35:2: the sentinel error name `alertDecompressionFailure` should conform to the `errXxx` format
go/src/crypto/tls/alert.go:36:2: the sentinel error name `alertHandshakeFailure` should conform to the `errXxx` format
go/src/crypto/tls/alert.go:37:2: the sentinel error name `alertBadCertificate` should conform to the `errXxx` format
go/src/crypto/tls/alert.go:38:2: the sentinel error name `alertUnsupportedCertificate` should conform to the `errXxx` format
go/src/crypto/tls/alert.go:39:2: the sentinel error name `alertCertificateRevoked` should conform to the `errXxx` format
go/src/crypto/tls/alert.go:40:2: the sentinel error name `alertCertificateExpired` should conform to the `errXxx` format
go/src/crypto/tls/alert.go:41:2: the sentinel error name `alertCertificateUnknown` should conform to the `errXxx` format
go/src/crypto/tls/alert.go:42:2: the sentinel error name `alertIllegalParameter` should conform to the `errXxx` format
go/src/crypto/tls/alert.go:43:2: the sentinel error name `alertUnknownCA` should conform to the `errXxx` format
go/src/crypto/tls/alert.go:44:2: the sentinel error name `alertAccessDenied` should conform to the `errXxx` format
go/src/crypto/tls/alert.go:45:2: the sentinel error name `alertDecodeError` should conform to the `errXxx` format
go/src/crypto/tls/alert.go:46:2: the sentinel error name `alertDecryptError` should conform to the `errXxx` format
go/src/crypto/tls/alert.go:47:2: the sentinel error name `alertExportRestriction` should conform to the `errXxx` format
go/src/crypto/tls/alert.go:48:2: the sentinel error name `alertProtocolVersion` should conform to the `errXxx` format
go/src/crypto/tls/alert.go:49:2: the sentinel error name `alertInsufficientSecurity` should conform to the `errXxx` format
go/src/crypto/tls/alert.go:50:2: the sentinel error name `alertInternalError` should conform to the `errXxx` format
go/src/crypto/tls/alert.go:51:2: the sentinel error name `alertInappropriateFallback` should conform to the `errXxx` format
go/src/crypto/tls/alert.go:52:2: the sentinel error name `alertUserCanceled` should conform to the `errXxx` format
go/src/crypto/tls/alert.go:53:2: the sentinel error name `alertNoRenegotiation` should conform to the `errXxx` format
go/src/crypto/tls/alert.go:54:2: the sentinel error name `alertMissingExtension` should conform to the `errXxx` format
go/src/crypto/tls/alert.go:55:2: the sentinel error name `alertUnsupportedExtension` should conform to the `errXxx` format
go/src/crypto/tls/alert.go:56:2: the sentinel error name `alertCertificateUnobtainable` should conform to the `errXxx` format
go/src/crypto/tls/alert.go:57:2: the sentinel error name `alertUnrecognizedName` should conform to the `errXxx` format
go/src/crypto/tls/alert.go:58:2: the sentinel error name `alertBadCertificateStatusResponse` should conform to the `errXxx` format
go/src/crypto/tls/alert.go:59:2: the sentinel error name `alertBadCertificateHashValue` should conform to the `errXxx` format
go/src/crypto/tls/alert.go:60:2: the sentinel error name `alertUnknownPSKIdentity` should conform to the `errXxx` format
go/src/crypto/tls/alert.go:61:2: the sentinel error name `alertCertificateRequired` should conform to the `errXxx` format
go/src/crypto/tls/alert.go:62:2: the sentinel error name `alertNoApplicationProtocol` should conform to the `errXxx` format
go/src/crypto/tls/alert.go:63:2: the sentinel error name `alertECHRequired` should conform to the `errXxx` format
go/src/crypto/tls/ech.go:45:6: the error type name `echConfigErr` should conform to the `xxxError` format
go/src/crypto/tls/handshake_client_test.go:2110:5: the sentinel error name `brokenConnErr` should conform to the `errXxx` format
go/src/crypto/tls/handshake_server.go:994:14: the local error name `errCertificateInvalid` should match the pattern `^.*\p{Ll}Err$` (check the config)
go/src/crypto/tls/policy_test.go:376:29: the local error name `p256Err` should match the pattern `^.*\p{Ll}Err$` (check the config)
go/src/crypto/tls/policy_test.go:376:38: the local error name `p384Err` should match the pattern `^.*\p{Ll}Err$` (check the config)
go/src/crypto/tls/quic_test.go:457:2: the local error name `getECHKeysError` should match the pattern `^.*\p{Ll}Err$` (check the config)
go/src/crypto/tls/tls.go:363:2: the local error name `pkcs8Err` should match the pattern `^.*\p{Ll}Err$` (check the config)
go/src/crypto/tls/tls_test.go:697:6: the local error name `errConnClosed` should match the pattern `^.*\p{Ll}Err$` (check the config)
go/src/crypto/x509/internal/macos/security.go:32:6: the error type name `OSStatus` should conform to the `XxxError` format
go/src/crypto/x509/pem_decrypt.go:110:5: the sentinel error name `IncorrectPasswordError` should conform to the `ErrXxx` format
go/src/crypto/x509/root.go:31:2: the sentinel error name `systemRootsErr` should conform to the `errXxx` format
go/src/crypto/x509/x509.go:1151:6: the error type name `UnhandledCriticalExtension` should conform to the `XxxError` format
go/src/crypto/x509/x509limbo_test.go:325:61: the local error name `actualResult` should match the pattern `^.*\p{Ll}Err$` (check the config)
go/src/database/sql/sql_test.go:2647:2: the local error name `errOffline` should match the pattern `^.*\p{Ll}Err$` (check the config)
go/src/encoding/binary/binary_test.go:552:7: the local error name `errWant` should match the pattern `^.*\p{Ll}Err$` (check the config)
go/src/encoding/csv/reader.go:304:6: the local error name `errRead` should match the pattern `^.*\p{Ll}Err$` (check the config)
go/src/encoding/json/internal/jsonwire/decode_test.go:106:6: the local error name `errPrev` should match the pattern `^.*\p{Ll}Err$` (check the config)
go/src/encoding/json/jsontext/fuzz_test.go:148:6: the local error name `errVal` should match the pattern `^.*\p{Ll}Err$` (check the config)
go/src/encoding/json/jsontext/fuzz_test.go:149:6: the local error name `errEOF` should match the pattern `^.*\p{Ll}Err$` (check the config)
go/src/encoding/json/v2/arshal_any.go:190:6: the local error name `errUnmarshal` should match the pattern `^.*\p{Ll}Err$` (check the config)
go/src/encoding/json/v2/arshal_default.go:1120:3: the local error name `errInit` should match the pattern `^.*\p{Ll}Err$` (check the config)
go/src/encoding/xml/xml_test.go:1150:6: the local error name `attrError` should match the pattern `^.*\p{Ll}Err$` (check the config)
go/src/errors/errors.go:69:6: the error type name `errorString` should conform to the `xxxError` format
go/src/errors/example_test.go:149:7: the local error name `pathError` should match the pattern `^.*\p{Ll}Err$` (check the config)
go/src/errors/wrap_test.go:77:5: the sentinel error name `poserPathErr` should conform to the `errXxx` format
go/src/errors/wrap_test.go:96:6: the local error name `errT` should match the pattern `^.*\p{Ll}Err$` (check the config)
go/src/errors/wrap_test.go:97:6: the local error name `errP` should match the pattern `^.*\p{Ll}Err$` (check the config)
go/src/errors/wrap_test.go:100:5: the local error name `errF` should match the pattern `^.*\p{Ll}Err$` (check the config)
go/src/errors/wrap_test.go:410:6: the error type name `errorT` should conform to the `xxxError` format
go/src/errors/wrap_test.go:422:6: the error type name `multiErr` should conform to the `xxxErrors` or `xxxError` format
go/src/errors/wrap_test.go:427:6: the error type name `errorUncomparable` should conform to the `xxxError` format
go/src/fmt/errors.go:83:6: the error type name `wrapErrors` should conform to the `xxxError` format
go/src/fmt/errors_test.go:114:6: the error type name `errString` should conform to the `xxxError` format
go/src/go/build/build.go:864:6: the local error name `badGoError` should match the pattern `^.*\p{Ll}Err$` (check the config)
go/src/go/scanner/errors.go:37:6: the error type name `ErrorList` should conform to the `XxxErrors` or `XxxError` format
go/src/log/slog/multi_handler_test.go:96:3: the local error name `errFail` should match the pattern `^.*\p{Ll}Err$` (check the config)
go/src/net/http/client_test.go:275:5: the local error name `urlError` should match the pattern `^.*\p{Ll}Err$` (check the config)
go/src/net/http/internal/http2/transport.go:2880:6: the local error name `pingError` should match the pattern `^.*\p{Ll}Err$` (check the config)
go/src/net/http/internal/http2/transport_test.go:4031:2: the local error name `bodyReadError` should match the pattern `^.*\p{Ll}Err$` (check the config)
go/src/net/http/transport_test.go:2015:6: the local error name `errDial` should match the pattern `^.*\p{Ll}Err$` (check the config)
go/src/net/http/transport_test.go:5944:2: the local error name `errValue` should match the pattern `^.*\p{Ll}Err$` (check the config)
go/src/net/rpc/server_test.go:412:6: the local error name `serverError` should match the pattern `^.*\p{Ll}Err$` (check the config)
go/src/net/tcpconn_keepalive_test.go:21:3: the local error name `errHook` should match the pattern `^.*\p{Ll}Err$` (check the config)
go/src/os/exec/exec_test.go:1508:3: the local error name `errArbitrary` should match the pattern `^.*\p{Ll}Err$` (check the config)
go/src/os/os_test.go:4041:2: the local error name `errFoo` should match the pattern `^.*\p{Ll}Err$` (check the config)
go/src/os/removeall_at.go:156:2: the local error name `unlinkError` should match the pattern `^.*\p{Ll}Err$` (check the config)
go/src/os/root_unix.go:277:44: the local error name `origError` should match the pattern `^.*\p{Ll}Err$` (check the config)
go/src/runtime/crash_test.go:51:5: the local error name `coreErrBefore` should match the pattern `^.*\p{Ll}Err$` (check the config)
go/src/runtime/crash_test.go:58:5: the local error name `coreErrAfter` should match the pattern `^.*\p{Ll}Err$` (check the config)
go/src/strconv/strconv_test.go:132:5: the local error name `errInt` should match the pattern `^.*\p{Ll}Err$` (check the config)
go/src/strconv/strconv_test.go:133:5: the local error name `errBool` should match the pattern `^.*\p{Ll}Err$` (check the config)
go/src/strconv/strconv_test.go:134:5: the local error name `errFloat` should match the pattern `^.*\p{Ll}Err$` (check the config)
go/src/strconv/strconv_test.go:135:5: the local error name `errInt64` should match the pattern `^.*\p{Ll}Err$` (check the config)
go/src/strconv/strconv_test.go:136:5: the local error name `errUint64` should match the pattern `^.*\p{Ll}Err$` (check the config)
...
```

</details>

<details>
  <summary>Kubernetes</summary>

```text
$ errname -include-local-scopes ./...
kubernetes/cmd/kubeadm/app/apis/kubeadm/validation/validation.go:78:9: the local error name `certError` should match the pattern `^.*\p{Ll}Err$` (check the config)
kubernetes/cmd/kubeadm/app/constants/constants_test.go:153:19: the local error name `actualWarning` should match the pattern `^.*\p{Ll}Err$` (check the config)
kubernetes/cmd/kubeadm/app/constants/constants_test.go:153:34: the local error name `actualError` should match the pattern `^.*\p{Ll}Err$` (check the config)
kubernetes/cmd/kubeadm/app/discovery/file/file.go:93:6: the local error name `lastError` should match the pattern `^.*\p{Ll}Err$` (check the config)
kubernetes/cmd/kubeadm/app/phases/upgrade/policy.go:109:4: the local error name `tooLargeKubeadmSkew` should match the pattern `^.*\p{Ll}Err$` (check the config)
kubernetes/pkg/apis/core/validation/validation.go:7234:4: the local error name `duplicatedError` should match the pattern `^.*\p{Ll}Err$` (check the config)
kubernetes/pkg/controller/certificates/clustertrustbundlepublisher/publisher.go:356:6: the local error name `deletionError` should match the pattern `^.*\p{Ll}Err$` (check the config)
kubernetes/pkg/controller/daemon/daemon_controller_test.go:397:187: the local error name `expectedError` should match the pattern `^.*\p{Ll}Err$` (check the config)
kubernetes/pkg/controller/daemon/daemon_controller_test.go:3561:2: the local error name `getError` should match the pattern `^.*\p{Ll}Err$` (check the config)
kubernetes/pkg/controller/daemon/daemon_controller_test.go:3562:2: the local error name `updateError` should match the pattern `^.*\p{Ll}Err$` (check the config)
kubernetes/pkg/controller/garbagecollector/garbagecollector_test.go:968:2: the local error name `appsV1Error` should match the pattern `^.*\p{Ll}Err$` (check the config)
kubernetes/pkg/controller/podautoscaler/horizontal.go:391:6: the local error name `invalidMetricError` should match the pattern `^.*\p{Ll}Err$` (check the config)
kubernetes/pkg/controller/resourcequota/resource_quota_controller_test.go:1048:2: the local error name `coreV1Error` should match the pattern `^.*\p{Ll}Err$` (check the config)
kubernetes/pkg/controller/storageversionmigrator/storageversionmigrator.go:239:30: the local error name `errMonitor` should match the pattern `^.*\p{Ll}Err$` (check the config)
kubernetes/pkg/controller/storageversionmigrator/storageversionmigrator.go:317:6: the local error name `errPatch` should match the pattern `^.*\p{Ll}Err$` (check the config)
kubernetes/pkg/controller/storageversionmigrator/storageversionmigrator.go:345:4: the local error name `errStatus` should match the pattern `^.*\p{Ll}Err$` (check the config)
kubernetes/pkg/controller/storageversionmigrator/storageversionmigrator.go:353:23: the local error name `k8sError` should match the pattern `^.*\p{Ll}Err$` (check the config)
kubernetes/pkg/controller/volume/attachdetach/cache/actual_state_of_world_test.go:123:24: the local error name `add2Err` should match the pattern `^.*\p{Ll}Err$` (check the config)
kubernetes/pkg/controller/volume/attachdetach/cache/actual_state_of_world_test.go:258:24: the local error name `add1Err` should match the pattern `^.*\p{Ll}Err$` (check the config)
kubernetes/pkg/controller/volume/persistentvolume/framework_test.go:719:7: the local error name `testError` should match the pattern `^.*\p{Ll}Err$` (check the config)
kubernetes/pkg/controller/volume/persistentvolume/provision_test.go:686:2: the local error name `retVal` should match the pattern `^.*\p{Ll}Err$` (check the config)
kubernetes/pkg/controlplane/controller/defaultservicecidr/default_servicecidr_controller.go:242:9: the local error name `errApply` should match the pattern `^.*\p{Ll}Err$` (check the config)
kubernetes/pkg/credentialprovider/plugin/plugin.go:495:23: the local error name `errCache` should match the pattern `^.*\p{Ll}Err$` (check the config)
kubernetes/pkg/kubeapiserver/authenticator/config.go:271:8: the local error name `oidcCAError` should match the pattern `^.*\p{Ll}Err$` (check the config)
kubernetes/pkg/kubelet/cm/dra/manager_test.go:238:240: the local error name `watchResourcesError` should match the pattern `^.*\p{Ll}Err$` (check the config)
kubernetes/pkg/kubelet/eviction/eviction_manager.go:287:4: the local error name `splitDiskError` should match the pattern `^.*\p{Ll}Err$` (check the config)
kubernetes/pkg/kubelet/eviction/helpers.go:761:12: the local error name `p1Err` should match the pattern `^.*\p{Ll}Err$` (check the config)
kubernetes/pkg/kubelet/eviction/helpers.go:762:12: the local error name `p2Err` should match the pattern `^.*\p{Ll}Err$` (check the config)
kubernetes/pkg/kubelet/images/image_manager.go:391:63: the local error name `errRes` should match the pattern `^.*\p{Ll}Err$` (check the config)
kubernetes/pkg/kubelet/images/image_manager_test.go:1350:3: the local error name `testInput` should match the pattern `^.*\p{Ll}Err$` (check the config)
kubernetes/pkg/kubelet/kubelet_node_status_test.go:1392:2: the local error name `alreadyExists` should match the pattern `^.*\p{Ll}Err$` (check the config)
kubernetes/pkg/kubelet/kubelet_test.go:2150:2: the local error name `testErrorReason` should match the pattern `^.*\p{Ll}Err$` (check the config)
kubernetes/pkg/kubelet/kuberuntime/kuberuntime_container_test.go:1082:21: the local error name `errCreate` should match the pattern `^.*\p{Ll}Err$` (check the config)
kubernetes/pkg/kubelet/kuberuntime/kuberuntime_manager.go:1017:6: the local error name `errResize` should match the pattern `^.*\p{Ll}Err$` (check the config)
kubernetes/pkg/kubelet/kuberuntime/kuberuntime_manager_test.go:4096:2: the local error name `errTest` should match the pattern `^.*\p{Ll}Err$` (check the config)
kubernetes/pkg/kubelet/pluginmanager/pluginwatcher/plugin_watcher_others_test.go:32:14: the local error name `errExpected` should match the pattern `^.*\p{Ll}Err$` (check the config)
kubernetes/pkg/kubelet/stats/cadvisor_stats_provider.go:289:132: the local error name `errCall` should match the pattern `^.*\p{Ll}Err$` (check the config)
kubernetes/pkg/kubelet/stats/cri_stats_provider.go:505:127: the local error name `errRet` should match the pattern `^.*\p{Ll}Err$` (check the config)
kubernetes/pkg/kubelet/volumemanager/reconciler/reconciler_common.go:207:99: the local error name `podExistError` should match the pattern `^.*\p{Ll}Err$` (check the config)
kubernetes/pkg/kubelet/volumemanager/volume_manager_fake.go:41:93: the local error name `unmountError` should match the pattern `^.*\p{Ll}Err$` (check the config)
...
```

</details>

<details>
  <summary>Traefik</summary>

```text
$ errname -include-local-scopes ./...
traefik/cmd/healthcheck/healthcheck.go:29:9: the local error name `errPing` should match the pattern `^.*\p{Ll}Err$` (check the config)
traefik/cmd/traefik/traefik.go:150:11: the local error name `errHealthCheck` should match the pattern `^.*\p{Ll}Err$` (check the config)
traefik/integration/access_log_test.go:717:9: the local error name `errStat` should match the pattern `^.*\p{Ll}Err$` (check the config)
traefik/integration/acme_test.go:118:9: the local error name `errGet` should match the pattern `^.*\p{Ll}Err$` (check the config)
traefik/integration/acme_test.go:483:6: the local error name `errGet` should match the pattern `^.*\p{Ll}Err$` (check the config)
traefik/integration/integration_test.go:88:13: the local error name `errRead` should match the pattern `^.*\p{Ll}Err$` (check the config)
traefik/integration/integration_test.go:101:3: the local error name `errRemove` should match the pattern `^.*\p{Ll}Err$` (check the config)
traefik/integration/integration_test.go:372:12: the local error name `errR` should match the pattern `^.*\p{Ll}Err$` (check the config)
traefik/pkg/middlewares/auth/forward.go:209:8: the local error name `readError` should match the pattern `^.*\p{Ll}Err$` (check the config)
traefik/pkg/muxer/tcp/matcher_v2.go:166:8: the local error name `errBraces` should match the pattern `^.*\p{Ll}Err$` (check the config)
traefik/pkg/provider/acme/provider.go:313:8: the local error name `errR` should match the pattern `^.*\p{Ll}Err$` (check the config)
traefik/pkg/provider/docker/config_test.go:4103:26: the local error name `actualError` should match the pattern `^.*\p{Ll}Err$` (check the config)
traefik/pkg/provider/kubernetes/crd/kubernetes_http.go:97:5: the local error name `errBuild` should match the pattern `^.*\p{Ll}Err$` (check the config)
traefik/pkg/provider/kv/kv.go:111:20: the local error name `errC` should match the pattern `^.*\p{Ll}Err$` (check the config)
traefik/pkg/proxy/fast/connpool.go:146:8: the local error name `errT` should match the pattern `^.*\p{Ll}Err$` (check the config)
traefik/pkg/server/middleware/middlewares.go:120:2: the local error name `badConf` should match the pattern `^.*\p{Ll}Err$` (check the config)
traefik/pkg/server/router/tcp/manager.go:346:4: the local error name `asciiError` should match the pattern `^.*\p{Ll}Err$` (check the config)
traefik/pkg/tcp/proxy.go:80:2: the local error name `errClose` should match the pattern `^.*\p{Ll}Err$` (check the config)
traefik/pkg/types/tls.go:37:9: the local error name `errCA` should match the pattern `^.*\p{Ll}Err$` (check the config)
```

</details>

<details>
  <summary>Terraform</summary>

```text
$ errname -include-local-scopes ./...
terraform/internal/addrs/checkable.go:97:13: the local error name `parseDiags` should match the pattern `^.*\p{Ll}Err$` (check the config)
terraform/internal/addrs/move_endpoint_module_test.go:256:17: the local error name `hclDiags` should match the pattern `^.*\p{Ll}Err$` (check the config)
terraform/internal/addrs/parse_ref_test.go:134:15: the local error name `travDiags` should match the pattern `^.*\p{Ll}Err$` (check the config)
terraform/internal/addrs/partial_expanded_test.go:375:15: the local error name `traversalDiags` should match the pattern `^.*\p{Ll}Err$` (check the config)
terraform/internal/backend/local/backend_local.go:148:22: the local error name `configDiags` should match the pattern `^.*\p{Ll}Err$` (check the config)
terraform/internal/backend/local/backend_local.go:492:7: the local error name `valDiags` should match the pattern `^.*\p{Ll}Err$` (check the config)
terraform/internal/backend/local/backend_local.go:526:9: the local error name `valueDiags` should match the pattern `^.*\p{Ll}Err$` (check the config)
terraform/internal/backend/remote/backend_context.go:258:7: the local error name `exprDiags` should match the pattern `^.*\p{Ll}Err$` (check the config)
terraform/internal/backend/remote/backend_context.go:261:8: the local error name `moreDiags` should match the pattern `^.*\p{Ll}Err$` (check the config)
terraform/internal/backend/testing.go:41:7: the local error name `decDiags` should match the pattern `^.*\p{Ll}Err$` (check the config)
terraform/internal/cloud/backend.go:828:12: the local error name `errFromTagCheck` should match the pattern `^.*\p{Ll}Err$` (check the config)
terraform/internal/cloud/test.go:142:6: the local error name `parserError` should match the pattern `^.*\p{Ll}Err$` (check the config)
terraform/internal/cloudplugin/cloudplugin1/grpc_client_test.go:21:123: the local error name `executeError` should match the pattern `^.*\p{Ll}Err$` (check the config)
terraform/internal/command/arguments/extended.go:111:14: the local error name `syntaxDiags` should match the pattern `^.*\p{Ll}Err$` (check the config)
terraform/internal/command/init.go:612:11: the local error name `errorTy` should match the pattern `^.*\p{Ll}Err$` (check the config)
terraform/internal/command/init.go:1026:7: the local error name `schemaDiags` should match the pattern `^.*\p{Ll}Err$` (check the config)
terraform/internal/command/providers.go:112:8: the local error name `reqDiags` should match the pattern `^.*\p{Ll}Err$` (check the config)
terraform/internal/command/show.go:199:8: the local error name `unLocal` should match the pattern `^.*\p{Ll}Err$` (check the config)
terraform/internal/command/show.go:200:8: the local error name `unState` should match the pattern `^.*\p{Ll}Err$` (check the config)
terraform/internal/command/show.go:201:8: the local error name `unMisc` should match the pattern `^.*\p{Ll}Err$` (check the config)
terraform/internal/command/views/hook_json_test.go:223:2: the local error name `provisionError` should match the pattern `^.*\p{Ll}Err$` (check the config)
terraform/internal/command/views/hook_json_test.go:227:2: the local error name `applyError` should match the pattern `^.*\p{Ll}Err$` (check the config)
terraform/internal/configs/compat_shim.go:68:13: the local error name `tDiags` should match the pattern `^.*\p{Ll}Err$` (check the config)
terraform/internal/configs/config.go:380:14: the local error name `childDiags` should match the pattern `^.*\p{Ll}Err$` (check the config)
terraform/internal/configs/config.go:398:13: the local error name `runDiags` should match the pattern `^.*\p{Ll}Err$` (check the config)
...
```

</details>
