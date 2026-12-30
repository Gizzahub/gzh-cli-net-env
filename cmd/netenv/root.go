// Copyright (c) 2025 Gizzahub
// SPDX-License-Identifier: MIT

// Package netenv provides the CLI commands for network environment management.
package netenv

import (
	"github.com/gizzahub/gzh-cli-core/cli"
	"github.com/spf13/cobra"
)

// NewRootCmd creates the root command for network environment management.
// Designed for direct use or wrapping by a parent CLI.
func NewRootCmd() *cobra.Command {
	cmd := NewEmbeddedCmd()
	var diagnostics cli.GlobalFlags
	cli.AddGlobalV2Flags(cmd, &diagnostics)
	return cmd
}

// NewEmbeddedCmd inherits the host command’s diagnostics.
func NewEmbeddedCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "net-env",
		Short: "Manage network environment configurations",
		Long: `Manage network environment transitions on-demand.

This command helps you manage network configurations when
switching between different network environments. It provides:
- Network status checking (WiFi, VPN, DNS, Proxy)
- Real-time network monitoring
- Network profile management and automatic switching
- Cross-platform support (macOS and Linux)

Examples:
  # Show current network status
  net-env status

  # Monitor network changes in real-time
  net-env watch

  # List configured network profiles
  net-env profile list`,
		SilenceUsage: true,
	}

	cmd.AddCommand(newStatusCmd())
	cmd.AddCommand(newWatchCmd())
	cmd.AddCommand(newProfileCmd())

	cli.DeclareTextOutput(cmd)
	return cmd
}
