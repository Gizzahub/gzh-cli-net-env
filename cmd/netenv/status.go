// Copyright (c) 2025 Gizzahub
// SPDX-License-Identifier: MIT

package netenv

import (
	"context"

	"fmt"
	"os"
	"strings"
	"time"

	"github.com/gizzahub/gzh-cli-core/cli"
	"github.com/spf13/cobra"

	"github.com/gizzahub/gzh-cli-core/config"
	"github.com/gizzahub/gzh-cli-net-env/pkg/netenv"
)

const (
	statusField                 = "status"
	componentStatusConnected    = "connected"
	componentStatusDisconnected = "disconnected"
	componentStatusConfigured   = "configured"
	componentStatusUnconfigured = "unconfigured"
	componentStatusUnknown      = "unknown"
	componentStatusEnabled      = "enabled"
	componentStatusDisabled     = "disabled"
)

func newStatusCmd() *cobra.Command {
	var (
		verbose bool
		output  cli.OutputV2Flags
		health  bool
	)

	cmd := &cobra.Command{
		Use:   "status",
		Short: "Show network environment status",
		Long: `Display the current network environment status including active profile,
network components, and health information.

Examples:
  # Show basic network status
  net-env status

  # Show detailed status with verbose information
  net-env status --details

  # Show status in JSON format
  net-env status --format json

  # Include health checks
  net-env status --health`,
		RunE: func(cmd *cobra.Command, args []string) error {
			options, err := output.Resolve()
			if err != nil {
				return err
			}
			return runStatus(cmd, verbose, options, health)
		},
	}

	cmd.Flags().BoolVar(&verbose, "details", false, "Show detailed network information")
	cli.AddOutputV2Flags(cmd, &output)
	cmd.Flags().BoolVar(&health, "health", false, "Include health checks")

	return cmd
}

func runStatus(cmd *cobra.Command, verbose bool, options cli.OutputOptions, includeHealth bool) error {
	configDir := config.GetConfigDirectory()

	profileManager := netenv.NewProfileManager(configDir)
	if err := profileManager.LoadProfiles(); err != nil {
		return fmt.Errorf("failed to load profiles: %w", err)
	}

	profiles := profileManager.ListProfiles()
	networkProfiles := make([]netenv.NetworkProfile, len(profiles))
	for i, p := range profiles {
		networkProfiles[i] = *p
	}
	detector := netenv.NewNetworkDetector(networkProfiles)

	ctx := cmd.Context()
	status := collectStatus(ctx, detector)

	if includeHealth {
		status.Health = calculateHealth(status.Components)
	}

	if options.Format != "text" {
		return cli.NewOutput().SetWriter(cmd.OutOrStdout()).SetOptions(options).Print(statusDocument(status, options.Summary))
	}

	return printStatusTable(status, verbose)
}

func printStatusTable(status *netenv.NetworkStatus, verbose bool) error {
	fmt.Println("Network Environment Status")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")

	if status.Profile != nil {
		fmt.Printf("Profile: %s", status.Profile.Name)
		if status.Profile.Description != "" {
			fmt.Printf(" (%s)", status.Profile.Description)
		}
		fmt.Println()
	} else {
		fmt.Println("Profile: None (manual configuration)")
	}

	fmt.Println("\nComponents:")
	printComponent("WiFi", status.Components.WiFi)
	printComponent("VPN", status.Components.VPN)
	printComponent("DNS", status.Components.DNS)
	printComponent("Proxy", status.Components.Proxy)

	healthStr := status.Health.Status
	if healthStr != "" {
		healthStr = strings.ToUpper(healthStr[:1]) + strings.ToLower(healthStr[1:])
	}
	fmt.Printf("\nNetwork Health: %s", healthStr)
	if status.Health.Score > 0 {
		fmt.Printf(" (%d/100)", status.Health.Score)
	}
	fmt.Println()

	if verbose && len(status.Health.Issues) > 0 {
		fmt.Println("\nIssues:")
		for _, issue := range status.Health.Issues {
			fmt.Printf("  ⚠  %s\n", issue)
		}
	}

	return nil
}

func printComponent(name string, status *netenv.ComponentStatus) {
	if status == nil {
		fmt.Printf("  %-12s │ Unknown\n", name)
		return
	}

	icon := "Inactive"
	if status.Active {
		icon = "Active"
	}
	if status.Error != "" {
		icon = "Error"
	}

	fmt.Printf("  %-12s │ %-8s  %s\n", name, icon, status.Status)
}

func collectStatus(ctx context.Context, detector *netenv.NetworkDetector) *netenv.NetworkStatus {
	status := &netenv.NetworkStatus{
		LastSwitch: time.Now(),
		Components: netenv.ComponentStatuses{},
		Health:     netenv.HealthStatus{Status: componentStatusUnknown},
	}

	if profile, err := detector.DetectEnvironment(ctx); err == nil && profile != nil {
		status.Profile = profile
	}

	status.Components.WiFi = checkWiFiStatus(ctx, detector)
	status.Components.VPN = checkVPNStatus()
	status.Components.DNS = checkDNSStatus(detector)
	status.Components.Proxy = checkProxyStatus()

	return status
}

