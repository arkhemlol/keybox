package protocol

import (
	"strings"
	"testing"
)

// ---------------------------------------------------------------------------
// helpers
// ---------------------------------------------------------------------------

func mustParseAppID(t *testing.T, s string) AppID {
	t.Helper()
	id, err := ParseAppID(s)
	if err != nil {
		t.Fatalf("ParseAppID(%q) unexpected error: %v", s, err)
	}
	return id
}

func mustParseKeyName(t *testing.T, s string) KeyName {
	t.Helper()
	k, err := ParseKeyName(s)
	if err != nil {
		t.Fatalf("ParseKeyName(%q) unexpected error: %v", s, err)
	}
	return k
}

func repeatByte(b byte, n int) string {
	return strings.Repeat(string(b), n)
}

// ---------------------------------------------------------------------------
// AppID tests
// ---------------------------------------------------------------------------

func TestAppIDZeroValue(t *testing.T) {
	var id AppID
	if id != AppID("") {
		t.Fatalf("zero AppID should equal AppID(\"\")")
	}
	if !id.IsZero() {
		t.Fatalf("zero AppID: IsZero() = false, want true")
	}
}

func TestAppIDParseValid(t *testing.T) {
	id := mustParseAppID(t, "myapp")
	if id.String() != "myapp" {
		t.Fatalf("String() = %q, want %q", id.String(), "myapp")
	}
	if id.IsZero() {
		t.Fatalf("parsed AppID should not be zero")
	}
}

func TestAppIDParseEmpty(t *testing.T) {
	_, err := ParseAppID("")
	if err == nil {
		t.Fatalf("ParseAppID(\"\") should return error")
	}
}

func TestAppIDParseTooLong(t *testing.T) {
	long := repeatByte('a', 256)
	_, err := ParseAppID(long)
	if err == nil {
		t.Fatalf("ParseAppID(256-byte string) should return error")
	}
}

func TestAppIDParseMaxLen(t *testing.T) {
	maxLen := repeatByte('a', 255)
	id := mustParseAppID(t, maxLen)
	if len(id.String()) != 255 {
		t.Fatalf("String() length = %d, want 255", len(id.String()))
	}
}

func TestAppIDParseNonASCII(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{"high byte 0x7F", string([]byte{0x7F})},
		{"high byte 0x80", string([]byte{0x80})},
		{"high byte 0xFF", string([]byte{0xFF})},
		{"low byte 0x00", string([]byte{0x00})},
		{"low byte 0x1F", string([]byte{0x1F})},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ParseAppID(tc.input)
			if err == nil {
				t.Fatalf("ParseAppID(%q) should return error for non-ASCII/control byte", tc.input)
			}
		})
	}
}

func TestAppIDParseWhitespace(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{"space", "my app"},
		{"tab", "my\tapp"},
		{"newline", "my\napp"},
		{"leading space", " myapp"},
		{"trailing space", "myapp "},
		{"only space", " "},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ParseAppID(tc.input)
			if err == nil {
				t.Fatalf("ParseAppID(%q) should return error for whitespace", tc.input)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// KeyName tests
// ---------------------------------------------------------------------------

func TestKeyNameZeroValue(t *testing.T) {
	var k KeyName
	if k != KeyName("") {
		t.Fatalf("zero KeyName should equal KeyName(\"\")")
	}
	if !k.IsZero() {
		t.Fatalf("zero KeyName: IsZero() = false, want true")
	}
}

func TestKeyNameParseValid(t *testing.T) {
	k := mustParseKeyName(t, "my-secret-key")
	if k.String() != "my-secret-key" {
		t.Fatalf("String() = %q, want %q", k.String(), "my-secret-key")
	}
	if k.IsZero() {
		t.Fatalf("parsed KeyName should not be zero")
	}
}

func TestKeyNameParseEmpty(t *testing.T) {
	_, err := ParseKeyName("")
	if err == nil {
		t.Fatalf("ParseKeyName(\"\") should return error")
	}
}

func TestKeyNameParseTooLong(t *testing.T) {
	long := repeatByte('k', 256)
	_, err := ParseKeyName(long)
	if err == nil {
		t.Fatalf("ParseKeyName(256-byte string) should return error")
	}
}

func TestKeyNameParseMaxLen(t *testing.T) {
	maxLen := repeatByte('k', 255)
	k := mustParseKeyName(t, maxLen)
	if len(k.String()) != 255 {
		t.Fatalf("String() length = %d, want 255", len(k.String()))
	}
}

func TestKeyNameParseNonASCII(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{"high byte 0x7F", string([]byte{0x7F})},
		{"high byte 0x80", string([]byte{0x80})},
		{"high byte 0xFF", string([]byte{0xFF})},
		{"low byte 0x00", string([]byte{0x00})},
		{"low byte 0x1F", string([]byte{0x1F})},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ParseKeyName(tc.input)
			if err == nil {
				t.Fatalf("ParseKeyName(%q) should return error for non-ASCII/control byte", tc.input)
			}
		})
	}
}

