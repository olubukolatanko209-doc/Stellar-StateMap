package main

import (
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRootCmd_registersSubcommands(t *testing.T) {
	root := rootCmd()

	want := map[string]bool{
		"inventory": false,
		"expiring":  false,
		"export":    false,
		"verify":    false,
		"fixture":   false,
		"serve":     false,
		"contracts": false,
		"summary":   false,
		"history":   false,
		"wasm":      false,
		"doctor":    false,
		"cleanup":   false,
	}

	for _, sub := range root.Commands() {
		if _, ok := want[sub.Name()]; ok {
			want[sub.Name()] = true
		}
	}

	for name, registered := range want {
		assert.True(t, registered, "subcommand %s should be registered", name)
	}
}

func TestRootCmd_flags(t *testing.T) {
	root := rootCmd()

	required := []string{"config", "network", "rpc-url", "db", "log-level", "log-format"}
	for _, name := range required {
		flag := root.PersistentFlags().Lookup(name)
		require.NotNil(t, flag, "persistent flag --%s should exist", name)
	}

	// Defaults.
	assert.Equal(t, "testnet", root.PersistentFlags().Lookup("network").DefValue)
	assert.Equal(t, "info", root.PersistentFlags().Lookup("log-level").DefValue)
	assert.Equal(t, "text", root.PersistentFlags().Lookup("log-format").DefValue)
}

func TestSubcommandArgs(t *testing.T) {
	// Single-argument commands reject zero args at the cobra level.
	cases := []struct {
		use  string
		args []string
	}{
		{"inventory", nil},
		{"summary", nil},
		{"history", nil},
		{"wasm", nil},
	}
	for _, tc := range cases {
		var target *cobra.Command
		root := rootCmd()
		for _, sub := range root.Commands() {
			if sub.Name() == tc.use {
				target = sub
				break
			}
		}
		require.NotNil(t, target, tc.use)
		err := target.ValidateArgs(tc.args)
		assert.Error(t, err, "%s should require exactly one argument", tc.use)
	}
}
