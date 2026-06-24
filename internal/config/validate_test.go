package config

import (
	"testing"
)

// ---------------------------------------------------------------------------
// ApplyDefaults tests
// ---------------------------------------------------------------------------

func TestApplyDefaultsFillsEmpty(t *testing.T) {
	var c Config
	c.ApplyDefaults()

	if c.Addr == "" {
		t.Fatal("ApplyDefaults() did not set Addr")
	}
	if c.Addr != DefaultAddr {
		t.Fatalf("Addr = %q, want %q", c.Addr, DefaultAddr)
	}

	if c.Mode == "" {
		t.Fatal("ApplyDefaults() did not set Mode")
	}
	if c.Mode != DefaultMode {
		t.Fatalf("Mode = %q, want %q", c.Mode, DefaultMode)
	}

	if c.MasterKeyPath == "" {
		t.Fatal("ApplyDefaults() did not set MasterKeyPath")
	}
	if c.MasterKeyPath != DefaultMasterKeyPath {
		t.Fatalf("MasterKeyPath = %q, want %q", c.MasterKeyPath, DefaultMasterKeyPath)
	}

	if c.CheckpointPath == "" {
		t.Fatal("ApplyDefaults() did not set CheckpointPath")
	}
	if c.CheckpointPath != DefaultCheckpointPath {
		t.Fatalf("CheckpointPath = %q, want %q", c.CheckpointPath, DefaultCheckpointPath)
	}
}

func TestApplyDefaultsPreservesExplicit(t *testing.T) {
	c := Config{
		Addr:           "tcp:127.0.0.1:7777",
		Mode:           ModePassphrase,
		MasterKeyPath:  "/custom/master.key",
		CheckpointPath: "/custom/checkpoint",
	}
	c.ApplyDefaults()

	if c.Addr != "tcp:127.0.0.1:7777" {
		t.Fatalf("ApplyDefaults() overwrote Addr: got %q", c.Addr)
	}
	if c.Mode != ModePassphrase {
		t.Fatalf("ApplyDefaults() overwrote Mode: got %q", c.Mode)
	}
	if c.MasterKeyPath != "/custom/master.key" {
		t.Fatalf("ApplyDefaults() overwrote MasterKeyPath: got %q", c.MasterKeyPath)
	}
	if c.CheckpointPath != "/custom/checkpoint" {
		t.Fatalf("ApplyDefaults() overwrote CheckpointPath: got %q", c.CheckpointPath)
	}
}

// ---------------------------------------------------------------------------
// Validate tests
// ---------------------------------------------------------------------------

// validAutoConfig returns a minimal Config that passes Validate() in automatic mode.
func validAutoConfig(t *testing.T) Config {
	t.Helper()
	return Config{
		Addr:           DefaultAddr,
		Mode:           ModeAutomatic,
		MasterKeyPath:  DefaultMasterKeyPath,
		CheckpointPath: DefaultCheckpointPath,
	}
}

// validPassConfig returns a minimal Config that passes Validate() in passphrase mode.
func validPassConfig(t *testing.T) Config {
	t.Helper()
	return Config{
		Addr:           DefaultAddr,
		Mode:           ModePassphrase,
		MasterKeyPath:  "", // not required in passphrase mode
		CheckpointPath: DefaultCheckpointPath,
	}
}

func TestValidateAcceptsAutomatic(t *testing.T) {
	c := validAutoConfig(t)
	if err := c.Validate(); err != nil {
		t.Fatalf("Validate() returned unexpected error for automatic config: %v", err)
	}
}

func TestValidateAcceptsPassphrase(t *testing.T) {
	c := validPassConfig(t)
	if err := c.Validate(); err != nil {
		t.Fatalf("Validate() returned unexpected error for passphrase config: %v", err)
	}
}

func TestValidateRejectsUnknownMode(t *testing.T) {
	c := validAutoConfig(t)
	c.Mode = "badmode"
	if err := c.Validate(); err == nil {
		t.Fatal("Validate() should reject unknown mode \"badmode\"")
	}
}

func TestValidateRejectsEmptyCheckpointPath(t *testing.T) {
	c := validAutoConfig(t)
	c.CheckpointPath = ""
	if err := c.Validate(); err == nil {
		t.Fatal("Validate() should reject empty CheckpointPath")
	}
}

func TestValidateRejectsEmptyMasterKeyPathInAutomatic(t *testing.T) {
	c := validAutoConfig(t)
	c.MasterKeyPath = ""
	if err := c.Validate(); err == nil {
		t.Fatal("Validate() should reject empty MasterKeyPath in automatic mode")
	}
}

func TestValidateAcceptsEmptyMasterKeyPathInPassphrase(t *testing.T) {
	c := validPassConfig(t)
	c.MasterKeyPath = ""
	if err := c.Validate(); err != nil {
		t.Fatalf("Validate() should accept empty MasterKeyPath in passphrase mode, got: %v", err)
	}
}

// ---------------------------------------------------------------------------
// Endpoint tests
// ---------------------------------------------------------------------------

func TestEndpointParsesAddr(t *testing.T) {
	c := Config{Addr: "unix:/tmp/test.sock"}
	ep, err := c.Endpoint()
	if err != nil {
		t.Fatalf("Endpoint() error: %v", err)
	}
	if ep.Scheme != "unix" {
		t.Fatalf("Endpoint().Scheme = %q, want %q", ep.Scheme, "unix")
	}
	if ep.Address != "/tmp/test.sock" {
		t.Fatalf("Endpoint().Address = %q, want %q", ep.Address, "/tmp/test.sock")
	}
}

func TestEndpointReturnsErrorOnBadAddr(t *testing.T) {
	c := Config{Addr: "http:foo"}
	_, err := c.Endpoint()
	if err == nil {
		t.Fatal("Endpoint() should return error for unknown scheme \"http:foo\"")
	}
}