func TestKeyNameParseWhitespace(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{"space", "my key"},
		{"tab", "my\tkey"},
		{"newline", "my\nkey"},
		{"leading space", " mykey"},
		{"trailing space", "mykey "},
		{"only space", " "},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ParseKeyName(tc.input)
			if err == nil {
				t.Fatalf("ParseKeyName(%q) should return error for whitespace", tc.input)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// Endpoint tests
// ---------------------------------------------------------------------------

func TestEndpointDefault(t *testing.T) {
	ep := DefaultEndpoint()
	if ep.Scheme != "unix" {
		t.Fatalf("DefaultEndpoint().Scheme = %q, want %q", ep.Scheme, "unix")
	}
	if ep.Address != "/run/keybox/keybox.sock" {
		t.Fatalf("DefaultEndpoint().Address = %q, want %q", ep.Address, "/run/keybox/keybox.sock")
	}
}

func TestEndpointParseUnixScheme(t *testing.T) {
	ep, err := ParseEndpoint("unix:/tmp/test.sock")
	if err != nil {
		t.Fatalf("ParseEndpoint(\"unix:/tmp/test.sock\") error: %v", err)
	}
	if ep.Scheme != "unix" {
		t.Fatalf("Scheme = %q, want %q", ep.Scheme, "unix")
	}
	if ep.Address != "/tmp/test.sock" {
		t.Fatalf("Address = %q, want %q", ep.Address, "/tmp/test.sock")
	}
}

func TestEndpointParseTCPScheme(t *testing.T) {
	ep, err := ParseEndpoint("tcp:127.0.0.1:9090")
	if err != nil {
		t.Fatalf("ParseEndpoint(\"tcp:127.0.0.1:9090\") error: %v", err)
	}
	if ep.Scheme != "tcp" {
		t.Fatalf("Scheme = %q, want %q", ep.Scheme, "tcp")
	}
	if ep.Address != "127.0.0.1:9090" {
		t.Fatalf("Address = %q, want %q", ep.Address, "127.0.0.1:9090")
	}
}

func TestEndpointParseBarePath(t *testing.T) {
	ep, err := ParseEndpoint("/tmp/test.sock")
	if err != nil {
		t.Fatalf("ParseEndpoint(\"/tmp/test.sock\") error: %v", err)
	}
	if ep.Scheme != "unix" {
		t.Fatalf("Scheme = %q, want %q (default)", ep.Scheme, "unix")
	}
	if ep.Address != "/tmp/test.sock" {
		t.Fatalf("Address = %q, want %q", ep.Address, "/tmp/test.sock")
	}
}

func TestEndpointParseEmpty(t *testing.T) {
	_, err := ParseEndpoint("")
	if err == nil {
		t.Fatalf("ParseEndpoint(\"\") should return error")
	}
}

func TestEndpointParseUnknownScheme(t *testing.T) {
	_, err := ParseEndpoint("http:foo")
	if err == nil {
		t.Fatalf("ParseEndpoint(\"http:foo\") should return error for unknown scheme")
	}
}

func TestEndpointZeroValue(t *testing.T) {
	var ep Endpoint
	if !ep.IsZero() {
		t.Fatalf("zero Endpoint: IsZero() = false, want true")
	}
}

func TestEndpointString(t *testing.T) {
	ep := Endpoint{Scheme: "unix", Address: "/foo"}
	got := ep.String()
	if got != "unix:/foo" {
		t.Fatalf("String() = %q, want %q", got, "unix:/foo")
	}
}

func TestEndpointNetwork(t *testing.T) {
	cases := []struct {
		scheme string
		want   string
	}{
		{"unix", "unix"},
		{"tcp", "tcp"},
	}
	for _, tc := range cases {
		t.Run(tc.scheme, func(t *testing.T) {
			ep := Endpoint{Scheme: tc.scheme}
			got := ep.Network()
			if got != tc.want {
				t.Fatalf("Network() = %q, want %q", got, tc.want)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// CapFlags tests
// ---------------------------------------------------------------------------

func TestCapFlagsHas(t *testing.T) {
	flags := CapEnvDocker | CapTransportUnix

	if !flags.Has(CapEnvDocker) {
		t.Fatalf("(CapEnvDocker | CapTransportUnix).Has(CapEnvDocker) = false, want true")
	}
	if !flags.Has(CapTransportUnix) {
		t.Fatalf("(CapEnvDocker | CapTransportUnix).Has(CapTransportUnix) = false, want true")
	}
	if flags.Has(CapEnvLinux) {
		t.Fatalf("(CapEnvDocker | CapTransportUnix).Has(CapEnvLinux) = true, want false")
	}
}

func TestCapFlagsSanitize(t *testing.T) {
	dirty := CapFlags(0xFFFFFFFF)
	clean := dirty.Sanitize()

	// All known flags must still be set.
	knownFlags := []struct {
		name string
		flag CapFlags
	}{
		{"CapEnvDocker", CapEnvDocker},
		{"CapEnvLinux", CapEnvLinux},
		{"CapEnvPodman", CapEnvPodman},
		{"CapEnvSwarm", CapEnvSwarm},
		{"CapEnvK8s", CapEnvK8s},
		{"CapTransportUnix", CapTransportUnix},
		{"CapTransportTCP", CapTransportTCP},
		{"CapCloudRenewal", CapCloudRenewal},
	}
	for _, kf := range knownFlags {
		if !clean.Has(kf.flag) {
			t.Errorf("Sanitize(): known flag %s was cleared", kf.name)
		}
	}

	// Build expected known mask from all known flags.
	var knownMask CapFlags
	for _, kf := range knownFlags {
		knownMask |= kf.flag
	}

	// No unknown bits should remain.
	unknown := clean &^ knownMask
	if unknown != 0 {
		t.Fatalf("Sanitize(): unknown bits 0x%08X remain after sanitize", uint32(unknown))
	}
}

func TestCapFlagsSanitizePreservesKnown(t *testing.T) {
	original := CapEnvDocker | CapCloudRenewal
	sanitized := original.Sanitize()
	if sanitized != original {
		t.Fatalf("Sanitize() = 0x%08X, want 0x%08X", uint32(sanitized), uint32(original))
	}
}