func checkWiFiStatus(ctx context.Context, detector *netenv.NetworkDetector) *netenv.ComponentStatus {
	now := time.Now()
	if detector == nil {
		return &netenv.ComponentStatus{
			Active:    false,
			Status:    componentStatusDisconnected,
			LastCheck: now,
		}
	}

	ssid, err := detector.GetWiFiSSID(ctx)
	if err != nil || ssid == "" {
		cs := &netenv.ComponentStatus{
			Active:    false,
			Status:    componentStatusDisconnected,
			LastCheck: now,
		}
		if err != nil {
			cs.Error = err.Error()
		}
		return cs
	}

	return &netenv.ComponentStatus{
		Active:    true,
		Status:    componentStatusConnected,
		Details:   map[string]any{"ssid": ssid},
		LastCheck: now,
	}
}

// checkVPNStatus reports unknown: no reliable cross-platform VPN detection exists.
func checkVPNStatus() *netenv.ComponentStatus {
	return &netenv.ComponentStatus{
		Active:    false,
		Status:    componentStatusUnknown,
		LastCheck: time.Now(),
	}
}

func checkDNSStatus(detector *netenv.NetworkDetector) *netenv.ComponentStatus {
	now := time.Now()
	if detector == nil {
		return &netenv.ComponentStatus{
			Active:    false,
			Status:    componentStatusUnconfigured,
			LastCheck: now,
		}
	}

	servers, err := detector.GetDNSServers()
	if err != nil {
		return &netenv.ComponentStatus{
			Active:    false,
			Status:    componentStatusUnconfigured,
			Error:     err.Error(),
			LastCheck: now,
		}
	}
	if len(servers) == 0 {
		return &netenv.ComponentStatus{
			Active:    false,
			Status:    componentStatusUnconfigured,
			LastCheck: now,
		}
	}

	return &netenv.ComponentStatus{
		Active:    true,
		Status:    componentStatusConfigured,
		Details:   map[string]any{"servers": servers},
		LastCheck: now,
	}
}

func checkProxyStatus() *netenv.ComponentStatus {
	httpProxy := os.Getenv("HTTP_PROXY")
	httpsProxy := os.Getenv("HTTPS_PROXY")

	active := httpProxy != "" || httpsProxy != ""
	statusStr := componentStatusDisabled
	details := make(map[string]any)

	if active {
		statusStr = componentStatusEnabled
		if httpProxy != "" {
			details["http"] = httpProxy
		}
		if httpsProxy != "" {
			details["https"] = httpsProxy
		}
	}

	return &netenv.ComponentStatus{
		Active:    active,
		Status:    statusStr,
		Details:   details,
		LastCheck: time.Now(),
	}
}

func calculateHealth(components netenv.ComponentStatuses) netenv.HealthStatus {
	activeCount := 0
	totalCount := 0
	issues := []string{}

	check := func(name string, s *netenv.ComponentStatus) {
		if s == nil {
			return
		}
		// Unknown components are excluded from health scoring (not counted healthy).
		if strings.EqualFold(s.Status, componentStatusUnknown) {
			return
		}
		totalCount++
		if s.Active {
			activeCount++
		}
		if s.Error != "" {
			issues = append(issues, fmt.Sprintf("%s: %s", name, s.Error))
		}
	}

	check("WiFi", components.WiFi)
	check("VPN", components.VPN)
	check("DNS", components.DNS)
	check("Proxy", components.Proxy)

	score := 0
	if totalCount > 0 {
		score = (activeCount * 100) / totalCount
	}

	statusStr := "poor"
	switch {
	case score >= 80:
		statusStr = "excellent"
	case score >= 60:
		statusStr = "good"
	case score >= 40:
		statusStr = "fair"
	}

	return netenv.HealthStatus{
		Status: statusStr,
		Score:  score,
		Issues: issues,
	}
}

// Only public status fields belong in a document. Profiles and component
// details may contain passwords, proxy URLs or raw checker diagnostics.
func statusDocument(status *netenv.NetworkStatus, summary bool) map[string]any {
	components := make(map[string]any)
	for name, component := range map[string]*netenv.ComponentStatus{
		"wifi": status.Components.WiFi, "vpn": status.Components.VPN, "dns": status.Components.DNS, "proxy": status.Components.Proxy,
	} {
		if component == nil {
			continue
		}
		item := map[string]any{"active": component.Active, statusField: component.Status, "failed": component.Error != ""}
		if !summary {
			item["lastCheck"] = component.LastCheck
		}
		components[name] = item
	}
	result := map[string]any{"components": components, "health": map[string]any{"score": status.Health.Score, statusField: status.Health.Status, "issueCount": len(status.Health.Issues)}}
	if status.Profile != nil {
		result["profile"] = map[string]string{"name": status.Profile.Name}
	}
	if !summary {
		result["lastSwitch"] = status.LastSwitch
	}
	return result
}
