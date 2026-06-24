package protocol

import "errors"

// ---------------------------------------------------------------------------
// ErrorKind
// ---------------------------------------------------------------------------

// ErrorKind classifies protocol and domain errors.
type ErrorKind uint8

const (
	// ErrKindNotFound indicates the requested key does not exist.
	ErrKindNotFound ErrorKind = iota + 1
	// ErrKindAuth indicates an authentication or authorization failure.
	ErrKindAuth
	// ErrKindLocked indicates the keyring or key is locked.
	ErrKindLocked
	// ErrKindProtocol indicates a protocol-level error (bad frame, bad field, etc.).
	ErrKindProtocol
	// ErrKindOversize indicates that a value exceeds a protocol size limit.
	ErrKindOversize
	// ErrKindKeyctl indicates a failure in the underlying keyctl / keyring syscall layer.
	ErrKindKeyctl
	// ErrKindTransport indicates a transport-level (network / socket) error.
	ErrKindTransport
)

// String returns a human-readable label for the ErrorKind.
func (k ErrorKind) String() string {
	switch k {
	case ErrKindNotFound:
		return "not_found"
	case ErrKindAuth:
		return "auth"
	case ErrKindLocked:
		return "locked"
	case ErrKindProtocol:
		return "protocol"
	case ErrKindOversize:
		return "oversize"
	case ErrKindKeyctl:
		return "keyctl"
	case ErrKindTransport:
		return "transport"
	default:
		return "unknown"
	}
}

// ---------------------------------------------------------------------------
// StatusCode ↔ ErrorKind mapping
//
// StatusCode itself is defined in message.go.
// ---------------------------------------------------------------------------

// StatusForKind returns the StatusCode that corresponds to the given ErrorKind.
func StatusForKind(k ErrorKind) StatusCode {
	switch k {
	case ErrKindNotFound:
		return StatusNotFound
	case ErrKindAuth:
		return StatusUnauthorized
	case ErrKindLocked:
		return StatusLocked
	case ErrKindProtocol:
		return StatusProtocolError
	case ErrKindOversize:
		return StatusFrameTooLarge
	case ErrKindKeyctl:
		return StatusError
	case ErrKindTransport:
		return StatusError
	default:
		return StatusError
	}
}

// KindForStatus returns the ErrorKind that corresponds to the given StatusCode.
// StatusOK maps to the zero ErrorKind (0), which is not a valid kind.
func KindForStatus(c StatusCode) ErrorKind {
	switch c {
	case StatusNotFound:
		return ErrKindNotFound
	case StatusUnauthorized:
		return ErrKindAuth
	case StatusLocked:
		return ErrKindLocked
	case StatusProtocolError:
		return ErrKindProtocol
	case StatusFrameTooLarge:
		return ErrKindOversize
	default:
		return ErrorKind(0)
	}
}

// ---------------------------------------------------------------------------
// Error
// ---------------------------------------------------------------------------

// Error is the canonical error type for the keybox protocol layer.
type Error struct {
	// Kind classifies the error.
	Kind ErrorKind
	// Op is the logical operation that failed (e.g. "get", "set", "parse-appid").
	Op string
	// Message is a human-readable description when no underlying cause exists.
	Message string
	// Cause is the underlying error, if any.
	Cause error
}

// NewError creates a new *Error with the given kind, operation, and message.
func NewError(kind ErrorKind, op, message string) *Error {
	return &Error{Kind: kind, Op: op, Message: message}
}

// WrapError creates a new *Error that wraps an underlying cause.
func WrapError(kind ErrorKind, op string, cause error) *Error {
	return &Error{Kind: kind, Op: op, Cause: cause}
}

// Error implements the error interface.
//
// Format: "keybox <op>: <detail>"
// where detail is either Message or Cause.Error().
func (e *Error) Error() string {
	detail := e.Message
	if e.Cause != nil {
		detail = e.Cause.Error()
	}

	if e.Op != "" {
		return "keybox " + e.Op + ": " + detail
	}
	return "keybox: " + detail
}

// Unwrap returns the underlying cause, or nil.
func (e *Error) Unwrap() error {
	return e.Cause
}

// Is supports errors.Is by matching on Kind alone. This allows callers to
// write:
//
//	errors.Is(err, NewError(ErrKindNotFound, "", ""))
func (e *Error) Is(target error) bool {
	var t *Error
	if errors.As(target, &t) {
		return e.Kind == t.Kind
	}
	return false
}

// ---------------------------------------------------------------------------
// Convenience predicates
// ---------------------------------------------------------------------------

// IsNotFound reports whether err is (or wraps) an Error with kind ErrKindNotFound.
func IsNotFound(err error) bool {
	return errors.Is(err, &Error{Kind: ErrKindNotFound})
}

// IsAuth reports whether err is (or wraps) an Error with kind ErrKindAuth.
func IsAuth(err error) bool {
	return errors.Is(err, &Error{Kind: ErrKindAuth})
}

// IsLocked reports whether err is (or wraps) an Error with kind ErrKindLocked.
func IsLocked(err error) bool {
	return errors.Is(err, &Error{Kind: ErrKindLocked})
}

// IsProtocol reports whether err is (or wraps) an Error with kind ErrKindProtocol.
func IsProtocol(err error) bool {
	return errors.Is(err, &Error{Kind: ErrKindProtocol})
}

// IsOversize reports whether err is (or wraps) an Error with kind ErrKindOversize.
func IsOversize(err error) bool {
	return errors.Is(err, &Error{Kind: ErrKindOversize})
}
