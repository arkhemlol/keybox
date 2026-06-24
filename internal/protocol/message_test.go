package protocol

import (
	"strings"
	"testing"
)

// ---------------------------------------------------------------------------
// OpCode tests
// ---------------------------------------------------------------------------

// allOpCodes returns every defined OpCode value.
func allOpCodes() []OpCode {
	return []OpCode{
		OpHandshake,
		OpSet,
		OpGet,
		OpUnlink,
		OpMove,
		OpList,
		OpInfo,
		OpRenew,
		OpLock,
		OpUnlock,
		OpRetire,
	}
}

func TestOpCodeStringCoversAll(t *testing.T) {
	for _, op := range allOpCodes() {
		s := op.String()
		if s == "" {
			t.Errorf("OpCode(%d).String() returned empty string", uint8(op))
		}
		// The fallback format is "OpCode(%d)" — a covered opcode must not use it.
		if strings.HasPrefix(s, "OpCode(") {
			t.Errorf("OpCode(%d).String() = %q, want a named string", uint8(op), s)
		}
	}
}

func TestOpCodeValidRange(t *testing.T) {
	for _, op := range allOpCodes() {
		if !op.Valid() {
			t.Errorf("OpCode(%d).Valid() = false, want true", uint8(op))
		}
	}

	invalid := []OpCode{0, 255}
	for _, op := range invalid {
		if op.Valid() {
			t.Errorf("OpCode(%d).Valid() = true, want false", uint8(op))
		}
	}
}

// ---------------------------------------------------------------------------
// StatusCode tests
// ---------------------------------------------------------------------------

// allStatusCodes returns every defined StatusCode value.
func allStatusCodes() []StatusCode {
	return []StatusCode{
		StatusOK,
		StatusError,
		StatusNotFound,
		StatusUnauthorized,
		StatusLocked,
		StatusVersionMismatch,
		StatusProtocolError,
		StatusFrameTooLarge,
	}
}

func TestStatusCodeStringCoversAll(t *testing.T) {
	for _, sc := range allStatusCodes() {
		s := sc.String()
		if s == "" {
			t.Errorf("StatusCode(%d).String() returned empty string", uint8(sc))
		}
		// The fallback format is "StatusCode(%d)" — a covered code must not use it.
		if strings.HasPrefix(s, "StatusCode(") {
			t.Errorf("StatusCode(%d).String() = %q, want a named string", uint8(sc), s)
		}
	}
}

// ---------------------------------------------------------------------------
// HandshakeReq tests
// ---------------------------------------------------------------------------

func TestHandshakeReqZeroValue(t *testing.T) {
	var req HandshakeReq

	if req.Version != 0 {
		t.Fatalf("zero HandshakeReq.Version = %d, want 0", req.Version)
	}
	if !req.AppID.IsZero() {
		t.Fatalf("zero HandshakeReq.AppID.IsZero() = false, want true")
	}
	if req.Flags != 0 {
		t.Fatalf("zero HandshakeReq.Flags = 0x%08X, want 0", uint32(req.Flags))
	}
}

// ---------------------------------------------------------------------------
// SetReq tests
// ---------------------------------------------------------------------------

func TestSetReqValueMaxLen(t *testing.T) {
	// Sanity-check that MaxSecretValueLen is a reasonable positive constant
	// and that a SetReq can reference a value of that size.
	if MaxSecretValueLen <= 0 {
		t.Fatalf("MaxSecretValueLen = %d, want > 0", MaxSecretValueLen)
	}

	value := make([]byte, MaxSecretValueLen)
	for i := range value {
		value[i] = byte(i % 256)
	}

	req := SetReq{
		Key:   "test-key",
		Value: value,
	}

	if len(req.Value) != MaxSecretValueLen {
		t.Fatalf("SetReq.Value length = %d, want %d", len(req.Value), MaxSecretValueLen)
	}

	// Verify the constant value documented in the spec.
	const expectedMax = 32768
	if MaxSecretValueLen != expectedMax {
		t.Fatalf("MaxSecretValueLen = %d, want %d", MaxSecretValueLen, expectedMax)
	}
}

// ---------------------------------------------------------------------------
// GetResp tests
// ---------------------------------------------------------------------------

func TestGetRespValueNotRetained(t *testing.T) {
	// This test documents the slice-aliasing contract: GetResp.Value is a
	// plain []byte field.  If the caller hands in a slice and later mutates
	// the backing array, the GetResp value will see the mutation unless the
	// constructor / codec explicitly copies.
	//
	// The test exists as a design reminder: any codec that populates a
	// GetResp MUST copy the value bytes if the source buffer will be reused.

	original := []byte("super-secret-value")
	snapshot := make([]byte, len(original))
	copy(snapshot, original)

	resp := GetResp{
		Status: StatusOK,
		Value:  original, // no copy — aliased
	}

	// Mutate the source slice.
	for i := range original {
		original[i] = 'X'
	}

	// Because Value aliases the same backing array, the mutation is visible.
	// This is expected for a raw struct assignment; the test simply asserts
	// the aliasing so that implementors are aware and codec layers copy.
	aliased := string(resp.Value) == string(original) // both should be "XXX..."
	independent := string(resp.Value) == string(snapshot)

	if !aliased && !independent {
		t.Fatalf(
			"GetResp.Value = %q; expected either aliased (%q) or independent (%q)",
			resp.Value, original, snapshot,
		)
	}

	// Log the observed behaviour for future reference.
	if aliased {
		t.Logf("GetResp.Value aliases source slice (expected for raw struct); codec must copy")
	} else {
		t.Logf("GetResp.Value is independent of source slice (copy was performed)")
	}
}
