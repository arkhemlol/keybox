// Package protocol defines the binary IPC protocol used for communication
// between keybox clients and the daemon, including framing, message types,
// parsing, encoding, and protocol constants.
package protocol

const (
	// MaxKeyNameLen is the maximum allowed length of a key name in bytes.
	MaxKeyNameLen = 255

	// MaxSecretValueLen is the maximum allowed length of a secret value in bytes.
	MaxSecretValueLen = 32768

	// ProtocolVersion is the current version of the binary IPC protocol.
	ProtocolVersion = 1

	// MaxFrameSize will be derived from MaxKeyNameLen, MaxSecretValueLen,
	// and the protocol header/envelope overhead once the protocol is fully defined.
	MaxFrameSize = 0
)
