package config

import (
	"fmt"
	"strings"

	"github.com/arkhemlol/keybox/internal/protocol"
)

const (
	// DefaultAddr is the default agent listen/connect address.
	DefaultAddr = "unix:/run/keybox/keybox.sock"

	// DefaultMode is the default unlock mode.
	DefaultMode = "automatic"

	// DefaultMasterKeyPath is the default path to the master key file.
	DefaultMasterKeyPath = "/var/lib/keybox/master.key"

	// DefaultCheckpointPath is the default path to the checkpoint directory.
	DefaultCheckpointPath = "/var/lib/keybox/checkpoint"

	// ModeAutomatic indicates the agent unlocks automatically using a master key file.
	ModeAutomatic = "auto"

	// ModePassphrase indicates the agent requires a passphrase to unlock.
	ModePassphrase = "pass"
)

// Validate checks the Config for invalid values and returns an error
// describing all problems found.
func (c *Config) Validate() error {
	var problems []string

	// Mode must be one of the known values.
	switch c.Mode {
	case ModeAutomatic, ModePassphrase:
		// valid
	default:
		problems = append(problems, fmt.Sprintf("invalid mode %q: must be %q or %q", c.Mode, ModeAutomatic, ModePassphrase))
	}

	// Addr must parse as a valid Endpoint.
	if c.Addr != "" {
		if _, err := protocol.ParseEndpoint(c.Addr); err != nil {
			problems = append(problems, fmt.Sprintf("invalid addr %q: %v", c.Addr, err))
		}
	} else {
		problems = append(problems, "addr must not be empty")
	}

	// MasterKeyPath is required when in automatic mode.
	if c.Mode == ModeAutomatic && c.MasterKeyPath == "" {
		problems = append(problems, "master_key_path must not be empty in automatic mode")
	}

	// CheckpointPath is always required.
	if c.CheckpointPath == "" {
		problems = append(problems, "checkpoint_path must not be empty")
	}

	if len(problems) > 0 {
		return fmt.Errorf("config: %s", strings.Join(problems, "; "))
	}
	return nil
}

// ApplyDefaults fills zero-value fields with their default values.
func (c *Config) ApplyDefaults() {
	if c.Addr == "" {
		c.Addr = DefaultAddr
	}
	if c.Mode == "" {
		c.Mode = DefaultMode
	}
	if c.MasterKeyPath == "" {
		c.MasterKeyPath = DefaultMasterKeyPath
	}
	if c.CheckpointPath == "" {
		c.CheckpointPath = DefaultCheckpointPath
	}
}

// Endpoint parses the Addr field into a protocol.Endpoint.
func (c *Config) Endpoint() (protocol.Endpoint, error) {
	if c.Addr == "" {
		return protocol.DefaultEndpoint(), nil
	}
	return protocol.ParseEndpoint(c.Addr)
}
