package protocol

import (
	"fmt"
	"strings"
)

// ---------------------------------------------------------------------------
// AppID
// ---------------------------------------------------------------------------

// AppID identifies an application namespace within the keybox agent.
type AppID string

// ParseAppID validates s and returns an AppID.
// The value must be non-empty, at most 255 bytes, contain only ASCII
// printable characters (0x20–0x7E), and have no whitespace.
func ParseAppID(s string) (AppID, error) {
	if len(s) == 0 {
		return "", &Error{Kind: ErrKindProtocol, Op: "parse-appid", Message: "empty app ID"}
	}
	if len(s) > 255 {
		return "", &Error{Kind: ErrKindOversize, Op: "parse-appid", Message: fmt.Sprintf("app ID exceeds 255 bytes (%d)", len(s))}
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c < 0x21 || c > 0x7E { // 0x20 is space – excluded as whitespace
			return "", &Error{
				Kind:    ErrKindProtocol,
				Op:      "parse-appid",
				Message: fmt.Sprintf("invalid byte 0x%02X at position %d", c, i),
			}
		}
	}
	return AppID(s), nil
}

// String returns the underlying string value of the AppID.
func (a AppID) String() string { return string(a) }

// IsZero reports whether the AppID is the zero value.
func (a AppID) IsZero() bool { return a == "" }

// ---------------------------------------------------------------------------
// KeyName
// ---------------------------------------------------------------------------

// KeyName identifies a secret key within an application namespace.
type KeyName string

// ParseKeyName validates s and returns a KeyName.
// The value must be non-empty, at most MaxKeyNameLen bytes, contain only
// ASCII printable characters (0x20–0x7E), and have no whitespace.
func ParseKeyName(s string) (KeyName, error) {
	if len(s) == 0 {
		return "", &Error{Kind: ErrKindProtocol, Op: "parse-keyname", Message: "empty key name"}
	}
	if len(s) > MaxKeyNameLen {
		return "", &Error{Kind: ErrKindOversize, Op: "parse-keyname", Message: fmt.Sprintf("key name exceeds %d bytes (%d)", MaxKeyNameLen, len(s))}
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c < 0x21 || c > 0x7E { // 0x20 is space – excluded as whitespace
			return "", &Error{
				Kind:    ErrKindProtocol,
				Op:      "parse-keyname",
				Message: fmt.Sprintf("invalid byte 0x%02X at position %d", c, i),
			}
		}
	}
	return KeyName(s), nil
}

// String returns the underlying string value of the KeyName.
func (k KeyName) String() string { return string(k) }

// IsZero reports whether the KeyName is the zero value.
func (k KeyName) IsZero() bool { return k == "" }

// ---------------------------------------------------------------------------
// Endpoint
// ---------------------------------------------------------------------------

const (
	defaultScheme  = "unix"
	defaultAddress = "/run/keybox/keybox.sock"
)

// Endpoint describes a network endpoint the agent listens on or a client
// connects to.
type Endpoint struct {
	Scheme  string // "unix" or "tcp"
	Address string // path (unix) or host:port (tcp)
}

// DefaultEndpoint returns the default Unix-domain socket endpoint.
func DefaultEndpoint() Endpoint {
	return Endpoint{Scheme: defaultScheme, Address: defaultAddress}
}

// ParseEndpoint parses a raw endpoint string.
//
// Accepted formats:
//
//	"unix:/path/to.sock"
//	"tcp:host:port"
//	"/path/to.sock"          (implied unix scheme)
//	"relative.sock"          (implied unix scheme)
func ParseEndpoint(raw string) (Endpoint, error) {
	if raw == "" {
		return Endpoint{}, &Error{Kind: ErrKindTransport, Op: "parse-endpoint", Message: "empty endpoint string"}
	}

	// Try to split on known scheme prefixes.
	if strings.HasPrefix(raw, "unix:") {
		addr := raw[len("unix:"):]
		if addr == "" {
			return Endpoint{}, &Error{Kind: ErrKindTransport, Op: "parse-endpoint", Message: "empty address after unix: scheme"}
		}
		return Endpoint{Scheme: "unix", Address: addr}, nil
	}

	if strings.HasPrefix(raw, "tcp:") {
		addr := raw[len("tcp:"):]
		if addr == "" {
			return Endpoint{}, &Error{Kind: ErrKindTransport, Op: "parse-endpoint", Message: "empty address after tcp: scheme"}
		}
		return Endpoint{Scheme: "tcp", Address: addr}, nil
	}

	// If the string contains a colon, it looks like a scheme:address pair
	// with an unknown scheme — reject it.
	if i := strings.IndexByte(raw, ':'); i > 0 {
		scheme := raw[:i]
		return Endpoint{}, &Error{
			Kind:    ErrKindTransport,
			Op:      "parse-endpoint",
			Message: fmt.Sprintf("unsupported endpoint scheme %q", scheme),
		}
	}

	// No colon at all — assume unix and the whole string is the path.
	return Endpoint{Scheme: "unix", Address: raw}, nil
}

// String returns the canonical "scheme:address" representation.
func (e Endpoint) String() string {
	return e.Scheme + ":" + e.Address
}

// IsZero reports whether the Endpoint is the zero value.
func (e Endpoint) IsZero() bool {
	return e.Scheme == "" && e.Address == ""
}

// Network returns the Go net-package network name ("unix" or "tcp") suitable
// for use with net.Dial and net.Listen.
func (e Endpoint) Network() string {
	switch e.Scheme {
	case "tcp":
		return "tcp"
	default:
		return "unix"
	}
}

// ---------------------------------------------------------------------------
// CapFlags
// ---------------------------------------------------------------------------

// CapFlags is a bitmask of capability flags exchanged during the handshake.
type CapFlags uint32

const (
	// Environment capabilities.
	CapEnvDocker CapFlags = 1 << 0
	CapEnvLinux  CapFlags = 1 << 1
	CapEnvPodman CapFlags = 1 << 2 // reserved
	CapEnvSwarm  CapFlags = 1 << 3 // reserved
	CapEnvK8s    CapFlags = 1 << 4 // reserved

	// Transport capabilities.
	CapTransportUnix CapFlags = 1 << 8
	CapTransportTCP  CapFlags = 1 << 9

	// Feature capabilities.
	CapCloudRenewal CapFlags = 1 << 16

	// capKnownMask is the OR of every defined capability flag.
	capKnownMask CapFlags = CapEnvDocker |
		CapEnvLinux |
		CapEnvPodman |
		CapEnvSwarm |
		CapEnvK8s |
		CapTransportUnix |
		CapTransportTCP |
		CapCloudRenewal
)

// Has reports whether f contains all the bits in flag.
func (f CapFlags) Has(flag CapFlags) bool {
	return f&flag == flag
}

// Sanitize returns f with all unknown (reserved / future) bits zeroed out.
func (f CapFlags) Sanitize() CapFlags {
	return f & capKnownMask
}
