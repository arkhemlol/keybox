package protocol

import (
	"errors"
	"fmt"
	"testing"
)

// ---------------------------------------------------------------------------
// Error formatting
// ---------------------------------------------------------------------------

func TestErrorFormat(t *testing.T) {
	err := NewError(ErrKindNotFound, "get", "key not found")
	got := err.Error()
	want := "keybox get: key not found"
	if got != want {
		t.Fatalf("Error() = %q, want %q", got, want)
	}
}

func TestErrorFormatWithCause(t *testing.T) {
	cause := fmt.Errorf("underlying problem")
	err := WrapError(ErrKindKeyctl, "set", cause)
	got := err.Error()
	want := "keybox set: underlying problem"
	if got != want {
		t.Fatalf("Error() = %q, want %q", got, want)
	}
}

// ---------------------------------------------------------------------------
// Unwrap
// ---------------------------------------------------------------------------

func TestErrorUnwrap(t *testing.T) {
	cause := fmt.Errorf("root cause")
	err := WrapError(ErrKindKeyctl, "set", cause)

	unwrapped := err.Unwrap()
	if unwrapped != cause {
		t.Fatalf("Unwrap() = %v, want %v", unwrapped, cause)
	}
}

// ---------------------------------------------------------------------------
// errors.Is matching
// ---------------------------------------------------------------------------

func TestErrorIsMatchesKind(t *testing.T) {
	err := NewError(ErrKindNotFound, "get", "x")
	target := NewError(ErrKindNotFound, "", "")
	if !errors.Is(err, target) {
		t.Fatalf("errors.Is(%v, %v) = false, want true (same Kind)", err, target)
	}
}

func TestErrorIsDoesNotMatchDifferentKind(t *testing.T) {
	err := NewError(ErrKindNotFound, "get", "x")
	target := NewError(ErrKindAuth, "", "")
	if errors.Is(err, target) {
		t.Fatalf("errors.Is(%v, %v) = true, want false (different Kind)", err, target)
	}
}

// ---------------------------------------------------------------------------
// Convenience predicates
// ---------------------------------------------------------------------------

func TestIsNotFound(t *testing.T) {
	if !IsNotFound(NewError(ErrKindNotFound, "get", "x")) {
		t.Fatalf("IsNotFound(ErrKindNotFound) = false, want true")
	}
	if IsNotFound(NewError(ErrKindAuth, "get", "x")) {
		t.Fatalf("IsNotFound(ErrKindAuth) = true, want false")
	}
}

func TestIsLocked(t *testing.T) {
	if !IsLocked(NewError(ErrKindLocked, "get", "x")) {
		t.Fatalf("IsLocked(ErrKindLocked) = false, want true")
	}
	if IsLocked(NewError(ErrKindNotFound, "get", "x")) {
		t.Fatalf("IsLocked(ErrKindNotFound) = true, want false")
	}
}

func TestIsAuth(t *testing.T) {
	if !IsAuth(NewError(ErrKindAuth, "get", "x")) {
		t.Fatalf("IsAuth(ErrKindAuth) = false, want true")
	}
	if IsAuth(NewError(ErrKindNotFound, "get", "x")) {
		t.Fatalf("IsAuth(ErrKindNotFound) = true, want false")
	}
}

func TestIsProtocol(t *testing.T) {
	if !IsProtocol(NewError(ErrKindProtocol, "get", "x")) {
		t.Fatalf("IsProtocol(ErrKindProtocol) = false, want true")
	}
	if IsProtocol(NewError(ErrKindNotFound, "get", "x")) {
		t.Fatalf("IsProtocol(ErrKindNotFound) = true, want false")
	}
}

func TestIsOversize(t *testing.T) {
	if !IsOversize(NewError(ErrKindOversize, "get", "x")) {
		t.Fatalf("IsOversize(ErrKindOversize) = false, want true")
	}
	if IsOversize(NewError(ErrKindNotFound, "get", "x")) {
		t.Fatalf("IsOversize(ErrKindNotFound) = true, want false")
	}
}

// ---------------------------------------------------------------------------
// StatusCode ↔ ErrorKind round-trip
// ---------------------------------------------------------------------------

func TestStatusForKindRoundTrip(t *testing.T) {
	// Kinds that have a unique, lossless round-trip through StatusCode.
	roundTrippable := []ErrorKind{
		ErrKindNotFound,
		ErrKindAuth,
		ErrKindLocked,
		ErrKindProtocol,
		ErrKindOversize,
	}

	for _, kind := range roundTrippable {
		t.Run(kind.String(), func(t *testing.T) {
			status := StatusForKind(kind)
			gotKind := KindForStatus(status)
			if gotKind != kind {
				t.Fatalf("KindForStatus(StatusForKind(%v)) = %v, want %v (status=%d)",
					kind, gotKind, kind, uint8(status))
			}
		})
	}
}

// ---------------------------------------------------------------------------
// ErrorKind.String coverage
// ---------------------------------------------------------------------------

func TestErrorKindStringCoversAll(t *testing.T) {
	allKinds := []ErrorKind{
		ErrKindNotFound,
		ErrKindAuth,
		ErrKindLocked,
		ErrKindProtocol,
		ErrKindOversize,
		ErrKindKeyctl,
		ErrKindTransport,
	}

	for _, kind := range allKinds {
		s := kind.String()
		if s == "" {
			t.Errorf("ErrorKind(%d).String() returned empty string", uint8(kind))
		}
		if s == "unknown" {
			t.Errorf("ErrorKind(%d).String() = %q, want a named string", uint8(kind), s)
		}
	}
}
