package protocol

import "fmt"

// ---------------------------------------------------------------------------
// OpCode
// ---------------------------------------------------------------------------

// OpCode identifies the operation type of a protocol message.
type OpCode uint8

const (
	OpHandshake OpCode = 1
	OpSet       OpCode = 2
	OpGet       OpCode = 3
	OpUnlink    OpCode = 4
	OpMove      OpCode = 5
	OpList      OpCode = 6
	OpInfo      OpCode = 7
	OpRenew     OpCode = 8
	OpLock      OpCode = 9
	OpUnlock    OpCode = 10
	OpRetire    OpCode = 11
)

var opCodeNames = map[OpCode]string{
	OpHandshake: "Handshake",
	OpSet:       "Set",
	OpGet:       "Get",
	OpUnlink:    "Unlink",
	OpMove:      "Move",
	OpList:      "List",
	OpInfo:      "Info",
	OpRenew:     "Renew",
	OpLock:      "Lock",
	OpUnlock:    "Unlock",
	OpRetire:    "Retire",
}

// String returns the human-readable name of the OpCode.
func (o OpCode) String() string {
	if name, ok := opCodeNames[o]; ok {
		return name
	}
	return fmt.Sprintf("OpCode(%d)", o)
}

// Valid reports whether o is a known operation code.
func (o OpCode) Valid() bool {
	return o >= OpHandshake && o <= OpRetire
}

// ---------------------------------------------------------------------------
// StatusCode
// ---------------------------------------------------------------------------

// StatusCode indicates the result status of a response message.
type StatusCode uint8

const (
	StatusOK StatusCode = iota
	StatusError
	StatusNotFound
	StatusUnauthorized
	StatusLocked
	StatusVersionMismatch
	StatusProtocolError
	StatusFrameTooLarge
)

var statusCodeNames = map[StatusCode]string{
	StatusOK:              "OK",
	StatusError:           "Error",
	StatusNotFound:        "NotFound",
	StatusUnauthorized:    "Unauthorized",
	StatusLocked:          "Locked",
	StatusVersionMismatch: "VersionMismatch",
	StatusProtocolError:   "ProtocolError",
	StatusFrameTooLarge:   "FrameTooLarge",
}

// String returns the human-readable name of the StatusCode.
func (s StatusCode) String() string {
	if name, ok := statusCodeNames[s]; ok {
		return name
	}
	return fmt.Sprintf("StatusCode(%d)", s)
}

// ---------------------------------------------------------------------------
// Handshake
// ---------------------------------------------------------------------------

// HandshakeReq is sent by the client to initiate a session.
type HandshakeReq struct {
	Version uint8
	AppID   AppID
	Flags   CapFlags
}

// HandshakeResp is returned by the agent after evaluating the handshake.
type HandshakeResp struct {
	Status  StatusCode
	Version uint8
}

// ---------------------------------------------------------------------------
// Set
// ---------------------------------------------------------------------------

// SetReq stores a secret value under the given key for an application.
type SetReq struct {
	AppID AppID
	Key   KeyName
	Value []byte // max MaxSecretValueLen
	TTL   uint32 // seconds, 0 = no expiry
}

// ---------------------------------------------------------------------------
// Get
// ---------------------------------------------------------------------------

// GetReq retrieves the secret value for a key.
type GetReq struct {
	AppID AppID
	Key   KeyName
}

// GetResp carries the retrieved secret value.
type GetResp struct {
	Status StatusCode
	Value  []byte
}

// ---------------------------------------------------------------------------
// Unlink
// ---------------------------------------------------------------------------

// UnlinkReq removes a secret key from the keyring.
type UnlinkReq struct {
	AppID AppID
	Key   KeyName
}

// ---------------------------------------------------------------------------
// Move
// ---------------------------------------------------------------------------

// MoveReq moves (or copies) a secret key between application namespaces.
type MoveReq struct {
	SrcAppID  AppID
	DestAppID AppID
	Key       KeyName
	Exclude   bool // unlink from source after move
}

// ---------------------------------------------------------------------------
// List
// ---------------------------------------------------------------------------

// ListReq requests a listing of keys. An empty AppID lists all applications.
type ListReq struct {
	AppID AppID // empty = list all apps
}

// ListEntry is a single item in a list response.
type ListEntry struct {
	AppID AppID
	Key   KeyName
}

// ListResp carries the key listing.
type ListResp struct {
	Status  StatusCode
	Entries []ListEntry
}

// ---------------------------------------------------------------------------
// Info
// ---------------------------------------------------------------------------

// InfoReq requests metadata about a specific key.
type InfoReq struct {
	AppID AppID
	Key   KeyName
}

// InfoResp carries key metadata.
type InfoResp struct {
	Status StatusCode
	KeyID  int32
	TTL    uint32 // remaining seconds, 0 = no expiry
	Size   uint32 // payload size in bytes
}

// ---------------------------------------------------------------------------
// Renew
// ---------------------------------------------------------------------------

// RenewReq updates the value and/or TTL of an existing key.
type RenewReq struct {
	AppID AppID
	Key   KeyName
	Value []byte
	TTL   uint32 // seconds
}

// ---------------------------------------------------------------------------
// Lock / Unlock
// ---------------------------------------------------------------------------

// LockReq requests the agent to enter the locked state.
type LockReq struct{}

// UnlockReq requests the agent to leave the locked state.
type UnlockReq struct {
	Secret []byte // passphrase or master key material
}

// ---------------------------------------------------------------------------
// Retire
// ---------------------------------------------------------------------------

// RetireReq removes all keys for an application namespace.
type RetireReq struct {
	AppID AppID
}

// ---------------------------------------------------------------------------
// GenericResp
// ---------------------------------------------------------------------------

// GenericResp is used for operations that return only a status.
type GenericResp struct {
	Status StatusCode
}
